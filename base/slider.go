package base

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// SliderValue is a slider's values, a thumb each, in order: one value,
// two for a range, or more.
type SliderValue []float64

// held is v as a slider shows it: each value in r, in order, and one at
// min when v has none.
func (v SliderValue) held(r numberRange) SliderValue {
	if len(v) == 0 {
		return SliderValue{r.min}
	}
	out := make(SliderValue, len(v))
	for i, x := range v {
		out[i] = r.clamp(x)
	}
	slices.Sort(out)
	return out
}

// bounds are where thumb i may go: gap or more from the thumbs beside it,
// in r. A thumb the app put nearer than gap may stay where it is.
func (v SliderValue) bounds(i int, r numberRange, gap float64) (lo, hi float64) {
	lo, hi = r.min, r.max
	if i > 0 {
		lo = max(v[i-1]+gap, lo)
	}
	if i < len(v)-1 {
		hi = min(v[i+1]-gap, hi)
	}
	return min(lo, v[i]), max(hi, v[i])
}

// with is v with thumb i at x, held between the thumbs beside it.
func (v SliderValue) with(i int, x float64, r numberRange, gap float64) SliderValue {
	lo, hi := v.bounds(i, r, gap)
	out := slices.Clone(v)
	out[i] = min(max(x, lo), hi)
	return out
}

// SliderScale is how values spread along a slider's track.
type SliderScale uint8

const (
	// SliderLinear spreads them evenly.
	SliderLinear SliderScale = iota
	// SliderLogarithmic spreads them by orders of magnitude, for a volume,
	// a frequency, a zoom. It needs Min above 0, else it is linear.
	SliderLogarithmic
)

// Slider picks a value, or several, along a track, a thumb each: two pick
// a range. It owns the presses and drags, WAI-ARIA's slider keys on each
// thumb, the step and the scale, and each thumb's role, label and value for
// assistive technology, and has no look. Its parts are a track, the
// indicator inside it whose length the values map onto, the range and the
// thumbs on it, then its children. Each part takes a ref and hooks, a
// thumb its own in Thumbs; NoTrack and NoRange leave those parts out.
type Slider struct {
	// ViewRef is its root view's, as a core.View's Ref; each thumb's, which
	// assistive technology hears, is in Thumbs.
	ViewRef *core.Ref
	Hooks
	// Invalid is core.View.Invalid, for accessibility and aria-invalid styles.
	Invalid func() bool
	// Value makes it controlled, its thumbs following it even during a
	// drag; without it the slider keeps its own, from DefaultValue. Either
	// shows one thumb at min when empty.
	Value        func() SliderValue
	DefaultValue SliderValue
	// Min, Max and Step follow the bounds and step as they change, defaulting to 0, 100 and 1. A step of 0 takes any value.
	Min, Max func() float64
	Step     func() float64
	// LargeStep is how far Page Up, Page Down and Shift with an arrow move
	// a thumb; when nil or not above 0, a tenth of the range on its scale,
	// by at least a step.
	LargeStep func() float64
	// MinStepsBetweenThumbs is how many steps apart its thumbs stay.
	MinStepsBetweenThumbs int
	Scale                 func() SliderScale
	// Axis is the direction of the track, min at the start, or at the
	// bottom of a vertical one; Inverted puts min at the other end, the
	// end of a horizontal track or the top of a vertical one, and the
	// arrow keys along the track follow. Both are read as it is made.
	Axis     Axis
	Inverted bool
	Disabled func() bool
	// LabelledBy applies to every thumb, as a core.View's.
	LabelledBy []*core.Ref
	// Label is what assistive technology says for a thumb without a label
	// of its own in Thumbs.
	Label     string
	LabelFunc func() string
	// Thumbs are each thumb's ref, hooks, label and test ID, in order.
	Thumbs []SliderThumb
	// OnChange receives the value asked for, as many times as it changes
	// during a drag; OnChangeEnd the value it ended at, once.
	OnChange       func(value SliderValue)
	OnChangeEnd    func(value SliderValue)
	Class          string
	Style          core.Style
	StyleFunc      func() core.Style
	TrackClass     string
	TrackStyle     core.Style
	TrackRef       *core.Ref
	TrackHooks     Hooks
	NoTrack        bool
	IndicatorClass string
	IndicatorStyle core.Style
	IndicatorRef   *core.Ref
	IndicatorHooks Hooks
	RangeClass     string
	RangeStyle     core.Style
	RangeRef       *core.Ref
	RangeHooks     Hooks
	NoRange        bool
	ThumbClass     string
	ThumbStyle     core.Style
	// IndicatorStyleFunc, RangeStyleFunc and ThumbStyleFunc are the parts'
	// styles following what they read.
	IndicatorStyleFunc func() core.Style
	RangeStyleFunc     func() core.Style
	ThumbStyleFunc     func() core.Style
	// ValueText is what assistive technology reads as a value, the number
	// by its step's decimals when nil.
	ValueText func(value float64) string
	// Marks show on the indicator, under the range and the thumbs: a
	// stepped slider's ticks, placed by the app in percents of its length.
	Marks    []core.Node
	Children []core.Node
	TestID   string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// SliderThumb is what an app gives one of a Slider's thumbs.
type SliderThumb struct {
	// Ref is the thumb's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Label is what assistive technology says for it, the Slider's when
	// empty.
	Label     string
	LabelFunc func() string
	TestID    string
}

// sliderDrag is a pointer's drag, from the grant to the release.
type sliderDrag struct {
	thumb int
	// from is where it started along the indicator, in points from the
	// min end.
	from float64
	// at is the value the thumb started at, and last the value last asked
	// for.
	at    float64
	last  SliderValue
	moved bool
	// first and end are the thumbs at the pressed value, one of which the
	// drag takes by its direction when they are several.
	first, end int
}

// sliderCtl is what the slider's parts and listeners share.
type sliderCtl struct {
	s        Slider
	cx       *core.Scope
	own      *core.Signal[SliderValue]
	dragging *core.Signal[bool]
	// backward holds when max lies toward the indicator's top or left.
	backward func() bool
	rail     core.Bounds
	drag     *sliderDrag
}

func (c *sliderCtl) rng() numberRange {
	lo, hi, step := 0.0, 100.0, 1.0
	if c.s.Min != nil {
		lo = c.s.Min()
	}
	if c.s.Max != nil {
		hi = c.s.Max()
	}
	if c.s.Step != nil {
		step = c.s.Step()
	}
	scale := linearScale
	if c.s.Scale != nil && c.s.Scale() == SliderLogarithmic {
		scale = logScale
	}
	return newNumberRange(lo, hi, step, scale)
}

// gap is how far apart the thumbs stay.
func (c *sliderCtl) gap(r numberRange) float64 {
	return float64(max(c.s.MinStepsBetweenThumbs, 0)) * r.step
}

// shown is the value shown: the app's, else its own.
func (c *sliderCtl) shown() SliderValue {
	v := c.own.Get()
	if c.s.Value != nil {
		v = c.s.Value()
	}
	return v.held(c.rng())
}

func (c *sliderCtl) current() SliderValue { return core.Untracked(c.cx, c.shown) }

// fraction is where thumb i sits along the indicator, 0 when it has gone.
func (c *sliderCtl) fraction(i int) float64 {
	v := c.shown()
	if i >= len(v) {
		return 0
	}
	return c.rng().fraction(v[i])
}

func (c *sliderCtl) request(v SliderValue) {
	if c.s.Value == nil {
		c.own.Set(v)
	}
	if c.s.OnChange != nil {
		c.s.OnChange(v)
	}
}

func (c *sliderCtl) end(v SliderValue) {
	if c.s.OnChangeEnd != nil {
		c.s.OnChangeEnd(v)
	}
}

// nudge moves a thumb from a key or a screen reader: a whole change.
func (c *sliderCtl) nudge(i int, move func(numberRange, float64) float64) {
	if core.Untracked(c.cx, func() bool { return is(c.s.Disabled) }) {
		return
	}
	r := core.Untracked(c.cx, c.rng)
	now := c.current()
	if i >= len(now) {
		return
	}
	if next := now.with(i, move(r, now[i]), r, c.gap(r)); !slices.Equal(next, now) {
		c.request(next)
		c.end(next)
	}
}

// large is v moved by the large step toward direction.
func (c *sliderCtl) large(r numberRange, v, direction float64) float64 {
	by := 0.0
	if c.s.LargeStep != nil {
		by = core.Untracked(c.cx, c.s.LargeStep)
	}
	if !(by > 0) || !isFinite(by) {
		return r.page(v, direction)
	}
	from := r.clamp(v)
	if next := r.snap(from + direction*by); next != r.snap(from) {
		return next
	}
	return r.stepBy(from, direction)
}

func (c *sliderCtl) length() float64 {
	if c.s.Axis == Vertical {
		return float64(c.rail.Size.Height)
	}
	return float64(c.rail.Size.Width)
}

// along is points from the indicator's min end of p, a point in the
// view that took the press: the track, or the indicator without one.
func (c *sliderCtl) along(p core.Point) float64 {
	origin := c.rail.Origin
	if c.s.NoTrack {
		origin = core.Point{}
	}
	vertical, back := c.s.Axis == Vertical, core.Untracked(c.cx, c.backward)
	switch {
	case vertical && back:
		return float64(origin.Y + c.rail.Size.Height - p.Y)
	case vertical:
		return float64(p.Y - origin.Y)
	case back:
		return float64(origin.X + c.rail.Size.Width - p.X)
	}
	return float64(p.X - origin.X)
}

// offset is how far a drag went toward max.
func (c *sliderCtl) offset(e core.ResponderEvent) float64 {
	d := e.Gesture.Delta.X
	if c.s.Axis == Vertical {
		d = e.Gesture.Delta.Y
	}
	if core.Untracked(c.cx, c.backward) {
		return -float64(d)
	}
	return float64(d)
}

// ties are the thumbs at thumb i's value: first to end, inclusive.
func ties(v SliderValue, i int) (first, end int) {
	first, end = i, i
	for first > 0 && v[first-1] == v[i] {
		first--
	}
	for end < len(v)-1 && v[end+1] == v[i] {
		end++
	}
	return first, end
}

// pressTrack has the nearest thumb jump to the value under the pointer,
// and a drag go on from there: of thumbs at one value, the first when the
// pointer is below it, else the last.
func (c *sliderCtl) pressTrack(e core.ResponderEvent) {
	now, r := c.current(), core.Untracked(c.cx, c.rng)
	at, length := c.along(e.Position), c.length()
	nearest, best := 0, -1.0
	for i, x := range now {
		if d := abs(r.fraction(x)*length - at); best < 0 || d < best {
			nearest, best = i, d
		}
	}
	first, end := ties(now, nearest)
	thumb := end
	if at < r.fraction(now[nearest])*length {
		thumb = first
	}
	c.drag = &sliderDrag{thumb: thumb, from: at, at: now[thumb], last: now, first: thumb, end: thumb}
	c.dragging.Set(true)
	c.dragTo(0)
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// pressThumb starts a drag that moves a thumb by the pointer's offset, so
// it does not jump under it.
func (c *sliderCtl) pressThumb(i int) {
	now := c.current()
	if i >= len(now) {
		return
	}
	first, end := ties(now, i)
	from := core.Untracked(c.cx, c.rng).fraction(now[i]) * c.length()
	c.drag = &sliderDrag{thumb: i, from: from, at: now[i], last: now, first: first, end: end}
	c.dragging.Set(true)
}

// dragTo moves the drag offset points toward max since it started, from
// the value shown, so it follows what the app makes of each change.
func (c *sliderCtl) dragTo(offset float64) {
	d := c.drag
	if d == nil || c.length() <= 0 {
		return
	}
	r := core.Untracked(c.cx, c.rng)
	v := r.snap(r.valueAt((d.from + offset) / c.length()))
	// Pressed on thumbs at one value: the one that can go the pointer's
	// way, which the drag then keeps.
	if d.first != d.end && v != d.at {
		d.thumb = d.end
		if v < d.at {
			d.thumb = d.first
		}
		d.first, d.end = d.thumb, d.thumb
	}
	d.moved = true
	now := c.current()
	if d.thumb >= len(now) {
		return
	}
	next := now.with(d.thumb, v, r, c.gap(r))
	if !slices.Equal(next, now) && !slices.Equal(next, d.last) {
		d.last = next
		c.request(next)
	}
}

// release ends the drag with the value last asked for.
func (c *sliderCtl) release(core.ResponderEvent) {
	d := c.drag
	c.drag = nil
	if d != nil && d.moved {
		c.end(d.last)
	}
	c.dragging.Set(false)
}

// responder is the drags of a part.
func (c *sliderCtl) responder(grant func(core.ResponderEvent)) *core.Responder {
	return &core.Responder{Keep: true, Claims: []core.TouchClaim{{Ask: func(core.ResponderEvent) bool {
		return !core.Untracked(c.cx, func() bool { return is(c.s.Disabled) })
	}}}, OnGrant: grant, OnMove: func(e core.ResponderEvent) { c.dragTo(c.offset(e)) },
		OnRelease: c.release, OnTerminate: c.release}
}

// a11yValue is what assistive technology gets of thumb i: its value
// between what it can take.
func (c *sliderCtl) a11yValue(i int) core.AccessibilityValue {
	r, v := c.rng(), c.shown()
	if i >= len(v) {
		return core.AccessibilityValue{Min: float32(r.min), Max: float32(r.max), Now: float32(r.min)}
	}
	lo, hi := v.bounds(i, r, c.gap(r))
	text := r.format(v[i])
	if c.s.ValueText != nil {
		text = c.s.ValueText(v[i])
	}
	return core.AccessibilityValue{Min: float32(lo), Max: float32(hi), Now: float32(v[i]), Text: text}
}

// thumb is thumb i, centered on its value on the indicator.
func (c *sliderCtl) thumb(i int, focused *core.Signal[int]) core.Node {
	s := c.s
	var own SliderThumb
	if i < len(s.Thumbs) {
		own = s.Thumbs[i]
	}
	label, labelFunc := s.Label, s.LabelFunc
	switch {
	case own.LabelFunc != nil:
		label, labelFunc = "", func() string {
			if name := own.LabelFunc(); name != "" {
				return name
			}
			if s.LabelFunc != nil {
				return s.LabelFunc()
			}
			return s.Label
		}
	case own.Label != "":
		label, labelFunc = own.Label, nil
	}
	base := core.Style{Position: core.Absolute, Transform: core.Transform{TranslateXPercent: -50, TranslateYPercent: -50}}
	if s.Axis == Horizontal {
		base.Top = core.Pct(50)
	} else {
		base.Left = core.Pct(50)
	}
	env := c.cx.Env()
	var said *core.AccessibilityValue
	var saidRange numberRange
	step := func(by float64) {
		c.nudge(i, func(r numberRange, v float64) float64 { return r.stepBy(v, by) })
	}
	return own.apply(own.Ref, core.View{Class: s.ThumbClass, Style: base.Merge(s.ThumbStyle), Disabled: s.Disabled, Invalid: s.Invalid, Role: core.RoleAdjustable, Label: label, LabelFunc: labelFunc, LabelledBy: s.LabelledBy, TestID: own.TestID, Accessible: true,
		StyleFunc: func() core.Style {
			var look core.Style
			if s.ThumbStyleFunc != nil {
				look = s.ThumbStyleFunc()
			}
			f := float32(c.fraction(i))
			if c.backward() {
				f = 1 - f
			}
			if s.Axis == Vertical {
				look.Top = core.Pct(f * 100)
			} else {
				look.Left = core.Pct(f * 100)
			}
			return look
		},
		// While a drag runs and no screen reader does, the value waits for the drag's end unless the slider's own range has changed; the other thumbs take their bounds from the one that moves, so they wait too.
		AccessibilityValue: func() core.AccessibilityValue {
			r := c.rng()
			v := c.a11yValue(i)
			if c.dragging.Get() && !env.ScreenReader() && said != nil && r.min == saidRange.min && r.max == saidRange.max {
				return *said
			}
			said, saidRange = &v, r
			return v
		},
		AccessibilityActions: []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}},
		OnAccessibilityAction: func(name string) {
			switch name {
			case core.ActionIncrement:
				step(1)
			case core.ActionDecrement:
				step(-1)
			}
		},
		// A press makes it a Tab stop; the drag is the responder's.
		OnPress: func(core.PressEvent) {},
		OnFocus: func() { focused.Set(i + 1) },
		OnBlur: func() {
			if focused.GetUntracked() == i+1 {
				focused.Set(0)
			}
		},
		Responder: c.responder(func(core.ResponderEvent) { c.pressThumb(i) })})
}

// Render implements core.Node.
func (s Slider) Render(cx *core.Scope) core.Node {
	env := cx.Env()
	c := &sliderCtl{s: s, cx: cx, own: core.NewSignalFunc(cx, s.DefaultValue, slices.Equal[SliderValue]), dragging: core.NewSignal(cx, false),
		backward: func() bool {
			if s.Axis == Vertical {
				return !s.Inverted
			}
			return env.RTL() != s.Inverted
		}}
	focused := core.NewSignal(cx, 0)
	nudge := func(move func(numberRange, float64) float64) func() {
		return func() {
			if f := focused.GetUntracked(); f != 0 {
				c.nudge(f-1, move)
			}
		}
	}
	by := func(steps float64) func() {
		return nudge(func(r numberRange, v float64) float64 { return r.stepBy(v, steps) })
	}
	page := func(d float64) func() {
		return nudge(func(r numberRange, v float64) float64 { return c.large(r, v, d) })
	}
	// An inverted track's arrows along it trade places, so each moves the
	// thumb its way.
	right, up := 1.0, 1.0
	if s.Inverted && s.Axis == Vertical {
		up = -1
	} else if s.Inverted {
		right = -1
	}
	keys := bindWhile(func() bool { return focused.Get() != 0 }, core.KeyNotEditing, s.Axis == Horizontal,
		controlKey{"right", true, by(right)}, controlKey{"up", true, by(up)}, controlKey{"left", true, by(-right)}, controlKey{"down", true, by(-up)},
		controlKey{"shift+right", true, page(right)}, controlKey{"shift+up", true, page(up)},
		controlKey{"shift+left", true, page(-right)}, controlKey{"shift+down", true, page(-up)},
		controlKey{"pageup", true, page(1)}, controlKey{"pagedown", true, page(-1)},
		controlKey{"home", false, nudge(func(r numberRange, _ float64) float64 { return r.min })},
		controlKey{"end", false, nudge(func(r numberRange, _ float64) float64 { return r.max })})
	part := func() core.PartStates { return core.PartStates{Disabled: is(s.Disabled), Invalid: is(s.Invalid)} }
	rangeBase := core.Style{Position: core.Absolute}
	if s.Axis == Horizontal {
		rangeBase.Top, rangeBase.Bottom = core.Pt(0), core.Pt(0)
	} else {
		rangeBase.Left, rangeBase.Right = core.Pt(0), core.Pt(0)
	}
	// The range runs from min to a lone thumb, else from the first thumb
	// to the last.
	rangeView := optionalPart(s.NoRange, s.RangeHooks, s.RangeRef, core.View{Class: s.RangeClass, Style: rangeBase.Merge(s.RangeStyle), PointerEvents: core.PointerEventsNone, PartStates: part,
		StyleFunc: func() core.Style {
			var look core.Style
			if s.RangeStyleFunc != nil {
				look = s.RangeStyleFunc()
			}
			v, r := c.shown(), c.rng()
			start := float32(0)
			if len(v) > 1 {
				start = float32(r.fraction(v[0]))
			}
			end := float32(r.fraction(v[len(v)-1]))
			// near is the edge toward the track's origin, far the other.
			near, far := core.Pct(start*100), core.Pct((1-end)*100)
			if c.backward() {
				near, far = far, near
			}
			if s.Axis == Vertical {
				look.Top, look.Bottom = near, far
			} else {
				look.Left, look.Right = near, far
			}
			return look
		}})
	thumbs := core.Each(func() []int {
		n := len(c.shown())
		indices := make([]int, n)
		for i := range indices {
			indices[i] = i
		}
		return indices
	}, func(i int) int { return i }, func(_ *core.Scope, item func() int, _ func() int) core.Node {
		return c.thumb(core.Untracked(cx, item), focused)
	})
	parts := slices.Concat(s.Marks, rangeView, []core.Node{thumbs})
	indicator := core.View{Class: s.IndicatorClass, Style: s.IndicatorStyle, StyleFunc: s.IndicatorStyleFunc, PointerEvents: core.PointerEventsBoxNone, PartStates: part,
		OnLayout: func(b core.Bounds) { c.rail = b },
		Children: parts}
	var track core.Node
	if s.NoTrack {
		// The indicator takes the presses itself.
		indicator.PointerEvents, indicator.NoFocus, indicator.Responder = core.PointerEventsAuto, true, c.responder(c.pressTrack)
		track = s.IndicatorHooks.apply(s.IndicatorRef, indicator)
	} else {
		indicator = s.IndicatorHooks.apply(s.IndicatorRef, indicator)
		track = s.TrackHooks.apply(s.TrackRef, core.View{Class: s.TrackClass, Style: core.Style{Group: "slider-track"}.Merge(s.TrackStyle), PartStates: part, NoFocus: true,
			Responder: c.responder(c.pressTrack), Children: []core.Node{indicator}})
	}
	return s.apply(s.ViewRef, core.View{Class: s.Class, Style: s.Style, StyleFunc: s.StyleFunc, Disabled: s.Disabled, Invalid: s.Invalid, TestID: s.TestID, OnLayout: s.OnLayout, Tooltip: s.Tooltip,
		Children: append([]core.Node{track, keys}, s.Children...)})
}
