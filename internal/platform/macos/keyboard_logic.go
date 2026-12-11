package macos

import (
	"strings"
	"unicode"
	"unicode/utf16"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const macNSNotFound = ^uint(0) >> 1

// macKeyboardKeyNames maps macOS virtual key codes to NSGo's canonical key names
// (matching core.KeyEvent).
var macKeyboardKeyNames = map[uint16]string{
	36: "enter", 76: "enter", 53: "escape", 48: "tab", 49: "space", 51: "backspace", 117: "delete",
	126: "up", 125: "down", 123: "left", 124: "right", 115: "home", 119: "end", 116: "pageup", 121: "pagedown",
	122: "f1", 120: "f2", 99: "f3", 118: "f4", 96: "f5", 97: "f6", 98: "f7", 100: "f8", 101: "f9",
	109: "f10", 103: "f11", 111: "f12",
	56: "shift", 60: "shift", 59: "ctrl", 62: "ctrl", 58: "alt", 61: "alt", 55: "meta", 54: "meta",
}

// macEventModifiers converts AppKit NSEventModifierFlags into driver.Modifiers.
func macEventModifiers(flags uint) driver.Modifiers {
	const (
		shift   = 1 << 17
		control = 1 << 18
		option  = 1 << 19
		command = 1 << 20
	)
	return driver.Modifiers{
		Shift:    flags&shift != 0,
		Control:  flags&control != 0,
		Alt:      flags&option != 0,
		Platform: flags&command != 0,
	}
}

// buildMacKeyboardKeyEvent converts raw AppKit NSEvent fields into a portable
// driver.KeyboardKeyEvent.
func buildMacKeyboardKeyEvent(keyCode uint16, unshiftedChars, chars string, flags uint, repeat, release bool) driver.KeyboardKeyEvent {
	name := macKeyboardKeyNames[keyCode]
	if name == "" && unshiftedChars != "" {
		name = strings.ToLower(unshiftedChars)
	}
	text := ""
	if !release && chars != "" {
		r := []rune(chars)
		if len(r) > 0 && unicode.IsPrint(r[0]) && !(r[0] >= 0xF700 && r[0] <= 0xF8FF) {
			text = chars
		}
	}
	return driver.KeyboardKeyEvent{
		Key:       name,
		Text:      text,
		Code:      driver.AppKitKeyCode(keyCode),
		Modifiers: macEventModifiers(flags),
		Repeat:    repeat,
		Release:   release,
	}
}

// appKitToTopLeft converts an AppKit bottom-left screen rectangle into NSGo's
// top-left screen coordinates using the primary screen's height.
func appKitToTopLeft(x, y, w, h, primaryHeight float64) driver.Bounds {
	return driver.Bounds{
		Origin: driver.Point{X: driver.Points(x), Y: driver.Points(primaryHeight - (y + h))},
		Size:   driver.Size{Width: driver.Points(w), Height: driver.Points(h)},
	}
}

// topLeftToAppKit converts an NSGo top-left screen rectangle back into AppKit's
// bottom-left screen coordinates using the primary screen's height.
func topLeftToAppKit(b driver.Bounds, primaryHeight float64) (x, y, w, h float64) {
	w = float64(b.Size.Width)
	h = float64(b.Size.Height)
	x = float64(b.Origin.X)
	y = primaryHeight - (float64(b.Origin.Y) + h)
	return x, y, w, h
}

// macDeleteBackwardWindow returns the UTF-16 range immediately before selLoc to
// query from IMKTextInput.attributedSubstringFromRange: before computing a
// DeleteBackward replacement range. It asks for up to 2*remaining+1 UTF-16 code
// units so even if start lands on the low surrogate of an earlier astral
// character, at least 2*remaining valid code units remain for walking back
// remaining runes.
func macDeleteBackwardWindow(selLoc, selLen uint, count int) (start, length uint, ok bool) {
	if count <= 0 || selLoc == macNSNotFound || selLoc == 0 {
		return 0, 0, false
	}
	remaining := count
	if selLen > 0 {
		remaining--
	}
	if remaining <= 0 {
		return 0, 0, false
	}
	want := selLoc
	if uint(remaining) < selLoc/2 {
		want = uint(remaining)*2 + 1
	}
	return selLoc - want, want, true
}

// macDeleteBackwardRange computes the UTF-16 replacement range (location, length)
// for DeleteBackward(count) given the client's current UTF-16 selectedRange
// (selLoc, selLen) and the surrounding text immediately preceding selLoc.
// When a selection is active (selLen > 0), removing it consumes one step of
// count, matching iOS UITextDocumentProxy and nsgotest. Any remaining steps walk
// backward over runes in before so UTF-16 surrogate pairs are never split. If
// before does not cover all remaining steps (for example when a client does not
// expose surrounding text), leftover steps fall back to 1 UTF-16 unit each up
// to selLoc. Returns ok=false when nothing should be deleted.
func macDeleteBackwardRange(selLoc, selLen uint, count int, before string) (loc, length uint, ok bool) {
	if count <= 0 || selLoc == macNSNotFound {
		return 0, 0, false
	}
	remaining := count
	if selLen > 0 {
		remaining--
	}
	if remaining == 0 || selLoc == 0 {
		if selLen == 0 {
			return 0, 0, false
		}
		return selLoc, selLen, true
	}

	var extraUnits uint
	runes := []rune(before)
	for i := len(runes) - 1; i >= 0 && remaining > 0; i-- {
		u := uint(utf16.RuneLen(runes[i]))
		if extraUnits+u > selLoc {
			extraUnits = selLoc
			remaining = 0
			break
		}
		extraUnits += u
		remaining--
	}
	if remaining > 0 && extraUnits < selLoc {
		extraUnits = min(selLoc, extraUnits+uint(remaining))
	}
	totalLen := extraUnits + selLen
	if totalLen == 0 {
		return 0, 0, false
	}
	return selLoc - extraUnits, totalLen, true
}
