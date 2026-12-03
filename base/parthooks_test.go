package base_test

import (
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// partHooks is what a library gives a part: a class that follows its
// state, a state of its own and a ref.
func partHooks(ref *core.Ref) (*core.Ref, base.Hooks) {
	return ref, base.Hooks{
		ClassFunc:  func() string { return "data-part:opacity-50" },
		PartStates: func() core.PartStates { return core.PartStates{Data: []string{"part"}} },
	}
}

// TestPartsTakeHooksAndRefs gives each part of Checkbox, Switch and Slider
// a ref and hooks, which reach its view with the part's own states.
func TestPartsTakeHooksAndRefs(t *testing.T) {
	var refs [7]core.Ref
	var checked *core.Signal[bool]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		checked = core.NewSignal(cx, true)
		box, boxHooks := partHooks(&refs[0])
		track, trackHooks := partHooks(&refs[1])
		knob, knobHooks := partHooks(&refs[2])
		rail, railHooks := partHooks(&refs[3])
		bar, barHooks := partHooks(&refs[4])
		fill, fillHooks := partHooks(&refs[5])
		thumb, thumbHooks := partHooks(&refs[6])
		size := core.Style{Width: core.Pt(10), Height: core.Pt(10), Checked: &core.Style{Width: core.Pt(12)}}
		return core.View{Style: core.Style{Width: core.Pt(200)}, Children: []core.Node{
			base.Checkbox{TestID: "check", Checked: checked.Get, IndicatorRef: box, IndicatorHooks: boxHooks, IndicatorStyle: size},
			base.Switch{TestID: "switch", Checked: checked.Get, TrackRef: track, TrackHooks: trackHooks, TrackStyle: size,
				ThumbRef: knob, ThumbHooks: knobHooks, ThumbStyle: core.Style{Width: core.Pt(4), Height: core.Pt(4)}},
			base.Slider{TestID: "slider", Style: core.Style{Height: core.Pt(20)},
				TrackRef: rail, TrackHooks: railHooks, TrackStyle: core.Style{Height: core.Pt(20)},
				IndicatorRef: bar, IndicatorHooks: barHooks, IndicatorStyle: core.Style{Height: core.Pct(100)},
				RangeRef: fill, RangeHooks: fillHooks,
				ThumbStyle: core.Style{Width: core.Pt(10), Height: core.Pt(10)},
				Thumbs:     []base.SliderThumb{{Ref: thumb, Hooks: thumbHooks, TestID: "thumb"}}},
		}}
	})
	for i := range refs {
		if _, ok := refs[i].Bounds(); !ok {
			t.Errorf("part %d's ref is on no mounted view", i)
		}
	}
	if w := app.Find("id:check").Children[0].Frame.Size.Width; w != 12 {
		t.Errorf("the indicator is %v wide, want its Checked style beside the hooks' state", w)
	}
	for _, sel := range []string{"id:thumb"} {
		if o := app.Find(sel).Style.Opacity; o != 0.5 {
			t.Errorf("%s's opacity is %v, want the hooks' class in their state", sel, o)
		}
	}
	for _, v := range []*nsgotest.View{app.Find("id:check").Children[0], app.Find("id:switch").Children[0], app.Find("id:switch").Children[0].Children[0],
		app.Find("id:slider").Children[0], app.Find("id:slider").Children[0].Children[0]} {
		if v.Style.Opacity != 0.5 {
			t.Errorf("a part's opacity is %v, want the hooks' class in their state", v.Style.Opacity)
		}
	}
}

// TestPartsCanBeLeftOut leaves out the parts an app draws itself.
func TestPartsCanBeLeftOut(t *testing.T) {
	var value float64
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		label := core.Text{Content: "Label", TestID: "label"}
		return core.View{Style: core.Style{Width: core.Pt(200)}, Children: []core.Node{
			base.Checkbox{TestID: "check", NoIndicator: true, Indicator: core.View{TestID: "mark"}, Children: []core.Node{label}},
			base.Switch{TestID: "switch", NoThumb: true, TrackStyle: core.Style{Width: core.Pt(20), Height: core.Pt(10)}},
			base.Switch{TestID: "bare", NoTrack: true, Style: core.Style{Height: core.Pt(10)}},
			base.Slider{TestID: "slider", NoTrack: true, NoRange: true, Style: core.Style{Height: core.Pt(20)},
				IndicatorStyle: core.Style{Height: core.Pt(20)}, ThumbStyle: core.Style{Width: core.Pt(10), Height: core.Pt(10)},
				OnChange: func(v base.SliderValue) { value = v[0] }, Thumbs: []base.SliderThumb{{TestID: "thumb"}}},
		}}
	})
	if app.Exists("id:mark") || app.Find("id:check").Children[0].ID != app.Find("id:label").ID {
		t.Error("NoIndicator kept the indicator or its mark")
	}
	if n := len(app.Find("id:switch").Children[0].Children); n != 0 {
		t.Errorf("NoThumb left %d views in the track", n)
	}
	if n := len(app.Find("id:bare").Children); n != 0 {
		t.Errorf("NoTrack left %d views in the switch", n)
	}
	indicator := app.Find("id:slider").Children[0]
	if n := len(indicator.Children); n != 1 || indicator.Children[0].ID != app.Find("id:thumb").ID {
		t.Fatalf("NoTrack and NoRange left the indicator %d children, want the thumb alone", n)
	}
	// Without a track, the indicator takes the presses.
	app.Touch("view:"+strconv.Itoa(int(indicator.ID)), core.Point{X: 150, Y: 10}).Lift()
	if value != 75 {
		t.Fatalf("a press at three quarters of the indicator gave %v, want 75", value)
	}
}

// TestSwitchChangeEventKeepsThePress reports the press beside the value
// it asks for, in place of OnChange.
func TestSwitchChangeEventKeepsThePress(t *testing.T) {
	var got []core.PressEvent
	var values []bool
	legacy := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return base.Switch{TestID: "switch", Checked: on.Get, Style: core.Style{Width: core.Pt(40), Height: core.Pt(20)},
			OnChange: func(bool) { legacy++ },
			OnChangeEvent: func(next bool, e core.PressEvent) {
				values, got = append(values, next), append(got, e)
				on.Set(next)
			}}
	}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop}))
	mods := core.Modifiers{Shift: true}
	app.PressWith("id:switch", mods)
	app.Focus("id:switch")
	app.Key("space")
	if len(got) != 2 || !values[0] || values[1] || got[0].Modifiers != mods || got[0].Keyboard || !got[1].Keyboard {
		t.Fatalf("values %v, presses %+v; want on with Shift by the pointer, then off by a key", values, got)
	}
	if legacy != 0 {
		t.Fatalf("OnChange ran beside OnChangeEvent %d times", legacy)
	}
}
