package macos

import (
	"strings"
	"unicode"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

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
