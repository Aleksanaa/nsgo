package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestIsHardwareKeyDown(t *testing.T) {
	for _, tc := range []struct {
		name           string
		key, code      string
		composing      bool
		keyboardHeight driver.Points
		want           bool
	}{
		{"physical letter", "a", "KeyA", false, 0, true},
		{"physical shortcut modifier", "Meta", "MetaLeft", false, 0, true},
		{"physical key with iPadOS shortcut bar", "k", "KeyK", false, 55, true},
		{"iOS Safari virtual keyboard omits code", "a", "", false, 0, false},
		{"Android virtual keyboard Unidentified", "Unidentified", "", false, 300, false},
		{"Android virtual keyboard Enter while open", "Enter", "Enter", false, 300, false},
		{"IME composing event", "Process", "KeyA", true, 0, false},
		{"Process key outside composition", "Process", "KeyA", false, 0, false},
		{"Unidentified key with code", "Unidentified", "KeyA", false, 0, false},
		{"empty key", "", "KeyA", false, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := isHardwareKeyDown(tc.key, tc.code, tc.composing, tc.keyboardHeight); got != tc.want {
				t.Errorf("isHardwareKeyDown(%q, %q, %v, %v) = %v, want %v",
					tc.key, tc.code, tc.composing, tc.keyboardHeight, got, tc.want)
			}
		})
	}
}

func TestWebHardwareKeyboard(t *testing.T) {
	for _, tc := range []struct {
		nav, seen, want bool
	}{
		{false, false, false},
		{true, false, true},
		{false, true, true},
		{true, true, true},
	} {
		if got := webHardwareKeyboard(tc.nav, tc.seen); got != tc.want {
			t.Errorf("webHardwareKeyboard(%v, %v) = %v, want %v", tc.nav, tc.seen, got, tc.want)
		}
	}
}
