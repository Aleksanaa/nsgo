package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var sliderDesktop = nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop})

// slider is a 200-point Slider whose thumb is "thumb".
func slider(s base.Slider) base.Slider {
	s.TestID, s.ThumbTestID, s.Label = "slider", "thumb", "Volume"
	s.Style = core.Style{Width: core.Pt(200), Height: core.Pt(20)}
	s.TrackStyle = core.Style{Height: core.Pt(20)}
	s.IndicatorStyle = core.Style{Height: core.Pct(100)}
	s.ThumbStyle = core.Style{Width: core.Pt(10), Height: core.Pt(10)}
	return s
}

// TestSliderPageKeys moves a thumb by a tenth of the range with the Page
// keys and Shift with an arrow, along the layout's direction.
func TestSliderPageKeys(t *testing.T) {
	for _, c := range []struct {
		name string
		rtl  bool
		keys []string
		want float64
	}{
		{"page up", false, []string{"pageup"}, 60},
		{"page down", false, []string{"pagedown"}, 40},
		{"shift right", false, []string{"shift+right"}, 60},
		{"shift down", false, []string{"shift+down"}, 40},
		{"shift right to left", true, []string{"shift+right"}, 40},
		{"right", false, []string{"right"}, 51},
	} {
		t.Run(c.name, func(t *testing.T) {
			var value float64
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return slider(base.Slider{DefaultValue: base.SingleValue(50), OnChange: func(v base.SliderValue) { value = v.End }})
			}, nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, RTL: c.rtl}))
			app.Focus("id:thumb")
			for _, k := range c.keys {
				app.Key(k)
			}
			if value != c.want {
				t.Fatalf("%v gave %v, want %v", c.keys, value, c.want)
			}
		})
	}
}

// TestSliderDragFollowsTheValue shows the app's value during a drag, so
// a value it holds back or rewrites shows at once.
func TestSliderDragFollowsTheValue(t *testing.T) {
	var value *core.Signal[base.SliderValue]
	var asked, ended base.SliderValue
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, base.SingleValue(20))
		return slider(base.Slider{Value: value.Get, OnChangeEnd: func(v base.SliderValue) { ended = v },
			OnChange: func(v base.SliderValue) {
				asked = v
				// The app holds the value at 40.
				value.Set(base.SingleValue(min(v.End, 40)))
			}})
	}, sliderDesktop)
	// The thumb's left edge is its value's place, which its transform
	// centers it on.
	center := func() core.Points { return app.Find("id:thumb").Frame.Origin.X }
	finger := app.Touch("id:thumb", core.Point{X: 5, Y: 5})
	finger.Move(core.Point{X: 25, Y: 5})
	if asked.End != 30 || center() != 60 {
		t.Fatalf("asked %v, thumb at %v; want 30 at 60", asked, center())
	}
	finger.Move(core.Point{X: 125, Y: 5})
	if asked.End != 80 || center() != 80 {
		t.Fatalf("asked %v, thumb at %v; want 80 asked and the thumb at the app's 40", asked, center())
	}
	app.Post(func() { value.Set(base.SingleValue(10)) })
	app.Settle()
	if center() != 20 {
		t.Fatalf("the thumb is at %v mid drag, want the app's new 10 at 20", center())
	}
	finger.Lift()
	if ended != base.SingleValue(80) {
		t.Fatalf("the drag ended at %v, want the value last asked for", ended)
	}
}
