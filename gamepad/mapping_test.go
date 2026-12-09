package gamepad

import (
	"encoding/binary"
	"hash/crc32"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestSDLGUIDRoundTrip(t *testing.T) {
	cases := []struct {
		bus, vid, pid, ver uint16
		want               string
	}{
		{busUSB, 0x054C, 0x0CE6, 0x0111, "030000004c050000e60c000011010000"},
		{busBluetooth, 0x054C, 0x0CE6, 0x0100, "050000004c050000e60c000000010000"},
		{busUSB, 0x057E, 0x2009, 0x0000, "030000007e0500000920000000000000"},
		{busUSB, 0x0079, 0x0006, 0x0110, "03000000790000000600000010010000"},
	}
	for _, tc := range cases {
		got := makeSDLGUID(tc.bus, tc.vid, tc.pid, tc.ver)
		if got != tc.want {
			t.Errorf("makeSDLGUID(0x%04x, 0x%04x, 0x%04x, 0x%04x) = %q, want %q",
				tc.bus, tc.vid, tc.pid, tc.ver, got, tc.want)
		}
		bus, vid, pid, ver, ok := parseSDLGUID(got)
		if !ok || bus != tc.bus || vid != tc.vid || pid != tc.pid || ver != tc.ver {
			t.Errorf("parseSDLGUID(%q) = (%x,%x,%x,%x,%v), want (%x,%x,%x,%x,true)",
				got, bus, vid, pid, ver, ok, tc.bus, tc.vid, tc.pid, tc.ver)
		}
	}
	for _, bad := range []string{"", "short", "zzzz00004c050000e60c000000000000", "030000004c050000e60c00000000000000"} {
		if _, _, _, _, ok := parseSDLGUID(bad); ok {
			t.Errorf("parseSDLGUID(%q) unexpectedly succeeded", bad)
		}
	}
}

func TestParseAndApplyGameControllerDB(t *testing.T) {
	guid := makeSDLGUID(busUSB, 0x1111, 0x2222, 0x0100)
	text := `
# Comment line should be ignored

not-a-valid-guid,Broken,a:b0,
` + guid + `,Test Pad,a:b1,b:b2,x:b0,y:b3,leftshoulder:b4,rightshoulder:b5,back:b8,start:b9,leftstick:b10,rightstick:b11,guide:b12,dpup:h0.1,dpright:h0.2,dpdown:h0.4,dpleft:h0.8,leftx:a0,lefty:a1~,rightx:a2,righty:a3~,lefttrigger:+a4,righttrigger:-a4,touchpad:b13,misc1:b14,crc:1234,platform:Linux,
`
	db := newMappingDB()
	if n := db.addLines(text, true); n != 1 {
		t.Fatalf("addLines = %d, want 1", n)
	}
	m := db.lookup(guid, mappingPlatformLinux, false)
	if m == nil {
		t.Fatal("expected mapping to be found for Linux")
	}
	if db.lookup(guid, mappingPlatformWindows, false) != nil {
		t.Fatal("Linux-only mapping must not match Windows")
	}

	raw := rawGamepadInput{
		Buttons: []float32{
			1, // b0 -> x (ButtonWest)
			1, // b1 -> a (ButtonSouth)
			0, // b2 -> b (ButtonEast)
			1, // b3 -> y (ButtonNorth)
			1, // b4 -> LB
			0, // b5 -> RB
			0, 0,
			1, // b8 -> Back
			1, // b9 -> Start
			1, // b10 -> L3
			0, // b11 -> R3
			1, // b12 -> Home
		},
		Axes: []float32{
			0.5,   // a0 -> leftx = 0.5
			-0.75, // a1~ -> lefty = +0.75 (inverted)
			-0.25, // a2 -> rightx = -0.25
			0.5,   // a3~ -> righty = -0.5 (inverted)
			0.8,   // +a4 -> LT = 0.8, -a4 -> RT = 0
		},
		Hats: []uint8{hatUp | hatRight},
	}

	var st driver.GamepadState
	m.apply(raw, &st)
	if !st.Mapped {
		t.Fatal("expected Mapped == true")
	}
	if st.Buttons[ButtonSouth] != 1 || st.Buttons[ButtonEast] != 0 || st.Buttons[ButtonWest] != 1 || st.Buttons[ButtonNorth] != 1 {
		t.Fatalf("unexpected face buttons: %v", st.Buttons[:4])
	}
	if st.Buttons[ButtonLB] != 1 || st.Buttons[ButtonRB] != 0 || st.Buttons[ButtonBack] != 1 || st.Buttons[ButtonStart] != 1 || st.Buttons[ButtonLeftStick] != 1 || st.Buttons[ButtonHome] != 1 {
		t.Fatalf("unexpected control buttons: %v", st.Buttons)
	}
	if st.Buttons[ButtonDPadUp] != 1 || st.Buttons[ButtonDPadRight] != 1 || st.Buttons[ButtonDPadDown] != 0 || st.Buttons[ButtonDPadLeft] != 0 {
		t.Fatalf("unexpected diagonal hat dpad: up=%v down=%v left=%v right=%v",
			st.Buttons[ButtonDPadUp], st.Buttons[ButtonDPadDown], st.Buttons[ButtonDPadLeft], st.Buttons[ButtonDPadRight])
	}
	if st.Axes[AxisLeftX] != 0.5 || st.Axes[AxisLeftY] != 0.75 || st.Axes[AxisRightX] != -0.25 || st.Axes[AxisRightY] != -0.5 {
		t.Fatalf("unexpected axes: %v", st.Axes)
	}
	if math.Abs(float64(st.Buttons[ButtonLT])-0.8) > 1e-5 || st.Buttons[ButtonRT] != 0 {
		t.Fatalf("unexpected half-axis triggers (+a4=0.8): LT=%v RT=%v", st.Buttons[ButtonLT], st.Buttons[ButtonRT])
	}

	// Now push shared trigger axis negative to drive -a4 (righttrigger).
	raw.Axes[4] = -0.6
	raw.Hats[0] = hatDown | hatLeft
	m.apply(raw, &st)
	if st.Buttons[ButtonLT] != 0 || math.Abs(float64(st.Buttons[ButtonRT])-0.6) > 1e-5 {
		t.Fatalf("unexpected half-axis triggers (-a4=-0.6): LT=%v RT=%v", st.Buttons[ButtonLT], st.Buttons[ButtonRT])
	}
	if st.Buttons[ButtonDPadDown] != 1 || st.Buttons[ButtonDPadLeft] != 1 || st.Buttons[ButtonDPadUp] != 0 || st.Buttons[ButtonDPadRight] != 0 {
		t.Fatalf("unexpected SW hat dpad: %v", st.Buttons[ButtonDPadUp:ButtonDPadRight+1])
	}
}

func TestHalfAxisButtonsInvertedTriggersAndSplitAxisTargets(t *testing.T) {
	guid := makeSDLGUID(busUSB, 0x3333, 0x4444, 0)
	line := guid + ",HalfAxis Pad," +
		"dpleft:-a0,dpright:+a0,dpup:-a1,dpdown:+a1," +
		"lefttrigger:a2,righttrigger:a3~," +
		"-leftx:b0,+leftx:b1,-lefty:b2,+lefty:b3," +
		"a:b4~,"
	m, ok := parseMappingLine(line)
	if !ok {
		t.Fatal("failed to parse half-axis mapping line")
	}

	raw := rawGamepadInput{
		Buttons: []float32{0, 1, 1, 0, 0}, // +leftx=1, -lefty=1, a(b4~)=1 when b4=0
		Axes: []float32{
			-1.0, // -a0 -> dpleft
			+1.0, // +a1 -> dpdown
			0.0,  // full axis a2 at 0 -> LT = 0.5
			-1.0, // full axis a3~ at -1 -> RT = 1.0 (inverted: +1 is rest, -1 is full)
		},
	}
	var st driver.GamepadState
	m.apply(raw, &st)

	if st.Buttons[ButtonDPadLeft] != 1 || st.Buttons[ButtonDPadRight] != 0 ||
		st.Buttons[ButtonDPadUp] != 0 || st.Buttons[ButtonDPadDown] != 1 {
		t.Fatalf("unexpected axis-driven dpad: up=%v down=%v left=%v right=%v",
			st.Buttons[ButtonDPadUp], st.Buttons[ButtonDPadDown], st.Buttons[ButtonDPadLeft], st.Buttons[ButtonDPadRight])
	}
	if math.Abs(float64(st.Buttons[ButtonLT])-0.5) > 1e-5 {
		t.Fatalf("full axis trigger a2=0 -> LT=%v, want 0.5", st.Buttons[ButtonLT])
	}
	if math.Abs(float64(st.Buttons[ButtonRT])-1.0) > 1e-5 {
		t.Fatalf("inverted full axis trigger a3~=-1 -> RT=%v, want 1.0", st.Buttons[ButtonRT])
	}
	if st.Axes[AxisLeftX] != 1 || st.Axes[AxisLeftY] != -1 {
		t.Fatalf("split button-to-axis targets got (%v, %v), want (1, -1)", st.Axes[AxisLeftX], st.Axes[AxisLeftY])
	}
	if st.Buttons[ButtonSouth] != 1 {
		t.Fatalf("inverted button b4~=0 got %v, want 1", st.Buttons[ButtonSouth])
	}

	// Rest state for full-axis triggers: a2=-1 -> 0, a3~=+1 -> 0; centered axis-dpad -> all 0.
	raw.Buttons = []float32{0, 0, 0, 0, 1}
	raw.Axes = []float32{0, 0, -1, 1}
	m.apply(raw, &st)
	if st.Buttons[ButtonLT] != 0 || st.Buttons[ButtonRT] != 0 || st.Buttons[ButtonSouth] != 0 {
		t.Fatalf("expected resting triggers/button=0, got LT=%v RT=%v A=%v",
			st.Buttons[ButtonLT], st.Buttons[ButtonRT], st.Buttons[ButtonSouth])
	}
	if st.Buttons[ButtonDPadLeft] != 0 || st.Buttons[ButtonDPadRight] != 0 ||
		st.Buttons[ButtonDPadUp] != 0 || st.Buttons[ButtonDPadDown] != 0 {
		t.Fatalf("expected centered axis dpad to release all directions")
	}
	if st.Axes[AxisLeftX] != 0 || st.Axes[AxisLeftY] != 0 {
		t.Fatalf("expected released split axes to be 0, got %v", st.Axes)
	}
}

func TestWebGamepadMappingStandardFirefoxSafariAndUnmapped(t *testing.T) {
	db := newMappingDB()
	loadBuiltinMappings(db)

	// 1. Standard browser mapping trusts browser layout directly.
	stdButtons := make([]float32, ButtonCount)
	stdButtons[ButtonSouth] = 1
	stdButtons[ButtonRT] = 0.75
	stdAxes := []float32{-0.5, 0.25, 0.5, -0.75}
	st := mapWebGamepad(db, 0, "Xbox Wireless Controller (STANDARD GAMEPAD Vendor: 045e Product: 0b13)", "standard", stdButtons, stdAxes, true)
	if !st.Mapped || st.Family != driver.GamepadFamilyXbox || !st.CanRumble ||
		st.Buttons[ButtonSouth] != 1 || st.Buttons[ButtonRT] != 0.75 || st.Axes[AxisLeftX] != -0.5 {
		t.Fatalf("unexpected standard web pad: %+v", st)
	}

	// 2. Firefox non-standard Switch Pro (mapping == "", 10-axis POV hat).
	swButtons := make([]float32, 14)
	swButtons[0] = 1                                                 // B -> ButtonSouth
	swButtons[1] = 1                                                 // A -> ButtonEast
	swButtons[2] = 0                                                 // Y -> ButtonWest
	swButtons[3] = 1                                                 // X -> ButtonNorth
	swButtons[6] = 1                                                 // ZL -> ButtonLT
	swButtons[9] = 1                                                 // Plus -> ButtonStart
	swAxes := []float32{0.5, -0.25, -0.5, 0.75, 0, 0, 0, 0, 0, -1.0} // axis 9 = -1.0 -> POV Up
	sw := mapWebGamepad(db, 1, "57e-2009-Pro Controller", "", swButtons, swAxes, false)
	if !sw.Mapped || sw.Family != driver.GamepadFamilyNintendo || sw.VendorID != 0x057E || sw.ProductID != 0x2009 {
		t.Fatalf("unexpected Firefox Switch Pro metadata: %+v", sw)
	}
	if sw.Buttons[ButtonSouth] != 1 || sw.Buttons[ButtonEast] != 1 || sw.Buttons[ButtonWest] != 0 || sw.Buttons[ButtonNorth] != 1 ||
		sw.Buttons[ButtonLT] != 1 || sw.Buttons[ButtonStart] != 1 || sw.Buttons[ButtonDPadUp] != 1 || sw.Buttons[ButtonDPadDown] != 0 {
		t.Fatalf("unexpected Firefox Switch Pro buttons: %+v", sw.Buttons)
	}
	if sw.Axes[AxisLeftX] != 0.5 || sw.Axes[AxisLeftY] != -0.25 || sw.Axes[AxisRightX] != -0.5 || sw.Axes[AxisRightY] != 0.75 {
		t.Fatalf("unexpected Firefox Switch Pro axes: %+v", sw.Axes)
	}

	// Neutral Firefox POV hat sentinel (> 1.05, e.g. 3.2857) must release D-pad.
	swAxes[9] = 3.285714
	sw = mapWebGamepad(db, 1, "57e-2009-Pro Controller", "", swButtons, swAxes, false)
	if sw.Buttons[ButtonDPadUp] != 0 || sw.Buttons[ButtonDPadDown] != 0 || sw.Buttons[ButtonDPadLeft] != 0 || sw.Buttons[ButtonDPadRight] != 0 {
		t.Fatalf("expected neutral Firefox POV hat to release dpad: %v", sw.Buttons[ButtonDPadUp:ButtonDPadRight+1])
	}

	// 3. Safari non-standard DualSense (mapping == "", labeled Vendor/Product ID).
	dsButtons := make([]float32, 14)
	dsButtons[0] = 1                                                       // Square -> ButtonWest
	dsButtons[1] = 1                                                       // Cross -> ButtonSouth
	dsButtons[12] = 1                                                      // PS -> ButtonHome
	dsAxes := []float32{0.2, -0.4, 0.6, 0.0, 1.0, -0.8, 0, 0, 0, 0.142857} // a3=0->LT=0.5, a4=1->RT=1, a5=-0.8->RY, a9=+1/7->Down
	ds := mapWebGamepad(db, 2, "DualSense Wireless Controller (Vendor: 054c Product: 0ce6)", "", dsButtons, dsAxes, false)
	if !ds.Mapped || ds.Family != driver.GamepadFamilyPlayStation ||
		ds.Buttons[ButtonWest] != 1 || ds.Buttons[ButtonSouth] != 1 || ds.Buttons[ButtonHome] != 1 ||
		math.Abs(float64(ds.Buttons[ButtonLT])-0.5) > 1e-5 || ds.Buttons[ButtonRT] != 1 ||
		ds.Buttons[ButtonDPadDown] != 1 || ds.Axes[AxisRightY] != -0.8 {
		t.Fatalf("unexpected Safari DualSense mapped state: %+v", ds)
	}

	// 4. Unknown non-standard pad reports Mapped == false with raw indices.
	unk := mapWebGamepad(db, 3, "1234-5678-Unknown Pad", "", []float32{0, 1, 0}, []float32{0.3, -0.6}, false)
	if unk.Mapped {
		t.Fatalf("expected unknown non-standard web pad to report Mapped == false")
	}
	if unk.Buttons[1] != 1 || unk.Axes[0] != 0.3 || unk.Axes[1] != -0.6 {
		t.Fatalf("expected raw indices preserved on unmapped pad: %+v", unk)
	}

	// Adding a user mapping maps the unknown pad.
	db.addLines(makeSDLGUID(busUSB, 0x1234, 0x5678, 0)+",Unknown Pad,a:b1,leftx:a0,lefty:a1~,platform:Web,", true)
	unkMapped := mapWebGamepad(db, 3, "1234-5678-Unknown Pad", "", []float32{0, 1, 0}, []float32{0.3, -0.6}, false)
	if !unkMapped.Mapped || unkMapped.Buttons[ButtonSouth] != 1 || unkMapped.Axes[AxisLeftY] != 0.6 {
		t.Fatalf("expected user mapping to map web pad: %+v", unkMapped)
	}
}

func TestLinuxEvdevMapperBuiltinOverrideAndFallback(t *testing.T) {
	db := newMappingDB()
	loadBuiltinMappings(db)

	// 1. Generic USB pad (DragonRise 0079:0006) using BTN_TRIGGER..BTN_BASE6.
	var keyBits [(evdevKeyMax / 8) + 1]byte
	for code := evdevBtnJoystick; code < evdevBtnJoystick+12; code++ {
		keyBits[code/8] |= 1 << (uint(code) % 8)
	}
	var absBits [(evdevAbsMax / 8) + 1]byte
	for _, code := range []int{evdevAbsX, evdevAbsY, evdevAbsZ, evdevAbsRX, evdevAbsRY, evdevAbsHat0X, evdevAbsHat0Y} {
		absBits[code/8] |= 1 << (uint(code) % 8)
	}
	ranges := map[uint16]evdevAxisRange{
		evdevAbsX:  {0, 255, 0},
		evdevAbsY:  {0, 255, 0},
		evdevAbsZ:  {0, 255, 0},
		evdevAbsRX: {0, 255, 0},
		evdevAbsRY: {0, 255, 0},
	}

	mapper := newEvdevMapper(db, busUSB, 0x0079, 0x0006, 0x0110, keyBits[:], absBits[:], ranges)
	// DragonRise Linux layout: a:b2 (BTN_THUMB2 = 0x122), b:b1 (0x121), y:b0 (0x120), rightx:a3 (ABS_RX), righty:a4 (ABS_RY).
	mapper.setKey(evdevBtnJoystick+2, 1) // b2 -> ButtonSouth
	mapper.setKey(evdevBtnJoystick+0, 1) // b0 -> ButtonNorth
	mapper.setAbs(evdevAbsX, 255)        // +1
	mapper.setAbs(evdevAbsY, 0)          // -1
	mapper.setAbs(evdevAbsRX, 0)         // -1
	mapper.setAbs(evdevAbsRY, 255)       // +1
	mapper.setAbs(evdevAbsHat0X, -1)     // D-pad Left
	mapper.setAbs(evdevAbsHat0Y, 1)      // D-pad Down

	var st driver.GamepadState
	mapper.apply(&st)
	if !st.Mapped {
		t.Fatal("expected DragonRise Linux pad to be mapped from built-in DB")
	}
	if st.Buttons[ButtonSouth] != 1 || st.Buttons[ButtonNorth] != 1 || st.Buttons[ButtonEast] != 0 {
		t.Fatalf("unexpected DragonRise buttons: %v", st.Buttons[:4])
	}
	if st.Buttons[ButtonDPadLeft] != 1 || st.Buttons[ButtonDPadDown] != 1 {
		t.Fatalf("unexpected DragonRise hat dpad: %v", st.Buttons[ButtonDPadUp:ButtonDPadRight+1])
	}
	if math.Abs(float64(st.Axes[AxisLeftX])-1) > 1e-4 || math.Abs(float64(st.Axes[AxisLeftY])+1) > 1e-4 ||
		math.Abs(float64(st.Axes[AxisRightX])+1) > 1e-4 || math.Abs(float64(st.Axes[AxisRightY])-1) > 1e-4 {
		t.Fatalf("unexpected DragonRise axes: %v", st.Axes)
	}

	// Override the built-in DragonRise mapping via user AddMappings (swap a and b).
	override := makeSDLGUID(busUSB, 0x0079, 0x0006, 0x0110) + ",Custom DragonRise,a:b0,b:b2,leftx:a0~,platform:Linux,"
	db.addLines(override, true)
	mapper.apply(&st)
	if !st.Mapped || st.Buttons[ButtonSouth] != 1 || st.Buttons[ButtonEast] != 1 || st.Buttons[ButtonNorth] != 0 {
		t.Fatalf("expected AddMappings override to remap DragonRise buttons: %v", st.Buttons[:4])
	}
	if math.Abs(float64(st.Axes[AxisLeftX])+1) > 1e-4 {
		t.Fatalf("expected AddMappings override leftx:a0~ to invert axis, got %v", st.Axes[AxisLeftX])
	}

	// 2. Standard Linux gamepad (BTN_SOUTH) not in DB falls back to the fixed Linux table.
	var stdKeyBits [(evdevKeyMax / 8) + 1]byte
	for _, code := range []int{evdevBtnSouth, evdevBtnEast, evdevBtnStart} {
		stdKeyBits[code/8] |= 1 << (uint(code) % 8)
	}
	stdMapper := newEvdevMapper(db, busUSB, 0x9999, 0x8888, 0x0100, stdKeyBits[:], absBits[:], ranges)
	stdMapper.setKey(evdevBtnSouth, 1)
	stdMapper.setKey(evdevBtnStart, 1)
	stdMapper.setAbs(evdevAbsZ, 255)
	stdMapper.apply(&st)
	if !st.Mapped || st.Buttons[ButtonSouth] != 1 || st.Buttons[ButtonStart] != 1 || st.Buttons[ButtonLT] != 1 {
		t.Fatalf("unexpected fixed-table fallback state: %+v", st)
	}

	// 3. Unknown generic BTN_TRIGGER pad not in DB reports Mapped == false.
	unkMapper := newEvdevMapper(db, busUSB, 0x7777, 0x6666, 0x0100, keyBits[:], absBits[:], ranges)
	unkMapper.setKey(evdevBtnJoystick+1, 1)
	unkMapper.apply(&st)
	if st.Mapped || st.Buttons[1] != 1 {
		t.Fatalf("expected unmapped generic evdev pad: %+v", st)
	}
}

func TestWindowsHIDDirectReportsDualShock4DualSenseSwitchPro(t *testing.T) {
	// 1. DualSense USB (report 0x01, 64 bytes).
	dsUSB := make([]byte, 64)
	dsUSB[0] = 0x01
	dsUSB[1] = 255          // LX -> +1
	dsUSB[2] = 0            // LY -> -1
	dsUSB[3] = 128          // RX -> 0
	dsUSB[4] = 255          // RY -> +1
	dsUSB[5] = 128          // L2 analog (~0.5)
	dsUSB[6] = 255          // R2 analog (1.0)
	dsUSB[8] = 0x20 | 0x02  // Cross + D-pad East
	dsUSB[9] = 0x01 | 0x20  // L1 + Options
	dsUSB[10] = 0x01 | 0x02 // PS + Touchpad click

	parsed, ok := parseDualSenseReport(dsUSB)
	if !ok || parsed.bluetooth || !parsed.touchpad || !parsed.state.Mapped || parsed.state.Family != driver.GamepadFamilyPlayStation {
		t.Fatalf("unexpected DualSense USB parse: ok=%v parsed=%+v", ok, parsed)
	}
	if parsed.state.Buttons[ButtonSouth] != 1 || parsed.state.Buttons[ButtonLB] != 1 ||
		parsed.state.Buttons[ButtonStart] != 1 || parsed.state.Buttons[ButtonHome] != 1 ||
		parsed.state.Buttons[ButtonDPadRight] != 1 || parsed.state.Buttons[ButtonRT] != 1 ||
		math.Abs(float64(parsed.state.Buttons[ButtonLT])-128.0/255.0) > 1e-4 {
		t.Fatalf("unexpected DualSense USB buttons: %+v", parsed.state.Buttons)
	}
	if parsed.state.Axes[AxisLeftX] != 1 || parsed.state.Axes[AxisLeftY] != -1 || parsed.state.Axes[AxisRightX] != 0 || parsed.state.Axes[AxisRightY] != 1 {
		t.Fatalf("unexpected DualSense USB axes: %+v", parsed.state.Axes)
	}
	if len(parsed.raw.Buttons) <= 13 || parsed.raw.Buttons[13] != 1 {
		t.Fatalf("expected DualSense touchpad raw button 13 == 1, got %v", parsed.raw.Buttons)
	}

	// 2. DualSense Bluetooth full report (0x31, 78 bytes).
	dsBT := make([]byte, 78)
	dsBT[0] = 0x31
	dsBT[1] = 0x01
	dsBT[2] = 0   // LX -> -1
	dsBT[3] = 255 // LY -> +1
	dsBT[4] = 128
	dsBT[5] = 128
	dsBT[6] = 255         // L2
	dsBT[7] = 0           // R2
	dsBT[9] = 0x80 | 0x00 // Triangle + D-pad North
	dsBT[10] = 0x10       // Create (Back)
	dsBT[11] = 0x02       // Touchpad
	parsedBT, ok := parseDualSenseReport(dsBT)
	if !ok || !parsedBT.bluetooth || !parsedBT.touchpad ||
		parsedBT.state.Buttons[ButtonNorth] != 1 || parsedBT.state.Buttons[ButtonDPadUp] != 1 ||
		parsedBT.state.Buttons[ButtonBack] != 1 || parsedBT.state.Buttons[ButtonLT] != 1 ||
		parsedBT.state.Axes[AxisLeftX] != -1 || parsedBT.state.Axes[AxisLeftY] != 1 {
		t.Fatalf("unexpected DualSense BT full parse: ok=%v parsed=%+v", ok, parsedBT)
	}

	// 3. DualSense Bluetooth minimal report (0x01, 10 bytes — DS4 byte order).
	dsBTMin := []byte{0x01, 128, 128, 128, 128, 0x40 | 0x04, 0x02, 0x01, 0, 255} // Circle + D-pad South, R1, PS, R2=255
	parsedMin, ok := parseDualSenseReport(dsBTMin)
	if !ok || !parsedMin.bluetooth || parsedMin.state.Buttons[ButtonEast] != 1 ||
		parsedMin.state.Buttons[ButtonDPadDown] != 1 || parsedMin.state.Buttons[ButtonRB] != 1 ||
		parsedMin.state.Buttons[ButtonHome] != 1 || parsedMin.state.Buttons[ButtonRT] != 1 {
		t.Fatalf("unexpected DualSense BT minimal parse: ok=%v parsed=%+v", ok, parsedMin)
	}

	// 4. DualShock 4 Bluetooth full report (0x11, 78 bytes).
	ds4BT := make([]byte, 78)
	ds4BT[0] = 0x11
	ds4BT[1] = 0xC0
	ds4BT[3] = 128
	ds4BT[4] = 128
	ds4BT[5] = 0 // RX -> -1
	ds4BT[6] = 128
	ds4BT[7] = 0x10 | 0x06 // Square + D-pad West
	ds4BT[8] = 0x40        // L3
	ds4BT[9] = 0x02        // Touchpad
	ds4BT[10] = 255        // L2
	ds4Parsed, ok := parseDualShock4Report(ds4BT)
	if !ok || !ds4Parsed.bluetooth || !ds4Parsed.touchpad ||
		ds4Parsed.state.Buttons[ButtonWest] != 1 || ds4Parsed.state.Buttons[ButtonDPadLeft] != 1 ||
		ds4Parsed.state.Buttons[ButtonLeftStick] != 1 || ds4Parsed.state.Buttons[ButtonLT] != 1 ||
		ds4Parsed.state.Axes[AxisRightX] != -1 {
		t.Fatalf("unexpected DS4 BT parse: ok=%v parsed=%+v", ok, ds4Parsed)
	}

	// 5. DualShock 4 & DualSense output reports (rumble + lightbar + BT CRC32).
	ds4OutUSB := buildDualShock4OutputReport(false, 1.0, 0.5, 0x10, 0x20, 0x30)
	if len(ds4OutUSB) != 32 || ds4OutUSB[0] != 0x05 || ds4OutUSB[4] != 128 || ds4OutUSB[5] != 255 ||
		ds4OutUSB[6] != 0x10 || ds4OutUSB[7] != 0x20 || ds4OutUSB[8] != 0x30 {
		t.Fatalf("unexpected DS4 USB output packet: %x", ds4OutUSB[:10])
	}
	ds5OutBT := buildDualSenseOutputReport(true, 0.5, 1.0, 0x00, 0x20, 0x80)
	if len(ds5OutBT) != 78 || ds5OutBT[0] != 0x31 || ds5OutBT[1] != 0x02 || ds5OutBT[4] != 255 || ds5OutBT[5] != 128 ||
		ds5OutBT[46] != 0x00 || ds5OutBT[47] != 0x20 || ds5OutBT[48] != 0x80 {
		t.Fatalf("unexpected DualSense BT output packet header/leds")
	}
	h := crc32.NewIEEE()
	_, _ = h.Write([]byte{0xA2})
	_, _ = h.Write(ds5OutBT[:74])
	if gotCRC := binary.LittleEndian.Uint32(ds5OutBT[74:78]); gotCRC != h.Sum32() {
		t.Fatalf("DualSense BT CRC32 = 0x%08x, want 0x%08x", gotCRC, h.Sum32())
	}

	// 6. Switch Pro full report (0x30, USB & BT) with 12-bit packed sticks (+Y up -> W3C -Y up).
	swFull := make([]byte, 49)
	swFull[0] = 0x30
	swFull[3] = 0x04 | 0x80 // B (South) + ZR (RT)
	swFull[4] = 0x02 | 0x10 // Plus (Start) + Home
	swFull[5] = 0x02 | 0x40 // D-pad Up + L (LB)
	// Pack left stick: lx=3500 (full right), ly=3500 (full up -> W3C -1).
	lx, ly := uint16(3500), uint16(3500)
	swFull[6] = byte(lx & 0xFF)
	swFull[7] = byte((lx>>8)&0x0F) | byte((ly&0x0F)<<4)
	swFull[8] = byte(ly >> 4)
	// Pack right stick centered (2048, 2048).
	rx, ry := uint16(2048), uint16(2048)
	swFull[9] = byte(rx & 0xFF)
	swFull[10] = byte((rx>>8)&0x0F) | byte((ry&0x0F)<<4)
	swFull[11] = byte(ry >> 4)

	swSt, _, ok := parseSwitchProReport(swFull)
	if !ok || !swSt.Mapped || swSt.Family != driver.GamepadFamilyNintendo ||
		swSt.Buttons[ButtonSouth] != 1 || swSt.Buttons[ButtonRT] != 1 ||
		swSt.Buttons[ButtonStart] != 1 || swSt.Buttons[ButtonHome] != 1 ||
		swSt.Buttons[ButtonDPadUp] != 1 || swSt.Buttons[ButtonLB] != 1 {
		t.Fatalf("unexpected Switch Pro 0x30 buttons: ok=%v st=%+v", ok, swSt)
	}
	if swSt.Axes[AxisLeftX] < 0.95 || swSt.Axes[AxisLeftY] > -0.95 || swSt.Axes[AxisRightX] != 0 || swSt.Axes[AxisRightY] != 0 {
		t.Fatalf("unexpected Switch Pro 0x30 axes: %+v", swSt.Axes)
	}
	// Three IMU samples: X = 13371 (~936 deg/s at 0.070 deg/s/LSB), Y = -13371, Z = 0.
	for _, off := range []int{19, 31, 43} {
		binary.LittleEndian.PutUint16(swFull[off:], uint16(13371))
		binary.LittleEndian.PutUint16(swFull[off+2:], uint16(65536-13371))
		binary.LittleEndian.PutUint16(swFull[off+4:], 0)
	}
	swSt, _, ok = parseSwitchProReport(swFull)
	wantGyro := 13371.0 * 0.070 * math.Pi / 180.0
	if !ok || !swSt.Motion.Present ||
		math.Abs(float64(swSt.Motion.GyroX)-wantGyro) > 1e-3 ||
		math.Abs(float64(swSt.Motion.GyroY)) > 1e-3 ||
		math.Abs(float64(swSt.Motion.GyroZ)+wantGyro) > 1e-3 {
		t.Fatalf("unexpected Switch Pro 0x30 motion: ok=%v st=%+v", ok, swSt)
	}
	// Subcommand replies (0x21) carry reply payloads in bytes 13..48, never IMU data.
	swSub := append([]byte(nil), swFull...)
	swSub[0] = 0x21
	if subSt, _, ok := parseSwitchProReport(swSub); !ok || subSt.Motion.Present {
		t.Fatalf("Switch Pro 0x21 reply must not report motion: ok=%v motion=%+v", ok, subSt.Motion)
	}
	// A truncated 0x30 report (< 49 bytes) parses buttons/axes without reporting motion.
	if shortSt, _, ok := parseSwitchProReport(swFull[:20]); !ok || shortSt.Motion.Present {
		t.Fatalf("short Switch Pro 0x30 report must not report motion: ok=%v motion=%+v", ok, shortSt.Motion)
	}
	// Verify driver->Pad motion conversion preserves gyroscope radians/sec.
	pads := fromDriverPads([]driver.GamepadState{swSt})
	if len(pads) != 1 || !pads[0].Motion.Present ||
		math.Abs(float64(pads[0].Motion.GyroX)-wantGyro) > 1e-3 ||
		math.Abs(float64(pads[0].Motion.GyroZ)+wantGyro) > 1e-3 {
		t.Fatalf("fromDriverPads dropped motion: %+v", pads)
	}

	// 7. Switch Pro Bluetooth simple report (0x3F).
	swSimple := make([]byte, 12)
	swSimple[0] = 0x3F
	swSimple[1] = 0x02 | 0x40                           // A (East) + ZL (LT)
	swSimple[2] = 0x01                                  // Minus (Back)
	swSimple[3] = 0x06                                  // D-pad West
	binary.LittleEndian.PutUint16(swSimple[4:6], 0)     // LX = -1
	binary.LittleEndian.PutUint16(swSimple[6:8], 65535) // LY = +1
	binary.LittleEndian.PutUint16(swSimple[8:10], 32768)
	binary.LittleEndian.PutUint16(swSimple[10:12], 32768)
	swBT, _, ok := parseSwitchProReport(swSimple)
	if !ok || !swBT.Mapped || swBT.Family != driver.GamepadFamilyNintendo ||
		swBT.Buttons[ButtonEast] != 1 || swBT.Buttons[ButtonLT] != 1 ||
		swBT.Buttons[ButtonBack] != 1 || swBT.Buttons[ButtonDPadLeft] != 1 ||
		swBT.Axes[AxisLeftX] != -1 || swBT.Axes[AxisLeftY] != 1 {
		t.Fatalf("unexpected Switch Pro 0x3F state: ok=%v st=%+v", ok, swBT)
	}
	if swBT.Motion.Present {
		t.Fatalf("Switch Pro 0x3F simple report must not report motion: %+v", swBT.Motion)
	}

	// 8. Switch Pro USB init packets & XInput path filtering.
	if pkts := buildSwitchProInitPackets(); len(pkts) != 4 || pkts[0][0] != 0x80 || pkts[1][1] != 0x04 || pkts[2][10] != 0x03 || pkts[3][10] != 0x40 || pkts[3][11] != 0x01 {
		t.Fatalf("unexpected Switch Pro init packets")
	}
	if !isXInputDevicePath(`\\?\HID#VID_045E&PID_0B13&IG_00#7&1234&0&0000#{4d1e55b2-f16f-11cf-88cb-001111000030}`) {
		t.Fatal("expected IG_00 path to be detected as XInput")
	}
	if isXInputDevicePath(`\\?\HID#VID_054C&PID_0CE6#7&1234&0&0000#{4d1e55b2-f16f-11cf-88cb-001111000030}`) {
		t.Fatal("DualSense HID path must not be detected as XInput")
	}

	// 9. Generic HID axis and hat normalization helpers.
	if got := normalizeHIDAxis(128, 0, 255); math.Abs(float64(got)) > 0.01 {
		t.Fatalf("normalizeHIDAxis(128, 0, 255) = %v, want ~0", got)
	}
	if got := normalizeHIDAxis(0, 0, 255); got != -1 {
		t.Fatalf("normalizeHIDAxis(0, 0, 255) = %v, want -1", got)
	}
	if got := hidHatToSDL(0, 0, 7); got != hatUp {
		t.Fatalf("hidHatToSDL(0, 0, 7) = %d, want %d", got, hatUp)
	}
	if got := hidHatToSDL(8, 0, 7); got != hatCentered {
		t.Fatalf("hidHatToSDL(8, 0, 7) = %d, want 0", got)
	}
	if got := hidHatToSDL(2, 1, 4); got != hatRight {
		t.Fatalf("4-way hidHatToSDL(2, 1, 4) = %d, want %d", got, hatRight)
	}
}

func TestAddMappingsAndPadMappedPropagation(t *testing.T) {
	guid := makeSDLGUID(busUSB, 0xCAFE, 0xBABE, 0)
	if n := AddMappings("# test\n" + guid + ",Cafe Pad,a:b0,b:b1,"); n != 1 {
		t.Fatalf("AddMappings returned %d, want 1", n)
	}
	if m := globalMappingDB().lookup(guid, mappingPlatformLinux, false); m == nil || m.name != "Cafe Pad" {
		t.Fatalf("expected global AddMappings entry to be found, got %+v", m)
	}

	root := core.NewRoot(core.RootOptions{})
	defer root.Dispose()
	src := &mockSource{
		pads: []driver.GamepadState{
			{ID: 0, Name: "Mapped Pad", Mapped: true},
			{ID: 1, Name: "Unmapped Pad", Mapped: false},
		},
	}
	unbind := driver.BindGamepadSource(root, src)
	defer unbind()

	pads := Pads(root)
	if len(pads) != 2 || !pads[0].Mapped || pads[1].Mapped {
		t.Fatalf("unexpected Pad.Mapped propagation: %+v", pads)
	}
	p0, ok0 := State(root, 0)
	p1, ok1 := State(root, 1)
	if !ok0 || !p0.Mapped || !ok1 || p1.Mapped {
		t.Fatalf("unexpected State.Mapped propagation: p0=%+v p1=%+v", p0, p1)
	}
}
