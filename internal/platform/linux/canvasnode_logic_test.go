//go:build linux && !android

package linux

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func TestCanvasPartRoleAndEquality(t *testing.T) {
	if got := canvasPartRoleNick(driver.RoleAdjustable); got != "slider" {
		t.Fatalf("canvasPartRoleNick(RoleAdjustable) = %q, want slider", got)
	}
	if got := canvasPartRoleNick(driver.RoleNone); got != "group" {
		t.Fatalf("canvasPartRoleNick(RoleNone) = %q, want group", got)
	}
	n1 := driver.CanvasNode{ID: "vol", Role: driver.RoleAdjustable, Value: 40}
	n2 := driver.CanvasNode{ID: "cb", Role: driver.RoleCheckbox, Checked: driver.CheckedMixed}
	v := &view{parts: []canvasPart{{widget: 1, node: n1}, {widget: 2, node: n2}}}
	if !v.canvasPartsEqual([]driver.CanvasNode{n1, n2}) {
		t.Fatal("identical canvas parts should compare equal")
	}
	n1Mod := n1
	n1Mod.Value = 50
	if v.canvasPartsEqual([]driver.CanvasNode{n1Mod, n2}) {
		t.Fatal("modified canvas part should not compare equal")
	}
	if v.canvasPartsEqual([]driver.CanvasNode{n2, n1}) {
		t.Fatal("reordered canvas parts should not compare equal")
	}
}

func TestCanvasPartKeyboardAndRangeDispatch(t *testing.T) {
	var events []driver.Event
	eng := engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) {
			if ev.Kind == driver.EventAccessibilityAction {
				events = append(events, ev)
			}
		},
	})
	defer eng.Close()

	volNode := driver.CanvasNode{
		ID:    "vol",
		Role:  driver.RoleAdjustable,
		Label: "Volume",
		Min:   0, Max: 100, Value: 40, Step: 10,
	}
	feedNode := driver.CanvasNode{
		ID:      "feed",
		Role:    driver.RoleGroup,
		Label:   "Feed",
		Actions: driver.CanvasActionActivate | driver.CanvasActionScroll | driver.CanvasActionDismiss,
	}
	offNode := driver.CanvasNode{
		ID:       "off",
		Role:     driver.RoleButton,
		Label:    "Locked",
		Disabled: true,
	}

	const (
		winHandle  uintptr = 0x1000
		volWidget  uintptr = 0x2001
		feedWidget uintptr = 0x2002
		offWidget  uintptr = 0x2003
	)
	w := &window{win: winHandle, engine: eng}
	v := &view{
		id:     7,
		kind:   driver.KindCanvas,
		events: 1 << driver.EventAccessibilityAction,
		parts: []canvasPart{
			{widget: volWidget, node: volNode},
			{widget: feedWidget, node: feedNode},
			{widget: offWidget, node: offNode},
		},
	}
	setCanvasPartWidget(volWidget, partRef{w: w, v: v, node: volNode})
	setCanvasPartWidget(feedWidget, partRef{w: w, v: v, node: feedNode})
	setCanvasPartWidget(offWidget, partRef{w: w, v: v, node: offNode})
	defer func() {
		forgetCanvasPartWidget(volWidget)
		forgetCanvasPartWidget(feedWidget)
		forgetCanvasPartWidget(offWidget)
	}()

	// Stub gtkWindowGetFocus to simulate Tab / AT-SPI focus landing directly on
	// a canvas part widget without programmatic focusCanvasPart.
	var focused uintptr = volWidget
	origGetFocus := gtkWindowGetFocus
	gtkWindowGetFocus = func(top uintptr) uintptr {
		if top == winHandle {
			return focused
		}
		return 0
	}
	defer func() { gtkWindowGetFocus = origGetFocus }()

	if !w.canvasPartKey(gdkUp, 0, false) {
		t.Fatal("ArrowUp on Tab-focused slider part returned false")
	}
	if !w.canvasPartKey(gdkDown, 0, false) {
		t.Fatal("ArrowDown on Tab-focused slider part returned false")
	}
	// Ctrl modifier must not trigger canvas part actions.
	if w.canvasPartKey(gdkUp, gdkControl, false) {
		t.Fatal("Ctrl+ArrowUp unexpectedly triggered canvas part action")
	}

	// Switch GTK focus to feed part and exercise activate, scroll, dismiss.
	focused = feedWidget
	if !w.canvasPartKey(gdkReturn, 0, false) || !w.canvasPartKey(gdkPageDown, 0, false) || !w.canvasPartKey(gdkEscape, 0, false) {
		t.Fatal("feed keyboard actions returned false")
	}

	// Disabled part rejects keyboard activation.
	focused = offWidget
	if w.canvasPartKey(gdkReturn, 0, false) {
		t.Fatal("disabled part accepted Return")
	}

	// Fallback to programmatic focusedPartCanvas/focusedPartID when GTK focus is elsewhere.
	focused = 0
	w.focusedPartCanvas, w.focusedPartID = v, "vol"
	if !w.canvasPartKey(gdkRight, 0, false) {
		t.Fatal("ArrowRight on programmatically focused slider returned false")
	}

	// AT-SPI GtkAccessibleRange.set_current_value dispatches increment/decrement with Value.
	if rangeSetCurrentValueCallback(volWidget, 65) != 1 {
		t.Fatal("rangeSetCurrentValueCallback(65) returned 0")
	}
	if rangeSetCurrentValueCallback(volWidget, 20) != 1 {
		t.Fatal("rangeSetCurrentValueCallback(20) returned 0")
	}
	if rangeSetCurrentValueCallback(offWidget, 50) != 0 {
		t.Fatal("disabled part accepted rangeSetCurrentValueCallback")
	}

	eng.Close()
	want := []string{
		"vol:" + driver.ActionIncrement,
		"vol:" + driver.ActionDecrement,
		"feed:" + driver.ActionActivate,
		"feed:" + driver.ActionScroll,
		"feed:" + driver.ActionDismiss,
		"vol:" + driver.ActionIncrement,
		"vol:" + driver.ActionIncrement + ":65",
		"vol:" + driver.ActionDecrement + ":20",
	}
	var got []string
	for _, ev := range events {
		s := ev.CanvasNode + ":" + ev.Text
		if ev.HasValue {
			if ev.Value == 65 {
				s += ":65"
			} else if ev.Value == 20 {
				s += ":20"
			}
		}
		got = append(got, s)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("dispatched actions = %v, want %v", got, want)
	}
}
