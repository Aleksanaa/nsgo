package base_test

import (
	"slices"
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var sliderDesktop = nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop})

// slider is a 200-point Slider whose thumbs are named by thumbs.
func slider(s base.Slider, thumbs ...string) base.Slider {
	s.TestID = "slider"
	s.Style = core.Style{Width: core.Pt(200), Height: core.Pt(20)}
	s.TrackStyle = core.Style{Height: core.Pt(20)}
	s.IndicatorStyle = core.Style{Height: core.Pct(100)}
	s.ThumbStyle = core.Style{Width: core.Pt(10), Height: core.Pt(10)}
	for _, id := range thumbs {
		s.Thumbs = append(s.Thumbs, base.SliderThumb{TestID: id, Label: id})
	}
	return s
}

// track is the selector of a Slider's track.
func track(app *nsgotest.App) string {
	return "view:" + strconv.Itoa(int(app.Find("id:slider").Children[0].ID))
}

// TestSliderThumbs has a thumb per value, as many as the app gives, which
// keep the minimum distance between them.
func TestSliderThumbs(t *testing.T) {
	var value *core.Signal[base.SliderValue]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		value = core.NewSignalFunc(cx, base.SliderValue{10, 50, 90}, slices.Equal[base.SliderValue])
		return slider(base.Slider{Value: value.Get, OnChange: value.Set, MinStepsBetweenThumbs: 5}, "a", "b", "c")
	})
	if n := len(app.Query("role:adjustable")); n != 3 {
		t.Fatalf("%d thumbs, want 3", n)
	}
	if v := app.Find("id:b").Props.Value; v.Min != 15 || v.Max != 85 || v.Now != 50 {
		t.Fatalf("the middle thumb reads %+v, want 50 between 15 and 85", v)
	}
	for range 50 {
		app.AccessibilityAction("id:b", core.ActionIncrement)
	}
	if got := value.Get(); !slices.Equal(got, base.SliderValue{10, 85, 90}) {
		t.Fatalf("value = %v, want the middle thumb 5 steps short of the last", got)
	}
	// A press goes to the nearest thumb.
	app.Touch(track(app), core.Point{X: 60, Y: 10}).Lift()
	if got := value.Get(); !slices.Equal(got, base.SliderValue{30, 85, 90}) {
		t.Fatalf("a press at 30 gave %v, want the first thumb there", got)
	}
	// The app adds a thumb, which shows in place.
	b := app.Find("id:b").ID
	app.Post(func() { value.Set(base.SliderValue{30, 85, 90, 20}) })
	app.Settle()
	if n := len(app.Query("role:adjustable")); n != 4 || app.Find("id:b").ID != b {
		t.Fatalf("%d thumbs after one more value, or the others remade; want 4 in place", n)
	}
	if v := app.Find("id:b").Props.Value; v.Now != 30 {
		t.Fatalf("the second thumb reads %v, want the values in order", v.Now)
	}
}

// TestSliderThumbsAtOneValue lets a drag from thumbs at one value take
// the one that can go its way.
func TestSliderThumbsAtOneValue(t *testing.T) {
	for _, c := range []struct {
		name string
		to   core.Point
		want base.SliderValue
	}{{"up", core.Point{X: 20}, base.SliderValue{50, 60}}, {"down", core.Point{X: -20}, base.SliderValue{40, 50}}} {
		t.Run(c.name, func(t *testing.T) {
			var value base.SliderValue
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return slider(base.Slider{DefaultValue: base.SliderValue{50, 50}, OnChange: func(v base.SliderValue) { value = v }}, "a", "b")
			})
			app.Drag("id:b", c.to)
			if !slices.Equal(value, c.want) {
				t.Fatalf("value = %v, want %v", value, c.want)
			}
		})
	}
}

// TestSliderLargeStep moves a thumb by LargeStep with the Page keys and
// Shift with an arrow, a tenth of the range without one.
func TestSliderLargeStep(t *testing.T) {
	for _, c := range []struct {
		name  string
		large func() float64
		rtl   bool
		keys  []string
		want  float64
	}{
		{"page up", func() float64 { return 20 }, false, []string{"pageup"}, 70},
		{"page down", func() float64 { return 20 }, false, []string{"pagedown"}, 30},
		{"shift right", func() float64 { return 20 }, false, []string{"shift+right"}, 70},
		{"shift down", func() float64 { return 20 }, false, []string{"shift+down"}, 30},
		{"shift right to left", func() float64 { return 20 }, true, []string{"shift+right"}, 30},
		{"default", nil, false, []string{"pageup", "shift+up"}, 70},
		{"right", func() float64 { return 20 }, false, []string{"right"}, 51},
	} {
		t.Run(c.name, func(t *testing.T) {
			var value float64
			app := nsgotest.Start(t, func(*core.Scope) core.Node {
				return slider(base.Slider{DefaultValue: base.SliderValue{50}, LargeStep: c.large, OnChange: func(v base.SliderValue) { value = v[0] }}, "thumb")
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
		value = core.NewSignalFunc(cx, base.SliderValue{20}, slices.Equal[base.SliderValue])
		return slider(base.Slider{Value: value.Get, OnChangeEnd: func(v base.SliderValue) { ended = v },
			OnChange: func(v base.SliderValue) {
				asked = v
				// The app holds the value at 40.
				value.Set(base.SliderValue{min(v[0], 40)})
			}}, "thumb")
	}, sliderDesktop)
	// The thumb's left edge is its value's place, which its transform
	// centers it on.
	center := func() core.Points { return app.Find("id:thumb").Frame.Origin.X }
	finger := app.Touch("id:thumb", core.Point{X: 5, Y: 5})
	finger.Move(core.Point{X: 25, Y: 5})
	if asked[0] != 30 || center() != 60 {
		t.Fatalf("asked %v, thumb at %v; want 30 at 60", asked, center())
	}
	finger.Move(core.Point{X: 125, Y: 5})
	if asked[0] != 80 || center() != 80 {
		t.Fatalf("asked %v, thumb at %v; want 80 asked and the thumb at the app's 40", asked, center())
	}
	app.Post(func() { value.Set(base.SliderValue{10}) })
	app.Settle()
	if center() != 20 {
		t.Fatalf("the thumb is at %v mid drag, want the app's new 10 at 20", center())
	}
	finger.Lift()
	if !slices.Equal(ended, base.SliderValue{80}) {
		t.Fatalf("the drag ended at %v, want the value last asked for", ended)
	}
}
