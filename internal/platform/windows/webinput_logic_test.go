package windows

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestWebClickPointScaling(t *testing.T) {
	tests := []struct {
		name         string
		pt           driver.Point
		raster, zoom float64
		wantX, wantY int32
	}{
		{"identity", driver.Point{X: 12, Y: 34}, 1, 1, 12, 34},
		{"hidpi", driver.Point{X: 12.5, Y: 20}, 1.5, 1, 19, 30},
		{"zoomed", driver.Point{X: 10, Y: 15}, 2, 1.25, 25, 38},
		{"fallback_nonpositive", driver.Point{X: 7, Y: 9}, 0, -2, 7, 9},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y := webClickPoint(tc.pt, tc.raster, tc.zoom)
			if x != tc.wantX || y != tc.wantY {
				t.Fatalf("webClickPoint(%v, %v, %v) = (%d, %d), want (%d, %d)",
					tc.pt, tc.raster, tc.zoom, x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestWebKeyEventsForText(t *testing.T) {
	events := webKeyEventsForInput(driver.WebInput{Kind: driver.WebInputText, Text: "aB1!\r\n日"})
	// 6 characters: 'a', 'B', '1', '!', '\r\n' (one Enter), '日' => 12 down/up events.
	if len(events) != 12 {
		t.Fatalf("got %d events, want 12: %+v", len(events), events)
	}
	checkPair := func(i int, key, code, text, unmod string, vk, mods int) {
		t.Helper()
		down, up := events[2*i], events[2*i+1]
		if down.Type != "keyDown" || down.Key != key || down.Code != code || down.Text != text ||
			down.UnmodifiedText != unmod || down.WindowsVirtualKeyCode != vk || down.Modifiers != mods {
			t.Errorf("pair %d down = %+v, want key=%q code=%q text=%q unmod=%q vk=%d mods=%d",
				i, down, key, code, text, unmod, vk, mods)
		}
		if up.Type != "keyUp" || up.Key != key || up.Code != code || up.WindowsVirtualKeyCode != vk || up.Modifiers != mods {
			t.Errorf("pair %d up = %+v", i, up)
		}
		for _, ev := range []webCDPKeyEvent{down, up} {
			if _, err := json.Marshal(ev); err != nil {
				t.Errorf("marshal pair %d: %v", i, err)
			}
		}
	}
	checkPair(0, "a", "KeyA", "a", "a", 'A', 0)
	checkPair(1, "B", "KeyB", "B", "b", 'B', webCDPShift)
	checkPair(2, "1", "Digit1", "1", "1", '1', 0)
	checkPair(3, "!", "Digit1", "!", "1", '1', webCDPShift)
	checkPair(4, "Enter", "Enter", "\r", "\r", 0x0D, 0)
	checkPair(5, "日", "", "日", "日", 0, 0)
}

func TestWebKeyEventsForNamedKeys(t *testing.T) {
	tests := []struct {
		key      string
		wantType string
		wantKey  string
		wantCode string
		wantText string
		wantVK   int
	}{
		{"Enter", "keyDown", "Enter", "Enter", "\r", 0x0D},
		{"return", "keyDown", "Enter", "Enter", "\r", 0x0D},
		{"Tab", "rawKeyDown", "Tab", "Tab", "", 0x09},
		{"Escape", "rawKeyDown", "Escape", "Escape", "", 0x1B},
		{"Backspace", "rawKeyDown", "Backspace", "Backspace", "", 0x08},
		{"Delete", "rawKeyDown", "Delete", "Delete", "", 0x2E},
		{"Space", "keyDown", " ", "Space", " ", 0x20},
		{" ", "keyDown", " ", "Space", " ", 0x20},
		{"ArrowLeft", "rawKeyDown", "ArrowLeft", "ArrowLeft", "", 0x25},
		{"right", "rawKeyDown", "ArrowRight", "ArrowRight", "", 0x27},
		{"Home", "rawKeyDown", "Home", "Home", "", 0x24},
		{"PageDown", "rawKeyDown", "PageDown", "PageDown", "", 0x22},
		{"F1", "rawKeyDown", "F1", "F1", "", 0x70},
		{"f12", "rawKeyDown", "F12", "F12", "", 0x7B},
	}
	for _, tc := range tests {
		t.Run(tc.key, func(t *testing.T) {
			events := webKeyEventsForInput(driver.WebInput{Kind: driver.WebInputKey, Key: tc.key})
			if len(events) != 2 {
				t.Fatalf("len(events) = %d, want 2", len(events))
			}
			down, up := events[0], events[1]
			if down.Type != tc.wantType || down.Key != tc.wantKey || down.Code != tc.wantCode ||
				down.Text != tc.wantText || down.WindowsVirtualKeyCode != tc.wantVK {
				t.Fatalf("down = %+v, want type=%q key=%q code=%q text=%q vk=%d",
					down, tc.wantType, tc.wantKey, tc.wantCode, tc.wantText, tc.wantVK)
			}
			if up.Type != "keyUp" || up.Key != tc.wantKey || up.Code != tc.wantCode || up.WindowsVirtualKeyCode != tc.wantVK {
				t.Fatalf("up = %+v", up)
			}
		})
	}
	if got := webKeyEventsForInput(driver.WebInput{Kind: driver.WebInputKey, Key: "NotARealKey"}); len(got) != 0 {
		t.Fatalf("unknown key produced %+v", got)
	}
	if got := webKeyEventsForInput(driver.WebInput{Kind: driver.WebInputText, Text: ""}); len(got) != 0 {
		t.Fatalf("empty text produced %+v", got)
	}
}

func TestWebMouseEventsForInput(t *testing.T) {
	double := webMouseEventsForInput(driver.WebInput{Kind: driver.WebInputClick, Point: driver.Point{X: 3, Y: 4}, Button: driver.MouseButtonRight, Clicks: 2, Modifiers: driver.Modifiers{Alt: true, Platform: true}})
	want := []webCDPMouseEvent{
		{Type: "mousePressed", X: 3, Y: 4, Modifiers: webCDPAlt | webCDPMeta, Button: "right", Buttons: 2, ClickCount: 1},
		{Type: "mouseReleased", X: 3, Y: 4, Modifiers: webCDPAlt | webCDPMeta, Button: "right", ClickCount: 1},
		{Type: "mousePressed", X: 3, Y: 4, Modifiers: webCDPAlt | webCDPMeta, Button: "right", Buttons: 2, ClickCount: 2},
		{Type: "mouseReleased", X: 3, Y: 4, Modifiers: webCDPAlt | webCDPMeta, Button: "right", ClickCount: 2},
	}
	if len(double) != len(want) {
		t.Fatalf("double click = %+v", double)
	}
	for i := range want {
		if double[i] != want[i] {
			t.Errorf("double click event %d = %+v, want %+v", i, double[i], want[i])
		}
	}
	for _, tc := range []struct {
		in   driver.WebInput
		want webCDPMouseEvent
	}{
		{driver.WebInput{Kind: driver.WebInputMove, Point: driver.Point{X: 1, Y: 2}}, webCDPMouseEvent{Type: "mouseMoved", X: 1, Y: 2, Button: "none"}},
		{driver.WebInput{Kind: driver.WebInputMove, Button: driver.MouseButtonLeft}, webCDPMouseEvent{Type: "mouseMoved", Button: "left", Buttons: 1}},
		{driver.WebInput{Kind: driver.WebInputDown, Button: driver.MouseButtonMiddle}, webCDPMouseEvent{Type: "mousePressed", Button: "middle", Buttons: 4, ClickCount: 1}},
		{driver.WebInput{Kind: driver.WebInputUp}, webCDPMouseEvent{Type: "mouseReleased", Button: "left", ClickCount: 1}},
		{driver.WebInput{Kind: driver.WebInputWheel, Point: driver.Point{X: 5, Y: 6}, Delta: driver.Point{X: -10, Y: 120}, Modifiers: driver.Modifiers{Shift: true}}, webCDPMouseEvent{Type: "mouseWheel", X: 5, Y: 6, Modifiers: webCDPShift, DeltaX: -10, DeltaY: 120}},
	} {
		got := webMouseEventsForInput(tc.in)
		if len(got) != 1 || got[0] != tc.want {
			t.Errorf("%+v = %+v, want %+v", tc.in, got, tc.want)
		}
	}
}

func TestWebKeyEventsWithModifiers(t *testing.T) {
	events := webKeyEventsForInput(driver.WebInput{Kind: driver.WebInputKey, Key: "a", Modifiers: driver.Modifiers{Control: true}})
	if len(events) != 2 || events[0].Type != "rawKeyDown" || events[0].Text != "" || events[0].Modifiers != webCDPControl || events[0].Code != "KeyA" {
		t.Errorf("Control+a = %+v", events)
	}
	events = webKeyEventsForInput(driver.WebInput{Kind: driver.WebInputKey, Key: "a", Modifiers: driver.Modifiers{Shift: true}})
	if len(events) != 2 || events[0].Type != "keyDown" || events[0].Key != "A" || events[0].Text != "A" || events[0].Modifiers != webCDPShift {
		t.Errorf("Shift+a = %+v", events)
	}
	events = webKeyEventsForInput(driver.WebInput{Kind: driver.WebInputKey, Key: "Tab", Modifiers: driver.Modifiers{Shift: true}})
	if len(events) != 2 || events[0].Key != "Tab" || events[0].Modifiers != webCDPShift {
		t.Errorf("Shift+Tab = %+v", events)
	}
}

func TestWebNativeMouseEvents(t *testing.T) {
	up := int32(-120)
	if _, ok := webNativeMouseEvents(driver.WebInput{Kind: driver.WebInputClick, Modifiers: driver.Modifiers{Alt: true}}); ok {
		t.Error("Alt went to SendMouseInput, which cannot carry it")
	}
	for _, tc := range []struct {
		in   driver.WebInput
		want []webNativeMouse
	}{
		{driver.WebInput{Kind: driver.WebInputClick}, []webNativeMouse{{mouseMove, 0, 0}, {mouseLeftDown, 0x1, 0}, {mouseLeftUp, 0, 0}}},
		{driver.WebInput{Kind: driver.WebInputClick, Clicks: 2, Modifiers: driver.Modifiers{Shift: true}}, []webNativeMouse{{mouseMove, 0x4, 0}, {mouseLeftDown, 0x5, 0}, {mouseLeftUp, 0x4, 0}, {mouseLeftDoubleClick, 0x5, 0}, {mouseLeftUp, 0x4, 0}}},
		{driver.WebInput{Kind: driver.WebInputClick, Button: driver.MouseButtonRight, Modifiers: driver.Modifiers{Control: true}}, []webNativeMouse{{mouseMove, 0x8, 0}, {mouseRightDown, 0xa, 0}, {mouseRightUp, 0x8, 0}}},
		{driver.WebInput{Kind: driver.WebInputDown, Button: driver.MouseButtonMiddle}, []webNativeMouse{{mouseMove, 0, 0}, {mouseMiddleDown, 0x10, 0}}},
		{driver.WebInput{Kind: driver.WebInputMove, Button: driver.MouseButtonLeft}, []webNativeMouse{{mouseMove, 0x1, 0}}},
		{driver.WebInput{Kind: driver.WebInputMove}, []webNativeMouse{{mouseMove, 0, 0}}},
		{driver.WebInput{Kind: driver.WebInputUp}, []webNativeMouse{{mouseMove, 0x1, 0}, {mouseLeftUp, 0, 0}}},
		{driver.WebInput{Kind: driver.WebInputUp, Button: driver.MouseButtonRight}, []webNativeMouse{{mouseMove, 0x2, 0}, {mouseRightUp, 0, 0}}},
		{driver.WebInput{Kind: driver.WebInputWheel, Delta: driver.Point{X: 50, Y: 100}}, []webNativeMouse{{mouseMove, 0, 0}, {mouseWheel, 0, uintptr(uint32(up))}, {mouseHorizontalWheel, 0, 60}}},
	} {
		got, ok := webNativeMouseEvents(tc.in)
		if !ok || !slices.Equal(got, tc.want) {
			t.Errorf("%+v = %+v, want %+v", tc.in, got, tc.want)
		}
	}
}
