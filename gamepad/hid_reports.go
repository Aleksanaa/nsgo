package gamepad

import (
	"encoding/binary"
	"hash/crc32"
	"math"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Known HID product IDs with direct native report parsers on Windows.
const (
	pidDualShock4V1     uint16 = 0x05C4
	pidDualShock4V2     uint16 = 0x09CC
	pidDualShock4Dongle uint16 = 0x0BA0
	pidDualSense        uint16 = 0x0CE6
	pidDualSenseEdge    uint16 = 0x0DF2
	pidSwitchPro        uint16 = 0x2009
)

type directHIDKind uint8

const (
	directHIDNone directHIDKind = iota
	directHIDDualShock4
	directHIDDualSense
	directHIDSwitchPro
)

func classifyDirectHID(vendorID, productID uint16) directHIDKind {
	switch vendorID {
	case vendorSony:
		switch productID {
		case pidDualShock4V1, pidDualShock4V2, pidDualShock4Dongle:
			return directHIDDualShock4
		case pidDualSense, pidDualSenseEdge:
			return directHIDDualSense
		}
	case vendorNintendo:
		if productID == pidSwitchPro {
			return directHIDSwitchPro
		}
	}
	return directHIDNone
}

// isXInputDevicePath reports whether a Windows Raw Input HID device path
// belongs to an XInput controller (which includes "IG_" in its interface ID)
// so the raw HID path skips controllers XInput already reports.
func isXInputDevicePath(path string) bool {
	return strings.Contains(strings.ToUpper(path), "IG_")
}

// sonyParsedReport holds a decoded DualShock 4 or DualSense input report,
// including the touchpad click button and transport detection.
type sonyParsedReport struct {
	state     driver.GamepadState
	raw       rawGamepadInput
	touchpad  bool
	bluetooth bool
}

// defaultSonyLightBar returns a subtle per-player RGB light bar color for
// DualShock 4 / DualSense controllers so rumble updates keep the LED lit.
func defaultSonyLightBar(playerIndex int) (r, g, b byte) {
	switch playerIndex % 4 {
	case 0:
		return 0x00, 0x20, 0x80 // Blue
	case 1:
		return 0x80, 0x10, 0x10 // Red
	case 2:
		return 0x10, 0x70, 0x20 // Green
	default:
		return 0x60, 0x10, 0x60 // Violet
	}
}

func normalizeU8Stick(v uint8) float32 {
	// Center is 128; apply a small deadzone matching common HID stick drift (~6%).
	d := (float64(v) - 127.5) / 127.5
	if math.Abs(d) < 0.06 {
		return 0
	}
	if d > 0 {
		d = (d - 0.06) / 0.94
	} else {
		d = (d + 0.06) / 0.94
	}
	return clampAxis(float32(d))
}

func normalizeU8Trigger(v uint8) float32 {
	return clamp01(float32(v) / 255.0)
}

func normalizeU8AxisRaw(v uint8) float32 {
	return clampAxis(float32((float64(v) - 127.5) / 127.5))
}

// parseDualShock4Report decodes a DualShock 4 USB (report 0x01, 64 bytes),
// Bluetooth minimal (report 0x01, 10 bytes) or Bluetooth full (report 0x11,
// 78 bytes) HID input report into standard W3C state and raw HID inputs.
func parseDualShock4Report(report []byte) (sonyParsedReport, bool) {
	if len(report) < 10 {
		return sonyParsedReport{}, false
	}
	var base int
	var bt bool
	switch report[0] {
	case 0x01:
		base = 1
		bt = len(report) < 64
	case 0x11:
		if len(report) < 12 {
			return sonyParsedReport{}, false
		}
		base = 3
		bt = true
	default:
		return sonyParsedReport{}, false
	}
	return decodeSonyCommonPayload(
		report[base+0], report[base+1], report[base+2], report[base+3],
		report[base+4], report[base+5], report[base+6],
		report[base+7], report[base+8],
		bt,
	), true
}

// parseDualSenseReport decodes a DualSense / DualSense Edge USB (report 0x01,
// 64 bytes), Bluetooth full (report 0x31, 78 bytes), or Bluetooth minimal
// (report 0x01, 10 bytes) HID input report.
func parseDualSenseReport(report []byte) (sonyParsedReport, bool) {
	if len(report) < 10 {
		return sonyParsedReport{}, false
	}
	switch report[0] {
	case 0x01:
		if len(report) < 64 {
			// Bluetooth simple mode (report 0x01, 10 bytes) uses DualShock 4 byte order.
			return decodeSonyCommonPayload(
				report[1], report[2], report[3], report[4],
				report[5], report[6], report[7],
				report[8], report[9],
				true,
			), true
		}
		if len(report) < 11 {
			return sonyParsedReport{}, false
		}
		// USB report 0x01: sticks [1..4], triggers [5..6], seq [7], buttons [8..10].
		return decodeSonyCommonPayload(
			report[1], report[2], report[3], report[4],
			report[8], report[9], report[10],
			report[5], report[6],
			false,
		), true
	case 0x31:
		if len(report) < 12 {
			return sonyParsedReport{}, false
		}
		// Bluetooth full report 0x31: tag [1], sticks [2..5], triggers [6..7], seq [8], buttons [9..11].
		return decodeSonyCommonPayload(
			report[2], report[3], report[4], report[5],
			report[9], report[10], report[11],
			report[6], report[7],
			true,
		), true
	default:
		return sonyParsedReport{}, false
	}
}

func decodeSonyCommonPayload(lx, ly, rx, ry, b0, b1, b2, l2, r2 uint8, bt bool) sonyParsedReport {
	var out sonyParsedReport
	out.bluetooth = bt
	out.state.Mapped = true
	out.state.Family = driver.GamepadFamilyPlayStation

	hat := hatFromOctant(int(b0 & 0x0F))
	square := bitFloat(b0 & 0x10)
	cross := bitFloat(b0 & 0x20)
	circle := bitFloat(b0 & 0x40)
	triangle := bitFloat(b0 & 0x80)

	l1 := bitFloat(b1 & 0x01)
	r1 := bitFloat(b1 & 0x02)
	l2Dig := bitFloat(b1 & 0x04)
	r2Dig := bitFloat(b1 & 0x08)
	share := bitFloat(b1 & 0x10)
	options := bitFloat(b1 & 0x20)
	l3 := bitFloat(b1 & 0x40)
	r3 := bitFloat(b1 & 0x80)

	ps := bitFloat(b2 & 0x01)
	touchpad := bitFloat(b2 & 0x02)
	out.touchpad = touchpad > 0

	lt := normalizeU8Trigger(l2)
	if lt == 0 && l2Dig > 0 {
		lt = 1
	}
	rt := normalizeU8Trigger(r2)
	if rt == 0 && r2Dig > 0 {
		rt = 1
	}

	out.state.Buttons[ButtonSouth] = cross
	out.state.Buttons[ButtonEast] = circle
	out.state.Buttons[ButtonWest] = square
	out.state.Buttons[ButtonNorth] = triangle
	out.state.Buttons[ButtonLB] = l1
	out.state.Buttons[ButtonRB] = r1
	out.state.Buttons[ButtonLT] = lt
	out.state.Buttons[ButtonRT] = rt
	out.state.Buttons[ButtonBack] = share
	out.state.Buttons[ButtonStart] = options
	out.state.Buttons[ButtonLeftStick] = l3
	out.state.Buttons[ButtonRightStick] = r3
	out.state.Buttons[ButtonHome] = ps
	if hat&hatUp != 0 {
		out.state.Buttons[ButtonDPadUp] = 1
	}
	if hat&hatDown != 0 {
		out.state.Buttons[ButtonDPadDown] = 1
	}
	if hat&hatLeft != 0 {
		out.state.Buttons[ButtonDPadLeft] = 1
	}
	if hat&hatRight != 0 {
		out.state.Buttons[ButtonDPadRight] = 1
	}

	out.state.Axes[AxisLeftX] = normalizeU8Stick(lx)
	out.state.Axes[AxisLeftY] = normalizeU8Stick(ly)
	out.state.Axes[AxisRightX] = normalizeU8Stick(rx)
	out.state.Axes[AxisRightY] = normalizeU8Stick(ry)

	// Populate raw HID order too so a user AddMappings override (e.g. back:b13
	// for touchpad click) applies cleanly.
	out.raw = rawGamepadInput{
		Buttons: []float32{
			square, cross, circle, triangle,
			l1, r1, l2Dig, r2Dig,
			share, options, l3, r3,
			ps, touchpad,
		},
		Axes: []float32{
			normalizeU8AxisRaw(lx),
			normalizeU8AxisRaw(ly),
			normalizeU8AxisRaw(rx),
			normalizeU8AxisRaw(l2),
			normalizeU8AxisRaw(r2),
			normalizeU8AxisRaw(ry),
		},
		Hats: []uint8{hat},
	}
	return out
}

// buildDualShock4OutputReport builds a DualShock 4 rumble and light-bar HID
// output report (32 bytes over USB report 0x05; 78 bytes with Bluetooth HIDP
// CRC32 over BT report 0x11).
func buildDualShock4OutputReport(bluetooth bool, lowFreq, highFreq float32, ledR, ledG, ledB byte) []byte {
	strong := byte(math.Round(float64(clamp01(lowFreq)) * 255))
	weak := byte(math.Round(float64(clamp01(highFreq)) * 255))
	if !bluetooth {
		out := make([]byte, 32)
		out[0] = 0x05
		out[1] = 0x07 // enable rumble + lightbar + flash
		out[4] = weak
		out[5] = strong
		out[6] = ledR
		out[7] = ledG
		out[8] = ledB
		return out
	}
	out := make([]byte, 78)
	out[0] = 0x11
	out[1] = 0xC0 // HID + CRC flags
	out[2] = 0x00
	out[3] = 0x07 // enable rumble + lightbar + flash
	out[6] = weak
	out[7] = strong
	out[8] = ledR
	out[9] = ledG
	out[10] = ledB
	appendSonyBTCRC(out)
	return out
}

// buildDualSenseOutputReport builds a DualSense rumble and light-bar HID
// output report (48 bytes over USB report 0x02; 78 bytes with Bluetooth HIDP
// CRC32 over BT report 0x31).
func buildDualSenseOutputReport(bluetooth bool, lowFreq, highFreq float32, ledR, ledG, ledB byte) []byte {
	strong := byte(math.Round(float64(clamp01(lowFreq)) * 255))
	weak := byte(math.Round(float64(clamp01(highFreq)) * 255))
	if !bluetooth {
		out := make([]byte, 48)
		out[0] = 0x02
		out[1] = 0x03 // valid_flag0: compatible rumble + haptics
		out[2] = 0x04 // valid_flag1: lightbar control
		out[3] = weak
		out[4] = strong
		out[45] = ledR
		out[46] = ledG
		out[47] = ledB
		return out
	}
	out := make([]byte, 78)
	out[0] = 0x31
	out[1] = 0x02
	out[2] = 0x03 // valid_flag0
	out[3] = 0x04 // valid_flag1
	out[4] = weak
	out[5] = strong
	out[46] = ledR
	out[47] = ledG
	out[48] = ledB
	appendSonyBTCRC(out)
	return out
}

func appendSonyBTCRC(buf []byte) {
	if len(buf) < 5 {
		return
	}
	h := crc32.NewIEEE()
	_, _ = h.Write([]byte{0xA2})
	_, _ = h.Write(buf[:len(buf)-4])
	binary.LittleEndian.PutUint32(buf[len(buf)-4:], h.Sum32())
}

// parseSwitchProReport decodes a Nintendo Switch Pro Controller HID input
// report in either full mode (report 0x30 or subcommand reply 0x21, used on
// USB and BT) or simple Bluetooth HID mode (report 0x3F).
func parseSwitchProReport(report []byte) (driver.GamepadState, rawGamepadInput, bool) {
	if len(report) < 12 {
		return driver.GamepadState{}, rawGamepadInput{}, false
	}
	var st driver.GamepadState
	st.Mapped = true
	st.Family = driver.GamepadFamilyNintendo

	switch report[0] {
	case 0x30, 0x21:
		bRight := report[3]
		bShared := report[4]
		bLeft := report[5]

		btnY := bitFloat(bRight & 0x01)
		btnX := bitFloat(bRight & 0x02)
		btnB := bitFloat(bRight & 0x04)
		btnA := bitFloat(bRight & 0x08)
		btnR := bitFloat(bRight & 0x40)
		btnZR := bitFloat(bRight & 0x80)

		btnMinus := bitFloat(bShared & 0x01)
		btnPlus := bitFloat(bShared & 0x02)
		btnRStick := bitFloat(bShared & 0x04)
		btnLStick := bitFloat(bShared & 0x08)
		btnHome := bitFloat(bShared & 0x10)
		btnCapture := bitFloat(bShared & 0x20)

		dDown := bitFloat(bLeft & 0x01)
		dUp := bitFloat(bLeft & 0x02)
		dRight := bitFloat(bLeft & 0x04)
		dLeft := bitFloat(bLeft & 0x08)
		btnL := bitFloat(bLeft & 0x40)
		btnZL := bitFloat(bLeft & 0x80)

		// Nintendo physical layout -> W3C positional layout:
		// South=B, East=A, West=Y, North=X.
		st.Buttons[ButtonSouth] = btnB
		st.Buttons[ButtonEast] = btnA
		st.Buttons[ButtonWest] = btnY
		st.Buttons[ButtonNorth] = btnX
		st.Buttons[ButtonLB] = btnL
		st.Buttons[ButtonRB] = btnR
		st.Buttons[ButtonLT] = btnZL
		st.Buttons[ButtonRT] = btnZR
		st.Buttons[ButtonBack] = btnMinus
		st.Buttons[ButtonStart] = btnPlus
		st.Buttons[ButtonLeftStick] = btnLStick
		st.Buttons[ButtonRightStick] = btnRStick
		st.Buttons[ButtonHome] = btnHome
		st.Buttons[ButtonDPadUp] = dUp
		st.Buttons[ButtonDPadDown] = dDown
		st.Buttons[ButtonDPadLeft] = dLeft
		st.Buttons[ButtonDPadRight] = dRight

		lxRaw := uint16(report[6]) | (uint16(report[7]&0x0F) << 8)
		lyRaw := uint16(report[7]>>4) | (uint16(report[8]) << 4)
		rxRaw := uint16(report[9]) | (uint16(report[10]&0x0F) << 8)
		ryRaw := uint16(report[10]>>4) | (uint16(report[11]) << 4)

		// Switch Pro 12-bit Y axes are +Y up; W3C is +Y down.
		st.Axes[AxisLeftX] = normalizeSwitchPro12Bit(lxRaw, false)
		st.Axes[AxisLeftY] = normalizeSwitchPro12Bit(lyRaw, true)
		st.Axes[AxisRightX] = normalizeSwitchPro12Bit(rxRaw, false)
		st.Axes[AxisRightY] = normalizeSwitchPro12Bit(ryRaw, true)
		if report[0] == 0x30 {
			st.Motion = switchProMotion(report)
		}

		var hat uint8
		if dUp > 0 {
			hat |= hatUp
		}
		if dRight > 0 {
			hat |= hatRight
		}
		if dDown > 0 {
			hat |= hatDown
		}
		if dLeft > 0 {
			hat |= hatLeft
		}
		raw := rawGamepadInput{
			Buttons: []float32{
				btnB, btnA, btnY, btnX,
				btnL, btnR, btnZL, btnZR,
				btnMinus, btnPlus, btnLStick, btnRStick,
				btnHome, btnCapture,
			},
			Axes: []float32{
				st.Axes[AxisLeftX], st.Axes[AxisLeftY],
				st.Axes[AxisRightX], st.Axes[AxisRightY],
			},
			Hats: []uint8{hat},
		}
		return st, raw, true

	case 0x3F:
		b1 := report[1]
		b2 := report[2]
		hat := hatFromOctant(int(report[3]))

		btnB := bitFloat(b1 & 0x01)
		btnA := bitFloat(b1 & 0x02)
		btnY := bitFloat(b1 & 0x04)
		btnX := bitFloat(b1 & 0x08)
		btnL := bitFloat(b1 & 0x10)
		btnR := bitFloat(b1 & 0x20)
		btnZL := bitFloat(b1 & 0x40)
		btnZR := bitFloat(b1 & 0x80)

		btnMinus := bitFloat(b2 & 0x01)
		btnPlus := bitFloat(b2 & 0x02)
		btnLStick := bitFloat(b2 & 0x04)
		btnRStick := bitFloat(b2 & 0x08)
		btnHome := bitFloat(b2 & 0x10)
		btnCapture := bitFloat(b2 & 0x20)

		st.Buttons[ButtonSouth] = btnB
		st.Buttons[ButtonEast] = btnA
		st.Buttons[ButtonWest] = btnY
		st.Buttons[ButtonNorth] = btnX
		st.Buttons[ButtonLB] = btnL
		st.Buttons[ButtonRB] = btnR
		st.Buttons[ButtonLT] = btnZL
		st.Buttons[ButtonRT] = btnZR
		st.Buttons[ButtonBack] = btnMinus
		st.Buttons[ButtonStart] = btnPlus
		st.Buttons[ButtonLeftStick] = btnLStick
		st.Buttons[ButtonRightStick] = btnRStick
		st.Buttons[ButtonHome] = btnHome
		if hat&hatUp != 0 {
			st.Buttons[ButtonDPadUp] = 1
		}
		if hat&hatDown != 0 {
			st.Buttons[ButtonDPadDown] = 1
		}
		if hat&hatLeft != 0 {
			st.Buttons[ButtonDPadLeft] = 1
		}
		if hat&hatRight != 0 {
			st.Buttons[ButtonDPadRight] = 1
		}

		lx := binary.LittleEndian.Uint16(report[4:6])
		ly := binary.LittleEndian.Uint16(report[6:8])
		rx := binary.LittleEndian.Uint16(report[8:10])
		ry := binary.LittleEndian.Uint16(report[10:12])
		st.Axes[AxisLeftX] = normalizeU16Stick(lx)
		st.Axes[AxisLeftY] = normalizeU16Stick(ly)
		st.Axes[AxisRightX] = normalizeU16Stick(rx)
		st.Axes[AxisRightY] = normalizeU16Stick(ry)

		raw := rawGamepadInput{
			Buttons: []float32{
				btnB, btnA, btnY, btnX,
				btnL, btnR, btnZL, btnZR,
				btnMinus, btnPlus, btnLStick, btnRStick,
				btnHome, btnCapture,
			},
			Axes: []float32{
				st.Axes[AxisLeftX], st.Axes[AxisLeftY],
				st.Axes[AxisRightX], st.Axes[AxisRightY],
			},
			Hats: []uint8{hat},
		}
		return st, raw, true
	default:
		return driver.GamepadState{}, rawGamepadInput{}, false
	}
}

// switchProGyroScale converts a Switch Pro gyroscope raw value to radians per
// second. The LSM6DS3 is configured for ±2000 degrees per second, whose
// saturation-free sensitivity is 70 millidegrees per second per digit.
const switchProGyroScale = float32(0.070 * math.Pi / 180.0)

// switchProMotion decodes the gyroscope from a Switch Pro 0x30 or 0x21 report.
// The report carries three IMU samples; their average is the latest motion.
// Nintendo's controller frame points x toward the triggers, y left and z up out
// of the face buttons, so the result is rotated into the engine's sensor frame.
func switchProMotion(report []byte) driver.GamepadMotion {
	if len(report) < 49 {
		return driver.GamepadMotion{}
	}
	const samples = 3
	var x, y, z float32
	for i := range samples {
		offset := 19 + i*12
		x += float32(int16(binary.LittleEndian.Uint16(report[offset:])))
		y += float32(int16(binary.LittleEndian.Uint16(report[offset+2:])))
		z += float32(int16(binary.LittleEndian.Uint16(report[offset+4:])))
	}
	x /= samples
	y /= samples
	z /= samples
	return driver.GamepadMotion{
		GyroX:   -y * switchProGyroScale,
		GyroY:   z * switchProGyroScale,
		GyroZ:   -x * switchProGyroScale,
		Present: true,
	}
}

func normalizeSwitchPro12Bit(v uint16, invert bool) float32 {
	// Switch Pro sticks center near 2048 with typical physical travel ~±1450.
	d := (float64(v) - 2048.0) / 1450.0
	if invert {
		d = -d
	}
	if math.Abs(d) < 0.08 {
		return 0
	}
	if d > 0 {
		d = (d - 0.08) / 0.92
	} else {
		d = (d + 0.08) / 0.92
	}
	return clampAxis(float32(d))
}

func normalizeU16Stick(v uint16) float32 {
	d := (float64(v) - 32767.5) / 32767.5
	if math.Abs(d) < 0.08 {
		return 0
	}
	if d > 0 {
		d = (d - 0.08) / 0.92
	} else {
		d = (d + 0.08) / 0.92
	}
	return clampAxis(float32(d))
}

// buildSwitchProInitPackets returns the USB HID handshake and full-mode
// activation packets required to wake a Switch Pro Controller over USB.
func buildSwitchProInitPackets() [][]byte {
	handshake := make([]byte, 64)
	handshake[0] = 0x80
	handshake[1] = 0x02

	disableTimeout := make([]byte, 64)
	disableTimeout[0] = 0x80
	disableTimeout[1] = 0x04

	// Subcommand 0x03 (set input report mode) -> 0x30 (standard full mode).
	setMode := make([]byte, 49)
	setMode[0] = 0x01
	setMode[1] = 0x00 // packet counter
	// Neutral rumble bytes (required by Pro Controller subcommand framing).
	setMode[2], setMode[3], setMode[4], setMode[5] = 0x00, 0x01, 0x40, 0x40
	setMode[6], setMode[7], setMode[8], setMode[9] = 0x00, 0x01, 0x40, 0x40
	setMode[10] = 0x03 // subcommand: set input report mode
	setMode[11] = 0x30 // full 60Hz input report

	// Subcommand 0x40 (enable IMU) -> 0x01 so 0x30 reports carry live gyro/accel samples.
	enableIMU := make([]byte, 49)
	enableIMU[0] = 0x01
	enableIMU[1] = 0x01 // packet counter
	enableIMU[2], enableIMU[3], enableIMU[4], enableIMU[5] = 0x00, 0x01, 0x40, 0x40
	enableIMU[6], enableIMU[7], enableIMU[8], enableIMU[9] = 0x00, 0x01, 0x40, 0x40
	enableIMU[10] = 0x40 // subcommand: enable IMU
	enableIMU[11] = 0x01 // enabled

	return [][]byte{handshake, disableTimeout, setMode, enableIMU}
}

// normalizeHIDAxis converts a raw HID axis reading in [logicalMin, logicalMax]
// into [-1, 1].
func normalizeHIDAxis(val, logicalMin, logicalMax int32) float32 {
	span := float64(logicalMax) - float64(logicalMin)
	if span <= 0 {
		return 0
	}
	center := (float64(logicalMin) + float64(logicalMax)) / 2
	half := span / 2
	return clampAxis(float32((float64(val) - center) / half))
}

// hidHatToSDL converts a raw HID hat switch reading with range [logicalMin,
// logicalMax] into an SDL hat bitmask. Values outside [logicalMin, logicalMax]
// (null state) return hatCentered.
func hidHatToSDL(val, logicalMin, logicalMax int32) uint8 {
	if val < logicalMin || val > logicalMax {
		return hatCentered
	}
	span := logicalMax - logicalMin + 1
	rel := int(val - logicalMin)
	switch span {
	case 4:
		// 4-way hat: 0=N, 1=E, 2=S, 3=W.
		return hatFromOctant(rel * 2)
	case 8:
		return hatFromOctant(rel)
	default:
		if span <= 0 {
			return hatCentered
		}
		return hatFromOctant((rel * 8) / int(span))
	}
}

func bitFloat(v uint8) float32 {
	if v != 0 {
		return 1
	}
	return 0
}
