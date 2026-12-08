package driver

import "testing"

// Every position's platform codes name it again, so a test host that presses a key by its position reports the position it pressed.
func TestKeyPositionCodesRoundTrips(t *testing.T) {
	for _, p := range keyPositions {
		pos, ok := KeyPositionCodes(p.name)
		if !ok {
			t.Fatalf("KeyPositionCodes(%q) found nothing", p.name)
		}
		if got := USBKeyCode(pos.USB); got != p.name {
			t.Errorf("%s: USB usage %#x names %q", p.name, pos.USB, got)
		}
		if pos.XKB != 0 {
			if got := XKBKeyCode(pos.XKB); got != p.name {
				t.Errorf("%s: XKB code %#x names %q", p.name, pos.XKB, got)
			}
		}
		if pos.Windows != 0 {
			if got := WinKeyCode(pos.Windows); got != p.name {
				t.Errorf("%s: scan code %#x names %q", p.name, pos.Windows, got)
			}
		}
		if pos.Mac != 0xffff {
			if got := AppKitKeyCode(pos.Mac); got != p.name {
				t.Errorf("%s: AppKit key code %#x names %q", p.name, pos.Mac, got)
			}
		}
	}
	if _, ok := KeyPositionCodes("KeyQwerty"); ok {
		t.Error("KeyPositionCodes found an unknown code")
	}
}

func TestDOMKeyName(t *testing.T) {
	for _, c := range []struct {
		key, code string
		want      string
		eventName string
		modifier  bool
	}{
		{"w", "KeyW", "w", "w", false},
		{"W", "KeyW", "w", "w", false},
		{"z", "KeyW", "z", "z", false},
		{"∑", "KeyW", "w", "w", false},
		{"ц", "KeyW", "w", "w", false},
		{"1", "Digit1", "1", "1", false},
		{"!", "Digit1", "1", "1", false},
		{" ", "Space", "space", "space", false},
		{"Enter", "Enter", "enter", "enter", false},
		{"Escape", "Escape", "escape", "escape", false},
		{"Tab", "Tab", "tab", "tab", false},
		{"Backspace", "Backspace", "backspace", "backspace", false},
		{"Delete", "Delete", "delete", "delete", false},
		{"ArrowUp", "ArrowUp", "up", "up", false},
		{"ArrowDown", "ArrowDown", "down", "down", false},
		{"ArrowLeft", "ArrowLeft", "left", "left", false},
		{"ArrowRight", "ArrowRight", "right", "right", false},
		{"Home", "Home", "home", "home", false},
		{"End", "End", "end", "end", false},
		{"PageUp", "PageUp", "pageup", "pageup", false},
		{"PageDown", "PageDown", "pagedown", "pagedown", false},
		{"F1", "F1", "f1", "f1", false},
		{"F24", "F24", "f24", "f24", false},
		{"+", "Equal", "+", "+", false},
		{"Shift", "ShiftLeft", "", "shift", true},
		{"Control", "ControlLeft", "", "ctrl", true},
		{"Alt", "AltLeft", "", "alt", true},
		{"Meta", "MetaLeft", "", "meta", true},
		{"OS", "MetaLeft", "", "meta", true},
		{"CapsLock", "CapsLock", "", "", false},
		{"Dead", "Quote", "", "", false},
		{"Unidentified", "Unidentified", "", "", false},
		{"", "KeyA", "a", "a", false},
		{"", "Space", "space", "space", false},
		{"", "ArrowLeft", "left", "left", false},
		{"", "ShiftRight", "", "shift", true},
	} {
		if got := DOMKeyName(c.key, c.code); got != c.want {
			t.Errorf("DOMKeyName(%q, %q) = %q, want %q", c.key, c.code, got, c.want)
		}
		gotName, gotMod := DOMKeyEventName(c.key, c.code)
		if gotName != c.eventName || gotMod != c.modifier {
			t.Errorf("DOMKeyEventName(%q, %q) = (%q, %v), want (%q, %v)", c.key, c.code, gotName, gotMod, c.eventName, c.modifier)
		}
	}
}
