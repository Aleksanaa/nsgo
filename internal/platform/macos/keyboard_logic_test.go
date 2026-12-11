package macos

import "testing"

func TestBuildMacKeyboardKeyEvent(t *testing.T) {
	ev := buildMacKeyboardKeyEvent(0, "a", "A", 1<<17, false, false)
	if ev.Key != "a" || ev.Text != "A" || !ev.Modifiers.Shift || ev.Release {
		t.Fatalf("letter event = %+v", ev)
	}

	enter := buildMacKeyboardKeyEvent(36, "\r", "\r", 0, false, false)
	if enter.Key != "enter" || enter.Text != "" {
		t.Fatalf("enter event = %+v", enter)
	}

	// AppKit private-use arrow characters must not leak into Text.
	arrow := buildMacKeyboardKeyEvent(125, "\uF701", "\uF701", 0, true, false)
	if arrow.Key != "down" || arrow.Text != "" || !arrow.Repeat {
		t.Fatalf("arrow event = %+v", arrow)
	}

	rel := buildMacKeyboardKeyEvent(0, "a", "a", 0, false, true)
	if !rel.Release || rel.Text != "" {
		t.Fatalf("release event = %+v", rel)
	}
}

func TestAppKitScreenCoordRoundTrip(t *testing.T) {
	primaryH := 900.0
	b := appKitToTopLeft(120, 680, 2, 20, primaryH)
	if b.Origin.X != 120 || b.Origin.Y != 200 || b.Size.Width != 2 || b.Size.Height != 20 {
		t.Fatalf("appKitToTopLeft = %+v", b)
	}
	x, y, w, h := topLeftToAppKit(b, primaryH)
	if x != 120 || y != 680 || w != 2 || h != 20 {
		t.Fatalf("topLeftToAppKit = (%v,%v,%v,%v)", x, y, w, h)
	}
}

func TestMacDeleteBackwardWindow(t *testing.T) {
	cases := []struct {
		name      string
		selLoc    uint
		selLen    uint
		count     int
		wantStart uint
		wantLen   uint
		wantOK    bool
	}{
		{"count zero", 5, 0, 0, 0, 0, false},
		{"nsNotFound", macNSNotFound, 0, 1, 0, 0, false},
		{"caret at start", 0, 0, 1, 0, 0, false},
		{"selection only needs no query", 5, 4, 1, 0, 0, false},
		{"selection at start count 2 needs no query", 0, 5, 2, 0, 0, false},
		{"selection plus one char", 10, 5, 2, 7, 3, true},
		{"small doc clamps to zero", 3, 0, 1, 0, 3, true},
		{"window with spare unit for surrogate boundary", 10, 0, 2, 5, 5, true},
		{"large count clamps without overflow", 10, 0, 1 << 30, 0, 10, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			start, length, ok := macDeleteBackwardWindow(tc.selLoc, tc.selLen, tc.count)
			if start != tc.wantStart || length != tc.wantLen || ok != tc.wantOK {
				t.Fatalf("macDeleteBackwardWindow(%d, %d, %d) = (%d, %d, %v), want (%d, %d, %v)",
					tc.selLoc, tc.selLen, tc.count, start, length, ok, tc.wantStart, tc.wantLen, tc.wantOK)
			}
		})
	}
}

func TestMacDeleteBackwardRange(t *testing.T) {
	cases := []struct {
		name    string
		selLoc  uint
		selLen  uint
		count   int
		before  string
		wantLoc uint
		wantLen uint
		wantOK  bool
	}{
		{"emoji delete 1 removes whole surrogate pair", 3, 0, 1, "a😀", 1, 2, true},
		{"emoji delete 2 removes emoji and bmp", 3, 0, 2, "a😀", 0, 3, true},
		{"emoji delete past start clamps", 3, 0, 5, "a😀", 0, 3, true},
		{"selection at start delete 1", 0, 5, 1, "", 0, 5, true},
		{"selection at start delete 2", 0, 5, 2, "", 0, 5, true},
		{"selection after emoji delete 1 keeps emoji", 3, 5, 1, "a😀", 3, 5, true},
		{"selection after emoji delete 2 deletes selection and emoji", 3, 5, 2, "a😀", 1, 7, true},
		{"selection after emoji delete 3 deletes all", 3, 5, 3, "a😀", 0, 8, true},
		{"selection after ascii delete 1", 2, 5, 1, "xy", 2, 5, true},
		{"selection after ascii delete 2", 2, 5, 2, "xy", 1, 6, true},
		{"count zero noop", 3, 0, 0, "abc", 0, 0, false},
		{"count negative noop", 3, 2, -1, "abc", 0, 0, false},
		{"caret at zero empty selection noop", 0, 0, 1, "", 0, 0, false},
		{"nsNotFound noop", macNSNotFound, 0, 1, "abc", 0, 0, false},
		{"bmp and astral mixed delete 1", 7, 0, 1, "你好😀a🎉", 5, 2, true},
		{"bmp and astral mixed delete 2", 7, 0, 2, "你好😀a🎉", 4, 3, true},
		{"bmp and astral mixed delete 3", 7, 0, 3, "你好😀a🎉", 2, 5, true},
		{"bmp and astral mixed delete 4", 7, 0, 4, "你好😀a🎉", 1, 6, true},
		{"bmp and astral mixed delete 5", 7, 0, 5, "你好😀a🎉", 0, 7, true},
		{"windowed suffix after emoji", 10, 0, 1, "a😀", 8, 2, true},
		{"fallback when surrounding text unavailable", 5, 0, 2, "", 3, 2, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			loc, length, ok := macDeleteBackwardRange(tc.selLoc, tc.selLen, tc.count, tc.before)
			if loc != tc.wantLoc || length != tc.wantLen || ok != tc.wantOK {
				t.Fatalf("macDeleteBackwardRange(%d, %d, %d, %q) = (%d, %d, %v), want (%d, %d, %v)",
					tc.selLoc, tc.selLen, tc.count, tc.before, loc, length, ok, tc.wantLoc, tc.wantLen, tc.wantOK)
			}
		})
	}
}
