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
