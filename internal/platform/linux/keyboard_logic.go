package linux

import (
	"strings"
	"unicode"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// IBus modifier bitmask and navigation keysym constants (from ibustypes.h / ibuskeysyms.h).
const (
	ibusShiftMask   uint32 = 1 << 0
	ibusControlMask uint32 = 1 << 2
	ibusMod1Mask    uint32 = 1 << 3 // Alt
	ibusSuperMask   uint32 = 1 << 26
	ibusMetaMask    uint32 = 1 << 28
	ibusReleaseMask uint32 = 1 << 30

	ibusKeyLeft  uint32 = 0xFF51 // XK_Left / IBUS_KEY_Left
	ibusKeyRight uint32 = 0xFF53 // XK_Right / IBUS_KEY_Right
)

type ibusForwardKey struct {
	keyval  uint32
	keycode uint32
	state   uint32
}

// ibusAdjustCursorKeys returns the ForwardKeyEvent signals needed to move the
// IBus client caret by offset characters (Left for negative, Right for
// positive, empty for 0).
func ibusAdjustCursorKeys(offset int) []ibusForwardKey {
	if offset == 0 {
		return nil
	}
	keyval := ibusKeyRight
	n := offset
	if offset < 0 {
		keyval = ibusKeyLeft
		n = -offset
	}
	events := make([]ibusForwardKey, n)
	for i := range events {
		events[i] = ibusForwardKey{keyval: keyval}
	}
	return events
}

// ibusMarkedCursorPos converts Session.SetMarkedText's UTF-16 selection range
// into IBus UpdatePreeditText's character (rune) cursor_pos.
func ibusMarkedCursorPos(text string, selectedLocation, selectedLength int) uint32 {
	loc, _ := driver.ClampMarkedSelection(text, selectedLocation, selectedLength)
	return uint32(driver.UTF16ToRuneOffset(text, loc))
}

var ibusSpecialKeyNames = map[uint32]string{
	0xFF0D:       "enter",
	0xFF8D:       "enter",
	0xFF1B:       "escape",
	0xFF09:       "tab",
	0xFE20:       "tab",
	0x0020:       "space",
	0xFF08:       "backspace",
	0xFFFF:       "delete",
	ibusKeyLeft:  "left",
	0xFF52:       "up",
	ibusKeyRight: "right",
	0xFF54:       "down",
	0xFF50:       "home",
	0xFF57:       "end",
	0xFF55:       "pageup",
	0xFF56:       "pagedown",
	0xFFBE:       "f1",
	0xFFBF:       "f2",
	0xFFC0:       "f3",
	0xFFC1:       "f4",
	0xFFC2:       "f5",
	0xFFC3:       "f6",
	0xFFC4:       "f7",
	0xFFC5:       "f8",
	0xFFC6:       "f9",
	0xFFC7:       "f10",
	0xFFC8:       "f11",
	0xFFC9:       "f12",
	0xFFE1:       "shift",
	0xFFE2:       "shift",
	0xFFE3:       "ctrl",
	0xFFE4:       "ctrl",
	0xFFE9:       "alt",
	0xFFEA:       "alt",
	0xFFEB:       "meta",
	0xFFEC:       "meta",
}

// ibusKeyEvent converts an IBus ProcessKeyEvent(keyval, keycode, state) tuple
// into a portable driver.KeyboardKeyEvent.
func ibusKeyEvent(keyval, _ uint32, state uint32) driver.KeyboardKeyEvent {
	release := state&ibusReleaseMask != 0
	mods := driver.Modifiers{
		Shift:    state&ibusShiftMask != 0,
		Control:  state&ibusControlMask != 0,
		Alt:      state&ibusMod1Mask != 0,
		Platform: state&(ibusSuperMask|ibusMetaMask) != 0,
	}
	name := ibusSpecialKeyNames[keyval]
	var text string
	if name == "" {
		var r rune
		switch {
		case keyval >= 0x0020 && keyval <= 0x007E:
			r = rune(keyval)
		case keyval >= 0x01000100 && keyval <= 0x0110FFFF:
			r = rune(keyval & 0x00FFFFFF)
		}
		if r != 0 && unicode.IsPrint(r) {
			name = strings.ToLower(string(r))
			if !release {
				text = string(r)
			}
		}
	} else if name == "space" && !release {
		text = " "
	}
	return driver.KeyboardKeyEvent{
		Key:       name,
		Text:      text,
		Modifiers: mods,
		Release:   release,
	}
}

// ibusPurposeToTraits converts IBus InputPurpose / InputHints values into
// portable driver.KeyboardTraits.
func ibusPurposeToTraits(purpose, _ uint32) driver.KeyboardTraits {
	tr := driver.KeyboardTraits{HasFullAccess: true}
	switch purpose {
	case 1: // IBUS_INPUT_PURPOSE_ALPHA
		tr.Kind = driver.KeyboardInputASCII
	case 2: // IBUS_INPUT_PURPOSE_DIGITS
		tr.Kind = driver.KeyboardInputNumberPad
	case 3: // IBUS_INPUT_PURPOSE_NUMBER
		tr.Kind = driver.KeyboardInputDecimalPad
	case 4: // IBUS_INPUT_PURPOSE_PHONE
		tr.Kind = driver.KeyboardInputPhonePad
	case 5: // IBUS_INPUT_PURPOSE_URL
		tr.Kind = driver.KeyboardInputURL
	case 6: // IBUS_INPUT_PURPOSE_EMAIL
		tr.Kind = driver.KeyboardInputEmail
	case 8: // IBUS_INPUT_PURPOSE_PASSWORD
		tr.Secure = true
	case 9: // IBUS_INPUT_PURPOSE_PIN
		tr.Kind = driver.KeyboardInputNumberPad
		tr.Secure = true
	}
	return tr
}

// splitIBusSurrounding converts an IBus surrounding text string and rune-based
// cursor/anchor offsets into a driver.KeyboardDocumentContext.
func splitIBusSurrounding(text string, cursorPos, anchorPos uint32) driver.KeyboardDocumentContext {
	runes := []rune(text)
	n := len(runes)
	c := min(int(cursorPos), n)
	a := min(int(anchorPos), n)
	start, end := c, a
	if start > end {
		start, end = end, start
	}
	return driver.KeyboardDocumentContext{
		Before:   string(runes[:start]),
		Selected: string(runes[start:end]),
		After:    string(runes[end:]),
		HasText:  n > 0,
	}
}

// ibusBusName returns a valid D-Bus well-known name for the keyboard ID.
func ibusBusName(id string) string {
	id = strings.TrimSpace(id)
	if id != "" && strings.Contains(id, ".") {
		valid := true
		for seg := range strings.SplitSeq(id, ".") {
			if seg == "" || (seg[0] >= '0' && seg[0] <= '9') {
				valid = false
				break
			}
			for _, r := range seg {
				if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
					valid = false
					break
				}
			}
		}
		if valid {
			return id
		}
	}
	return "org.freedesktop.IBus.NSGoKeyboard"
}
