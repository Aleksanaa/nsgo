package base

import (
	"math"
	"strconv"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
)

// Rating is a score in stars from 0 to Max, with no look: the app draws
// each star in Star from how full it is. A press on a star gives its
// score, or 0 when it is the score already unless NoClear holds, and the
// pointer previews the score under it. Assistive technology reads one
// adjustable element, a Tab stop the arrow keys, Home and End adjust; a
// Readonly rating is an image named by its value text instead.
type Rating struct {
	// Ref and LabelledBy are its root view's, as a core.View's.
	Ref        *core.Ref
	LabelledBy []*core.Ref
	Hooks
	// Value makes it controlled; without it the rating keeps its own,
	// from DefaultValue.
	Value        func() float64
	DefaultValue float64
	OnChange     func(value float64)
	// Max is how many stars it has, 5 when 0.
	Max int
	// Half lets a star take half a point: the half under the pointer, and
	// the keys move by halves.
	Half bool
	// NoClear keeps a press on the score from clearing it.
	NoClear bool
	// Readonly shows the score and takes nothing.
	Readonly bool
	Disabled func() bool
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid func() bool
	// ValueText is what assistive technology reads as the value, such as
	// "3.5 of 5 stars" when nil.
	ValueText func(value float64) string
	Label     string
	LabelFunc func() string
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	// StarClass, StarStyle and StarStyleFunc style the view around each
	// star, checked while it is full and indeterminate while it is part
	// full, with data-preview while the pointer previews a score.
	StarClass     string
	StarStyle     core.Style
	StarStyleFunc func() core.Style
	// Star draws star i, from 0, by fill, how full it is from 0 to 1,
	// following the score or the preview under the pointer.
	Star func(i int, fill func() float64) core.Node
	// TestID names the rating; its stars add "-1" to "-Max".
	TestID string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// ratingPreview is the data-* state of a star while the pointer previews
// a score.
const ratingPreview = "preview"

// Render implements core.Node.
func (r Rating) Render(cx *core.Scope) core.Node {
	limit := r.Max
	if limit <= 0 {
		limit = 5
	}
	step := 1.0
	if r.Half {
		step = 0.5
	}
	own := core.NewSignal(cx, r.DefaultValue)
	held := func(v float64) float64 {
		if math.IsNaN(v) {
			return 0
		}
		return min(max(math.Round(v/step)*step, 0), float64(limit))
	}
	value := func() float64 {
		if r.Value != nil {
			return held(r.Value())
		}
		return held(own.Get())
	}
	locked := func() bool { return r.Readonly || is(r.Disabled) }
	set := func(v float64) {
		v = held(v)
		if v == core.Untracked(cx, value) || core.Untracked(cx, locked) {
			return
		}
		if r.Value == nil {
			own.Set(v)
		}
		if r.OnChange != nil {
			r.OnChange(v)
		}
	}
	by := func(d float64) func() { return func() { set(core.Untracked(cx, value) + d) } }
	hover := core.NewSignal(cx, 0.0)
	shown := func() float64 {
		if h := hover.Get(); h > 0 && !locked() {
			return h
		}
		return value()
	}
	text := func() string {
		v := value()
		if r.ValueText != nil {
			return r.ValueText(v)
		}
		return locales.For(cx).RatingValue(strconv.FormatFloat(v, 'f', -1, 64), limit)
	}
	env := cx.Env()
	stars := make([]core.Node, 0, limit+1)
	for i := range limit {
		fill := func() float64 { return min(max(shown()-float64(i), 0), 1) }
		var width core.Points
		// at is the score of a point in the star: its near half gives a
		// half point with Half, as the layout's direction reads it.
		at := func(p core.Point) float64 {
			if !r.Half || width <= 0 {
				return float64(i + 1)
			}
			near := p.X < width/2
			if core.Untracked(cx, env.RTL) {
				near = !near
			}
			if near {
				return float64(i) + 0.5
			}
			return float64(i + 1)
		}
		var mark []core.Node
		if r.Star != nil {
			mark = []core.Node{r.Star(i, fill)}
		}
		v := core.View{Class: r.StarClass, Style: r.StarStyle, StyleFunc: r.StarStyleFunc, Children: mark,
			OnLayout: func(b core.Bounds) { width = b.Size.Width },
			PartStates: func() core.PartStates {
				f := fill()
				s := core.PartStates{Checked: f >= 1, Indeterminate: f > 0 && f < 1, Disabled: is(r.Disabled)}
				if hover.Get() > 0 && !locked() {
					s.Data = []string{ratingPreview}
				}
				return s
			}}
		if r.TestID != "" {
			v.TestID = r.TestID + "-" + strconv.Itoa(i+1)
		}
		if r.Readonly {
			v.AccessibilityElementsHidden = func() bool { return true }
		} else {
			v.NoFocus = true
			v.OnPress = func(e core.PressEvent) {
				score := at(e.Position)
				if core.Untracked(cx, value) == score && !r.NoClear {
					score = 0
				}
				set(score)
			}
			v.OnMouseMove = func(e core.MouseEvent) { hover.Set(at(e.Position)) }
			v.OnMouseLeave = func(core.MouseEvent) { hover.Set(0) }
		}
		stars = append(stars, v)
	}
	view := core.View{Ref: r.Ref, LabelledBy: r.LabelledBy, Class: r.Class, Style: core.Style{Direction: core.Row}.Merge(r.Style), StyleFunc: r.StyleFunc,
		TestID: r.TestID, OnLayout: r.OnLayout, Tooltip: r.Tooltip, Disabled: r.Disabled, Invalid: r.Invalid, Accessible: true}
	if r.Readonly {
		// An image whose name is its score, as a picture of stars reads.
		view.Role, view.LabelFunc = core.RoleImage, text
		view.Children = stars
		return r.apply(r.Ref, view)
	}
	focused := core.NewSignal(cx, false)
	keys := bindWhile(focused.Get, core.KeyNotEditing, true,
		controlKey{"right", true, by(step)}, controlKey{"left", true, by(-step)},
		controlKey{"up", true, by(step)}, controlKey{"down", true, by(-step)},
		controlKey{"home", false, func() { set(0) }}, controlKey{"end", false, func() { set(float64(limit)) }})
	view.Role, view.Label, view.LabelFunc = core.RoleAdjustable, r.Label, r.LabelFunc
	view.AccessibilityValue = func() core.AccessibilityValue {
		return core.AccessibilityValue{Min: 0, Max: float32(limit), Now: float32(value()), Text: text()}
	}
	view.AccessibilityActions = []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}}
	view.OnAccessibilityAction = func(name string) {
		switch name {
		case core.ActionIncrement:
			by(step)()
		case core.ActionDecrement:
			by(-step)()
		}
	}
	// A press makes it a Tab stop; the stars take the pointer's.
	view.OnPress = func(core.PressEvent) {}
	view.OnFocus = func() { focused.Set(true) }
	view.OnBlur = func() { focused.Set(false) }
	view.Children = append(stars, keys)
	return r.apply(r.Ref, view)
}
