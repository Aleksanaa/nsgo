package gamepad

import "github.com/nsgo-dev/nsgo/internal/driver"

// Linux input event codes from <linux/input-event-codes.h> shared by the
// portable evdev mapper and the Linux backend.
const (
	evdevBtnJoystick = 0x120
	evdevBtnSouth    = 0x130 // BTN_SOUTH / BTN_A
	evdevBtnEast     = 0x131 // BTN_EAST / BTN_B
	evdevBtnNorth    = 0x133 // BTN_NORTH / BTN_X (top face button)
	evdevBtnWest     = 0x134 // BTN_WEST / BTN_Y (left face button)
	evdevBtnTL       = 0x136 // Left bumper
	evdevBtnTR       = 0x137 // Right bumper
	evdevBtnTL2      = 0x138 // Left trigger (digital)
	evdevBtnTR2      = 0x139 // Right trigger (digital)
	evdevBtnSelect   = 0x13a
	evdevBtnStart    = 0x13b
	evdevBtnMode     = 0x13c // Home / Guide
	evdevBtnThumbL   = 0x13d
	evdevBtnThumbR   = 0x13e

	evdevBtnDPadUp    = 0x220
	evdevBtnDPadDown  = 0x221
	evdevBtnDPadLeft  = 0x222
	evdevBtnDPadRight = 0x223

	evdevKeyMax = 0x2ff

	evdevAbsX      = 0x00
	evdevAbsY      = 0x01
	evdevAbsZ      = 0x02 // Left trigger (analog)
	evdevAbsRX     = 0x03
	evdevAbsRY     = 0x04
	evdevAbsRZ     = 0x05 // Right trigger (analog)
	evdevAbsHat0X  = 0x10
	evdevAbsHat0Y  = 0x11
	evdevAbsHat3Y  = 0x17
	evdevAbsMTSlot = 0x2f
	evdevAbsMTMax  = 0x3e
	evdevAbsMax    = 0x3f
)

type evdevAxisRange struct {
	minimum int32
	maximum int32
	flat    int32
}

type evdevHatAxis struct {
	hatIdx int
	isY    bool
}

// evdevMapper translates Linux evdev key and absolute-axis events into a
// driver.GamepadState using SDL's Linux evdev numbering and the mapping
// database, falling back to the standard Linux Gamepad Specification table.
type evdevMapper struct {
	db              *mappingDB
	guid            string
	hasStandardKeys bool
	hasTrigger      [2]bool

	keyToBtn  map[uint16]int
	keyCodes  []uint16
	absToAxis map[uint16]int
	hatAxes   map[uint16]evdevHatAxis
	absRanges map[uint16]evdevAxisRange
	absCodes  []uint16

	rawButtons []float32
	rawAxes    []float32
	rawHats    []uint8

	keyValues map[uint16]int32
	absValues map[uint16]int32

	lookedUp  bool
	cachedGen uint64
	mapping   *controllerMapping
}

func newEvdevMapper(db *mappingDB, bustype, vendor, product, version uint16, keyBits, absBits []byte, absRanges map[uint16]evdevAxisRange) *evdevMapper {
	m := &evdevMapper{
		db:              db,
		guid:            makeSDLGUID(bustype, vendor, product, version),
		hasStandardKeys: testEvdevBit(keyBits, evdevBtnSouth) || testEvdevBit(keyBits, evdevBtnEast),
		keyToBtn:        map[uint16]int{},
		absToAxis:       map[uint16]int{},
		hatAxes:         map[uint16]evdevHatAxis{},
		absRanges:       map[uint16]evdevAxisRange{},
		keyValues:       map[uint16]int32{},
		absValues:       map[uint16]int32{},
	}

	// Follow SDL2 Linux evdev button numbering: BTN_JOYSTICK..KEY_MAX first,
	// then 1..BTN_JOYSTICK-1.
	nButtons := 0
	for code := evdevBtnJoystick; code <= evdevKeyMax; code++ {
		if testEvdevBit(keyBits, code) {
			c := uint16(code)
			m.keyToBtn[c] = nButtons
			m.keyCodes = append(m.keyCodes, c)
			nButtons++
		}
	}
	for code := 1; code < evdevBtnJoystick; code++ {
		if testEvdevBit(keyBits, code) {
			c := uint16(code)
			m.keyToBtn[c] = nButtons
			m.keyCodes = append(m.keyCodes, c)
			nButtons++
		}
	}
	m.rawButtons = make([]float32, nButtons)

	// Hats: ABS_HAT0X..ABS_HAT3Y grouped into X/Y pairs.
	nHats := 0
	for hat := range 4 {
		cx := uint16(evdevAbsHat0X + hat*2)
		cy := uint16(evdevAbsHat0Y + hat*2)
		hasX := testEvdevBit(absBits, int(cx))
		hasY := testEvdevBit(absBits, int(cy))
		if hasX || hasY {
			if hasX {
				m.hatAxes[cx] = evdevHatAxis{hatIdx: nHats, isY: false}
				m.absCodes = append(m.absCodes, cx)
				if r, ok := absRanges[cx]; ok {
					m.absRanges[cx] = r
				}
			}
			if hasY {
				m.hatAxes[cy] = evdevHatAxis{hatIdx: nHats, isY: true}
				m.absCodes = append(m.absCodes, cy)
				if r, ok := absRanges[cy]; ok {
					m.absRanges[cy] = r
				}
			}
			nHats++
		}
	}
	m.rawHats = make([]uint8, nHats)

	// Axes: 0..ABS_MAX excluding hats (0x10..0x17) and multitouch (0x2f..0x3e).
	nAxes := 0
	for code := 0; code <= evdevAbsMax; code++ {
		if (code >= evdevAbsHat0X && code <= evdevAbsHat3Y) || (code >= evdevAbsMTSlot && code <= evdevAbsMTMax) {
			continue
		}
		if !testEvdevBit(absBits, code) {
			continue
		}
		c := uint16(code)
		r, ok := absRanges[c]
		if !ok {
			continue
		}
		m.absRanges[c] = r
		m.absToAxis[c] = nAxes
		m.absCodes = append(m.absCodes, c)
		if c == evdevAbsZ {
			m.hasTrigger[0] = true
		} else if c == evdevAbsRZ {
			m.hasTrigger[1] = true
		}
		nAxes++
	}
	m.rawAxes = make([]float32, nAxes)
	return m
}

func (m *evdevMapper) setAbsRange(code uint16, r evdevAxisRange) {
	m.absRanges[code] = r
}

func (m *evdevMapper) setKey(code uint16, value int32) {
	m.keyValues[code] = value
	if idx, ok := m.keyToBtn[code]; ok {
		if value != 0 {
			m.rawButtons[idx] = 1
		} else {
			m.rawButtons[idx] = 0
		}
	}
}

func (m *evdevMapper) setAbs(code uint16, value int32) {
	m.absValues[code] = value
	if ha, ok := m.hatAxes[code]; ok {
		if ha.isY {
			m.rawHats[ha.hatIdx] &^= hatUp | hatDown
			if value < 0 {
				m.rawHats[ha.hatIdx] |= hatUp
			} else if value > 0 {
				m.rawHats[ha.hatIdx] |= hatDown
			}
		} else {
			m.rawHats[ha.hatIdx] &^= hatLeft | hatRight
			if value < 0 {
				m.rawHats[ha.hatIdx] |= hatLeft
			} else if value > 0 {
				m.rawHats[ha.hatIdx] |= hatRight
			}
		}
		return
	}
	if idx, ok := m.absToAxis[code]; ok {
		if r, ok := m.absRanges[code]; ok {
			m.rawAxes[idx] = normalizeEvdevAxis(value, r.minimum, r.maximum, r.flat)
		}
	}
}

func (m *evdevMapper) resolveMapping() *controllerMapping {
	gen := m.db.generation()
	if !m.lookedUp || m.cachedGen != gen {
		m.mapping = m.db.lookup(m.guid, mappingPlatformLinux, false)
		m.cachedGen = gen
		m.lookedUp = true
	}
	return m.mapping
}

// apply writes the current mapped state into dst, keeping dst's metadata fields
// (ID, Name, VendorID, ProductID, Family, CanRumble) intact.
func (m *evdevMapper) apply(dst *driver.GamepadState) {
	raw := rawGamepadInput{
		Buttons: m.rawButtons,
		Axes:    m.rawAxes,
		Hats:    m.rawHats,
	}
	if mp := m.resolveMapping(); mp != nil {
		mp.apply(raw, dst)
		return
	}
	if m.hasStandardKeys {
		m.applyStandardFallback(dst)
		return
	}
	copyRawUnmapped(raw, dst)
}

func (m *evdevMapper) applyStandardFallback(dst *driver.GamepadState) {
	dst.Buttons = [driver.GamepadButtonCount]float32{}
	dst.Axes = [driver.GamepadAxisCount]float32{}
	dst.Mapped = true

	btn := func(code uint16) float32 {
		if m.keyValues[code] != 0 {
			return 1
		}
		return 0
	}
	dst.Buttons[ButtonSouth] = btn(evdevBtnSouth)
	dst.Buttons[ButtonEast] = btn(evdevBtnEast)
	dst.Buttons[ButtonWest] = btn(evdevBtnWest)
	dst.Buttons[ButtonNorth] = btn(evdevBtnNorth)
	dst.Buttons[ButtonLB] = btn(evdevBtnTL)
	dst.Buttons[ButtonRB] = btn(evdevBtnTR)
	if !m.hasTrigger[0] {
		dst.Buttons[ButtonLT] = btn(evdevBtnTL2)
	}
	if !m.hasTrigger[1] {
		dst.Buttons[ButtonRT] = btn(evdevBtnTR2)
	}
	dst.Buttons[ButtonBack] = btn(evdevBtnSelect)
	dst.Buttons[ButtonStart] = btn(evdevBtnStart)
	dst.Buttons[ButtonLeftStick] = btn(evdevBtnThumbL)
	dst.Buttons[ButtonRightStick] = btn(evdevBtnThumbR)
	dst.Buttons[ButtonHome] = btn(evdevBtnMode)
	dst.Buttons[ButtonDPadUp] = btn(evdevBtnDPadUp)
	dst.Buttons[ButtonDPadDown] = btn(evdevBtnDPadDown)
	dst.Buttons[ButtonDPadLeft] = btn(evdevBtnDPadLeft)
	dst.Buttons[ButtonDPadRight] = btn(evdevBtnDPadRight)

	if r, ok := m.absRanges[evdevAbsX]; ok {
		dst.Axes[AxisLeftX] = normalizeEvdevAxis(m.absValues[evdevAbsX], r.minimum, r.maximum, r.flat)
	}
	if r, ok := m.absRanges[evdevAbsY]; ok {
		dst.Axes[AxisLeftY] = normalizeEvdevAxis(m.absValues[evdevAbsY], r.minimum, r.maximum, r.flat)
	}
	if r, ok := m.absRanges[evdevAbsRX]; ok {
		dst.Axes[AxisRightX] = normalizeEvdevAxis(m.absValues[evdevAbsRX], r.minimum, r.maximum, r.flat)
	}
	if r, ok := m.absRanges[evdevAbsRY]; ok {
		dst.Axes[AxisRightY] = normalizeEvdevAxis(m.absValues[evdevAbsRY], r.minimum, r.maximum, r.flat)
	}
	if r, ok := m.absRanges[evdevAbsZ]; ok {
		dst.Buttons[ButtonLT] = normalizeEvdevTrigger(m.absValues[evdevAbsZ], r.minimum, r.maximum)
	}
	if r, ok := m.absRanges[evdevAbsRZ]; ok {
		dst.Buttons[ButtonRT] = normalizeEvdevTrigger(m.absValues[evdevAbsRZ], r.minimum, r.maximum)
	}
	if _, ok := m.hatAxes[evdevAbsHat0X]; ok {
		v := m.absValues[evdevAbsHat0X]
		if v < 0 {
			dst.Buttons[ButtonDPadLeft] = 1
		} else if v > 0 {
			dst.Buttons[ButtonDPadRight] = 1
		}
	}
	if _, ok := m.hatAxes[evdevAbsHat0Y]; ok {
		v := m.absValues[evdevAbsHat0Y]
		if v < 0 {
			dst.Buttons[ButtonDPadUp] = 1
		} else if v > 0 {
			dst.Buttons[ButtonDPadDown] = 1
		}
	}
}

func testEvdevBit(bits []byte, bit int) bool {
	if bit < 0 || bit/8 >= len(bits) {
		return false
	}
	return bits[bit/8]&(1<<(uint(bit)%8)) != 0
}
