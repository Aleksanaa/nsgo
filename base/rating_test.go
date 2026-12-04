package base_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

var ratingDesktop = nsgotest.Environment(core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop})

// rating is a Rating of 20-point stars that records each star's fill.
func rating(r base.Rating, fills *[5]func() float64) base.Rating {
	r.TestID, r.Label = "rating", "Rating"
	// A full star is 22 points wide and a part full one 21, by their states.
	r.StarStyle = core.Style{Width: core.Pt(20), Height: core.Pt(20), Checked: &core.Style{Width: core.Pt(22)}, Indeterminate: &core.Style{Width: core.Pt(21)}}
	r.Star = func(i int, fill func() float64) core.Node {
		if fills != nil {
			fills[i] = fill
		}
		return nil
	}
	return r
}

// TestRatingHalfStars gives the half of a star under the pointer, reads
// each star's fill, and clears with a press on the score.
func TestRatingHalfStars(t *testing.T) {
	var fills [5]func() float64
	var value *core.Signal[float64]
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		value = core.NewSignal(cx, 0.0)
		return rating(base.Rating{Half: true, Value: value.Get, OnChange: value.Set}, &fills)
	}, ratingDesktop)
	app.PressAt("id:rating-3", core.Point{X: 5, Y: 10})
	if value.Get() != 2.5 {
		t.Fatalf("a press on the third star's near half gave %v, want 2.5", value.Get())
	}
	if f := [5]float64{fills[0](), fills[1](), fills[2](), fills[3](), fills[4]()}; f != [5]float64{1, 1, 0.5, 0, 0} {
		t.Fatalf("fills = %v, want two full stars and a half", f)
	}
	if w := [2]core.Points{app.Find("id:rating-2").Frame.Size.Width, app.Find("id:rating-3").Frame.Size.Width}; w != [2]core.Points{22, 21} {
		t.Errorf("the full and the half star are %v wide, want their checked and indeterminate styles", w)
	}
	app.PressAt("id:rating-3", core.Point{X: 5, Y: 10})
	if value.Get() != 0 {
		t.Fatalf("a press on the score left %v, want it cleared", value.Get())
	}
	if v := app.Find("label:Rating").Props; v.Role != core.RoleAdjustable || v.Value.Text != "0 of 5 stars" {
		t.Fatalf("role %v, value %+v; want an adjustable rating read as its stars", v.Role, v.Value)
	}
	app.Focus("label:Rating")
	app.Key("right")
	app.Key("right")
	app.Key("right")
	if value.Get() != 1.5 {
		t.Fatalf("Right three times gave %v, want 1.5 by halves", value.Get())
	}
}

// TestRatingPreview previews the score under the pointer until it leaves.
func TestRatingPreview(t *testing.T) {
	var fills [5]func() float64
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return rating(base.Rating{DefaultValue: 1}, &fills)
	}, ratingDesktop)
	app.HoverAt("id:rating-4", core.Point{X: 15, Y: 10})
	if fills[3]() != 1 || fills[4]() != 0 {
		t.Fatalf("hovering the fourth star fills %v and %v, want it full and the fifth empty", fills[3](), fills[4]())
	}
	if v := app.Find("label:Rating").Props.Value; v.Now != 1 {
		t.Fatalf("a preview changed the value to %v", v.Now)
	}
	app.HoverOut()
	if fills[1]() != 0 || fills[0]() != 1 {
		t.Fatalf("the preview stayed after the pointer left: %v, %v", fills[0](), fills[1]())
	}
}

// TestRatingNoClear keeps the score on a press on it.
func TestRatingNoClear(t *testing.T) {
	var changes []float64
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return rating(base.Rating{DefaultValue: 3, NoClear: true, OnChange: func(v float64) { changes = append(changes, v) }}, nil)
	})
	app.Press("id:rating-3")
	app.Press("id:rating-4")
	if len(changes) != 1 || changes[0] != 4 {
		t.Fatalf("changes = %v, want only 4", changes)
	}
}

// TestRatingReadonly reads as an image named by its value text, and takes
// no press.
func TestRatingReadonly(t *testing.T) {
	changed := false
	app := nsgotest.Start(t, func(*core.Scope) core.Node {
		return rating(base.Rating{Readonly: true, Half: true, Value: func() float64 { return 3.5 }, OnChange: func(float64) { changed = true }}, nil)
	})
	v := app.Find("id:rating").Props
	if v.Role != core.RoleImage || v.Label != "3.5 of 5 stars" {
		t.Fatalf("role %v, label %q; want an image named by its score", v.Role, v.Label)
	}
	app.Report(nsgotest.Event{Kind: nsgotest.EventPress, ID: app.Find("id:rating-1").ID})
	if changed {
		t.Fatal("a read-only rating took a press")
	}
}
