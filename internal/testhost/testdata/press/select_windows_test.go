package press_test

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/ui"
)

func TestChoosingSelectOptionDoesNotPressUnderlyingButton(t *testing.T) {
	if nsgotest.Target() != "windows" {
		t.Skip("uses native Windows mouse input")
	}
	var presses atomic.Int32
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		selected := core.NewSignal(cx, 0)
		return core.View{Style: core.Style{Direction: core.Column, Padding: core.All(80)}, Children: []core.Node{
			ui.Button{Text: "Underlying", TestID: "underlying", OnPress: func() { presses.Add(1) },
				Style: core.Style{Position: core.Absolute, Left: core.Pt(80), Top: core.Pt(105), Width: core.Pt(200), Height: core.Pt(120)}},
			ui.Select[int]{TestID: "select", Value: selected.Get, OnChange: selected.Set,
				Options: []ui.Option[int]{{Value: 0, Label: "First"}, {Value: 1, Label: "Second"}, {Value: 2, Label: "Third"}}},
		}}
	}, nsgotest.Size(600, 400))
	app.Press("id:select")
	option := app.WaitFor("id:select-2", time.Second).Bounds()
	under := app.FindMounted("id:underlying").Bounds()
	point := core.Point{X: option.Size.Width / 2, Y: option.Size.Height / 2}
	x, y := option.Origin.X+point.X, option.Origin.Y+point.Y
	if x < under.Origin.X || x >= under.Origin.X+under.Size.Width || y < under.Origin.Y || y >= under.Origin.Y+under.Size.Height {
		t.Fatalf("option center (%v, %v) is outside the underlying button %v", x, y, under)
	}
	app.PressAt("id:select-2", point)
	app.Find("id:select >> text:Third")
	if got := presses.Load(); got != 0 {
		t.Fatalf("choosing the option pressed the underlying button %d times", got)
	}
	app.Press("id:underlying")
	if got := presses.Load(); got != 1 {
		t.Fatalf("a separate click pressed the underlying button %d times, want 1", got)
	}
}
