// Package sheet is the sheet base's dialogs, menus and docks come up as:
// a panel from an edge of the window over a fading backdrop.
package sheet

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// How long a sheet takes to come in and to go, as NSH's.
const (
	sheetIn  = 280 * time.Millisecond
	sheetOut = 200 * time.Millisecond
)

// A bottom sheet that follows downward drags closes on a release past
// this share of its height or this speed in points a second.
const (
	swipeShare    = 0.3
	swipeVelocity = 800
)

// Motion moves a panel in from an edge over a fading backdrop and
// back out, as NSH's SheetMotion: the platform runs both on animated
// values, and the parts stay in the tree until the motion out is over.
type Motion struct {
	cx *core.Scope
	// shown: the parts are in the tree, while open and while they go.
	shown *core.Signal[bool]
	// settled: it came in and has not started to go.
	settled *core.Signal[bool]
	// closing: it goes, and leaves the tree once its motion is over.
	closing *core.Signal[bool]
	// fade is the backdrop's opacity and how far in the panel is; dragX
	// and dragY how far a finger pulled the panel, in points.
	fade, dragX, dragY *core.AnimatedValue
	awayX, awayY       *core.AnimatedValue
	// toward is how far the finger pulled the panel toward its edge,
	// never away from it.
	toward core.AnimatedNode
	// x and y are the panel's translation.
	x, y core.AnimatedNode
	away [2]float64
	side core.Placement
	// edge is the window's edge the panel is on: side, Left and Right
	// swapped where the layout runs right to left.
	edge core.Placement
	// size is the panel's, once laid out.
	size core.Size
	// entering: shown, waiting for the panel's size to come in from.
	entering bool
	// previewing: shown by a drag in from the edge while closed.
	previewing bool
	// generation tells a motion's end from an older one's.
	generation int
}

// NewMotion returns a motion following open, its panel on side.
func NewMotion(cx *core.Scope, open func() bool, side core.Placement) *Motion {
	m := &Motion{cx: cx, side: side, edge: side,
		shown: core.NewSignal(cx, false), settled: core.NewSignal(cx, false), closing: core.NewSignal(cx, false),
		fade: core.NewAnimatedValue(cx, 0), dragX: core.NewAnimatedValue(cx, 0), dragY: core.NewAnimatedValue(cx, 0),
		awayX: core.NewAnimatedValue(cx, 0), awayY: core.NewAnimatedValue(cx, 0)}
	if core.Untracked(cx, cx.Env().RTL) {
		switch side {
		case core.PlaceLeft:
			m.edge = core.PlaceRight
		case core.PlaceRight:
			m.edge = core.PlaceLeft
		}
	}
	remaining := core.Interpolate(m.fade, core.Interpolation{Input: []float64{0, 1}, Output: []float64{1, 0}})
	// The finger pulls the panel toward its edge, never away: by how far
	// (toward) and by where that moves it (pulled).
	var drag *core.AnimatedValue
	var toward, pulled core.Interpolation
	switch m.edge {
	case core.PlaceTop, core.PlaceLeft:
		toward = core.Interpolation{Input: []float64{-1, 0}, Output: []float64{1, 0}, ExtrapolateLeft: core.ExtrapolateExtend}
		pulled = core.Interpolation{Input: []float64{-1, 0}, Output: []float64{-1, 0}, ExtrapolateLeft: core.ExtrapolateExtend}
	default:
		toward = core.Interpolation{Input: []float64{0, 1}, Output: []float64{0, 1}, ExtrapolateRight: core.ExtrapolateExtend}
		pulled = toward
	}
	drag = m.dragY
	if m.horizontal() {
		drag = m.dragX
	}
	m.toward = core.Interpolate(drag, toward)
	m.x = core.Mul(m.awayX, remaining)
	m.y = core.Mul(m.awayY, remaining)
	if m.horizontal() {
		m.x = core.Add(m.x, core.Interpolate(drag, pulled))
	} else {
		m.y = core.Add(m.y, core.Interpolate(drag, pulled))
	}
	cx.Effect(func() {
		o := open()
		cx.Untrack(func() { m.follow(o) })
	})
	return m
}

// horizontal reports whether the panel is on the window's left or right.
func (m *Motion) horizontal() bool { return m.edge == core.PlaceLeft || m.edge == core.PlaceRight }

// extent is how far the panel reaches in from its edge, once laid out.
func (m *Motion) extent() float64 {
	if m.horizontal() {
		return float64(m.size.Width)
	}
	return float64(m.size.Height)
}

// pull is how far translation d moves the panel toward its edge, less
// when it moves it away.
func (m *Motion) pull(d core.Point) float64 {
	switch m.edge {
	case core.PlaceTop:
		return float64(-d.Y)
	case core.PlaceLeft:
		return float64(-d.X)
	case core.PlaceRight:
		return float64(d.X)
	}
	return float64(d.Y)
}

// Shown reports, tracked, whether the sheet is in the tree.
func (m *Motion) Shown() bool { return m.shown.Get() }

// Settled reports, tracked, whether it came in and has not started to go.
func (m *Motion) Settled() bool { return m.settled.Get() }

// Closing reports, tracked, whether it is on its way out.
func (m *Motion) Closing() bool { return m.closing.Get() }

// There reports, tracked, whether the sheet is there for its lifecycle:
// from when it came in until it is gone.
func (m *Motion) There() bool {
	return m.settled.Get() || m.shown.Get() && m.closing.Get()
}

func (m *Motion) reduced() bool { return core.Untracked(m.cx, m.cx.Env().ReduceMotion) }

func (m *Motion) follow(open bool) {
	if open {
		if m.previewing {
			// A drag from the edge opened it: in from where it is.
			m.previewing = false
			m.comeIn()
			return
		}
		if m.closing.GetUntracked() {
			// Opened again on its way out: back in from where it is.
			m.closing.Set(false)
			m.comeIn()
			return
		}
		if m.shown.GetUntracked() {
			return
		}
		m.fade.Set(0)
		m.dragX.Set(0)
		m.dragY.Set(0)
		m.shown.Set(true)
		// Out of sight until the panel is laid out: as far as the window.
		m.setAway(core.Untracked(m.cx, m.cx.Env().Window))
		m.entering = true
		return
	}
	if !m.shown.GetUntracked() || m.closing.GetUntracked() {
		return
	}
	m.goAway()
}

// goAway moves the panel out and the backdrop to clear, the parts leaving
// the tree once there.
func (m *Motion) goAway() {
	m.previewing = false
	gen := m.next()
	m.entering = false
	m.settled.Set(false)
	if m.reduced() {
		m.shown.Set(false)
		return
	}
	m.closing.Set(true)
	out := core.TimingConfig{Duration: sheetOut, Easing: core.BezierEasing(core.EaseIn)}
	gone := func() {
		if m.generation == gen && m.closing.GetUntracked() {
			m.closing.Set(false)
			m.shown.Set(false)
		}
	}
	// Gone when the platform reports the motion's end, or after its time
	// on one that reports none.
	m.cx.StartAnimation(core.Parallel(core.Timing(m.dragX, 0, out), core.Timing(m.dragY, 0, out), core.Timing(m.fade, 0, out)),
		func(bool) { gone() })
	m.cx.AfterFunc(sheetOut, gone)
}

// laidOut gives the panel's size, which it comes in from.
func (m *Motion) laidOut(size core.Size) {
	m.size = size
	m.setAway(size)
	if m.entering {
		m.entering = false
		m.comeIn()
	}
}

// comeIn moves the panel from where it is to its place and the backdrop
// to opaque; it is settled once there.
func (m *Motion) comeIn() {
	gen := m.next()
	if m.reduced() {
		m.dragX.Set(0)
		m.dragY.Set(0)
		m.fade.Set(1)
		m.settled.Set(true)
		return
	}
	in := core.TimingConfig{Duration: sheetIn, Easing: core.BezierEasing(core.EaseOut)}
	there := func() {
		if m.generation == gen && !m.closing.GetUntracked() && m.shown.GetUntracked() {
			m.settled.Set(true)
		}
	}
	m.cx.StartAnimation(core.Parallel(core.Timing(m.dragX, 0, in), core.Timing(m.dragY, 0, in), core.Timing(m.fade, 1, in)),
		func(bool) { there() })
	m.cx.AfterFunc(sheetIn, there)
}

// preview shows the closed panel distance points in from its edge, as a
// drag from the edge pulls it, and reports how far in it is, 0 to 1.
func (m *Motion) preview(distance float64) float64 {
	if !m.shown.GetUntracked() {
		m.next()
		m.previewing = true
		m.dragX.Set(0)
		m.dragY.Set(0)
		m.shown.Set(true)
		// Out of sight until the panel is laid out: as far as the window.
		m.setAway(core.Untracked(m.cx, m.cx.Env().Window))
	}
	if !m.previewing {
		return 1
	}
	extent := m.extent()
	if extent <= 0 {
		extent = math.Abs(m.away[0]) + math.Abs(m.away[1])
	}
	progress := 0.0
	if extent > 0 {
		progress = max(min(distance/extent, 1), 0)
	}
	m.fade.Set(progress)
	return progress
}

// Previewing reports whether a drag from the edge shows the closed panel.
func (m *Motion) Previewing() bool { return m.previewing }

func (m *Motion) next() int {
	m.generation++
	return m.generation
}

// setAway sets the translation that puts a panel of size out of sight
// past its side; Left and Right swap where the layout runs right to left.
func (m *Motion) setAway(size core.Size) {
	var x, y float64
	w, h := float64(size.Width), float64(size.Height)
	rtl := core.Untracked(m.cx, m.cx.Env().RTL)
	switch m.side {
	case core.PlaceTop:
		y = -h
	case core.PlaceLeft:
		x = -w
	case core.PlaceRight:
		x = w
	default:
		y = h
	}
	if rtl {
		x = -x
	}
	if x != m.away[0] {
		m.awayX.Set(x)
	}
	if y != m.away[1] {
		m.awayY.Set(y)
	}
	m.away = [2]float64{x, y}
}

// panelPlace is where a panel on side sits in its layer.
func panelPlace(side core.Placement) core.Style {
	zero := core.Pt(0)
	switch side {
	case core.PlaceTop:
		return core.Style{Position: core.Absolute, Left: zero, Right: zero, Top: zero}
	case core.PlaceLeft:
		return core.Style{Position: core.Absolute, Top: zero, Bottom: zero, Left: zero}
	case core.PlaceRight:
		return core.Style{Position: core.Absolute, Top: zero, Bottom: zero, Right: zero}
	}
	return core.Style{Position: core.Absolute, Left: zero, Right: zero, Bottom: zero}
}

// Layer is what a sheet shows while its motion is shown: a backdrop
// over the whole root view whose presses backdropPress hears, fading
// with the motion, and the panel on side.
type Layer struct {
	Motion        *Motion
	Side          core.Placement
	Backdrop      parts.Part
	BackdropPress func()
	Panel         parts.Part
	Starting      parts.Part
	Ending        parts.Part
	// Swipe lets a finger drag the panel toward its edge, and Swiped
	// hears a release that asks it to close.
	Swipe  bool
	Swiped func()
	// Progress, when set, hears how far in the panel is, 0 to 1, as a
	// finger drags it and as the drag ends.
	Progress func(float64)
	// EdgeSwipe, when above 0, is how far in from the window's edge a drag
	// pulls the closed panel in while Open is false; EdgeOpen hears a
	// release past half its size or fast enough, which asks it to open.
	EdgeSwipe core.Points
	Open      func() bool
	EdgeOpen  func()
	Cancel    func()
	// Confirm, when set, is what Return does while the sheet is shown.
	Confirm                      func()
	Role                         core.Role
	Label                        string
	LabelFunc                    func() string
	AccessibilityDescription     string
	AccessibilityDescriptionFunc func() string
	TestID                       string
	Content                      []core.Node
	// Layer styles the overlay holding the backdrop and the panel.
	Layer parts.Part
	// Decorate, when set, gives the panel's view what its component adds.
	Decorate func(core.View) core.View
	// Modal, when set, shows the backdrop only while it holds.
	Modal func() bool
}

// Node is the layer.
func (l Layer) Node() core.Node {
	m := l.Motion
	layer := core.Show{When: m.shown.Get, Then: func(cx *core.Scope) core.Node {
		if l.Confirm != nil {
			cx.OnKey("enter", l.Confirm)
		}
		// The backdrop fades with the panel and with a drag away.
		extent := core.NewAnimatedValue(cx, 1)
		opacity := core.Interpolate(core.Sub(m.fade, core.Div(m.toward, extent)),
			core.Interpolation{Input: []float64{0, 1}, Output: []float64{0, 1}})
		backdrop := core.View{Class: l.Backdrop.Class,
			Style:     parts.Fill.Merge(l.Backdrop.Style).Merge(core.Style{Animated: &core.AnimatedStyle{Opacity: opacity}}),
			StyleFunc: l.Backdrop.Fn, NoFocus: true,
			OnPress: func(core.PressEvent) { l.BackdropPress() }}
		if modal := l.Modal; modal != nil {
			own := backdrop.StyleFunc
			backdrop.StyleFunc = func() core.Style {
				var s core.Style
				if own != nil {
					s = own()
				}
				if !modal() {
					s.Display = core.DisplayNone
				}
				return s
			}
		}
		// The panel takes Starting until its motion in settles and Ending once it closes, reading them as the motion goes, as the Show's content is built once.
		panelFn := func() core.Style {
			var s core.Style
			if l.Panel.Fn != nil {
				s = l.Panel.Fn()
			}
			for _, p := range []struct {
				on   bool
				part parts.Part
			}{{!m.settled.Get(), l.Starting}, {m.closing.Get(), l.Ending}} {
				if p.on {
					s = s.Merge(p.part.Style)
					if p.part.Fn != nil {
						s = s.Merge(p.part.Fn())
					}
				}
			}
			return s
		}
		var panelClassFn func() string
		if l.Starting.Class != "" || l.Ending.Class != "" {
			panelClassFn = func() string {
				var c string
				if !m.settled.Get() {
					c = parts.JoinClasses(c, l.Starting.Class)
				}
				if m.closing.Get() {
					c = parts.JoinClasses(c, l.Ending.Class)
				}
				return c
			}
		}
		panel := core.View{
			Class: l.Panel.Class, ClassFunc: panelClassFn,
			Style: panelPlace(l.Side).Merge(l.Panel.Style).Merge(core.Style{Animated: &core.AnimatedStyle{
				TranslateX: m.x, TranslateY: m.y}}),
			StyleFunc: panelFn, Role: l.Role, Label: l.Label, LabelFunc: l.LabelFunc, AccessibilityDescription: l.AccessibilityDescription,
			AccessibilityDescriptionFunc: l.AccessibilityDescriptionFunc, TestID: l.TestID, Children: l.Content,
			// Its blank space takes presses, which would reach the backdrop.
			OnPress: func(core.PressEvent) {}, NoFocus: true,
			OnLayout: func(b core.Bounds) {
				m.laidOut(b.Size)
				extent.Set(max(m.extent(), 1))
			},
		}
		if l.Swipe {
			panel.PanValues = core.AnimatedXY{Y: m.dragY}
			panel.PanActivation = core.PanActivation{ActiveOffsetY: 8, FailOffsetX: 12}
			// On iOS a scroll view inside at its top hands the drag on.
			panel.PanScrollHandoff = true
			if m.horizontal() {
				panel.PanValues = core.AnimatedXY{X: m.dragX}
				panel.PanActivation = core.PanActivation{ActiveOffsetX: 8, FailOffsetY: 12}
				panel.PanScrollHandoff = false
			}
			var start core.Point
			panel.OnPan = func(e core.PanEvent) {
				size := max(m.extent(), 1)
				switch e.Phase {
				case core.GestureBegan:
					start = e.Values
					fallthrough
				case core.GestureChanged:
					if l.Progress != nil {
						at := core.Point{X: start.X + e.Translation.X, Y: start.Y + e.Translation.Y}
						l.Progress(1 - max(min(m.pull(at)/size, 1), 0))
					}
					return
				}
				distance := max(m.pull(e.Values), 0)
				swiped := e.Phase == core.GestureEnded && distance > 0 &&
					(distance >= swipeShare*size || m.pull(e.Velocity) >= swipeVelocity)
				if swiped {
					l.Swiped()
				}
				// Still open, as a controlled sheet may stay: it comes back.
				if !m.closing.GetUntracked() {
					m.comeIn()
				}
				if l.Progress != nil {
					// Once the motion took the answer.
					m.cx.Post(func() {
						progress := 1.0
						if m.closing.GetUntracked() || !m.shown.GetUntracked() {
							progress = 0
						}
						l.Progress(progress)
					})
				}
			}
		}
		if l.Decorate != nil {
			panel = l.Decorate(panel)
		}
		return core.Overlay{Class: l.Layer.Class, Style: parts.Cover.Merge(l.Layer.Style), StyleFunc: l.Layer.Fn,
			PointerEvents: core.PointerEventsBoxNone, OnCancel: l.Cancel, Children: []core.Node{backdrop, panel}}
	}}
	if l.EdgeSwipe <= 0 || l.Open == nil {
		return layer
	}
	return core.Group{core.Show{When: func() bool { return !l.Open() }, Then: func(cx *core.Scope) core.Node {
		return l.edge(cx)
	}}, layer}
}

// edge is the strip along the window's edge a drag pulls the closed
// panel in from: past half its size, or fast enough, it opens.
func (l Layer) edge(cx *core.Scope) core.Node {
	m := l.Motion
	zero, full, strip := core.Pt(0), core.Pct(100), core.Pt(l.EdgeSwipe)
	place := core.Style{Position: core.Absolute, Left: zero, Bottom: zero, Width: full, Height: strip}
	activation := core.PanActivation{ActiveOffsetY: 8, FailOffsetX: 12}
	switch l.Side {
	case core.PlaceTop:
		place = core.Style{Position: core.Absolute, Left: zero, Top: zero, Width: full, Height: strip}
	case core.PlaceLeft:
		place = core.Style{Position: core.Absolute, Left: zero, Top: zero, Width: strip, Height: full}
		activation = core.PanActivation{ActiveOffsetX: 8, FailOffsetY: 12}
	case core.PlaceRight:
		place = core.Style{Position: core.Absolute, Right: zero, Top: zero, Width: strip, Height: full}
		activation = core.PanActivation{ActiveOffsetX: 8, FailOffsetY: 12}
	}
	report := func(p float64) {
		if l.Progress != nil {
			l.Progress(p)
		}
	}
	pan := func(e core.PanEvent) {
		in := -m.pull(e.Translation)
		switch e.Phase {
		case core.GestureBegan, core.GestureChanged:
			if !m.shown.GetUntracked() || m.previewing {
				report(m.preview(in))
			}
			return
		}
		if !m.previewing {
			return
		}
		progress := m.preview(in)
		if e.Phase == core.GestureEnded && (progress >= 0.5 || -m.pull(e.Velocity) >= swipeVelocity) {
			report(1)
			l.EdgeOpen()
			// An app that keeps it closed sees it go back.
			cx.Post(func() {
				if m.previewing {
					report(0)
					m.goAway()
				}
			})
			return
		}
		report(0)
		m.goAway()
	}
	return core.Overlay{Style: place, Children: []core.Node{core.View{Style: parts.Fill, NoFocus: true,
		PanActivation: activation, OnPan: pan}}}
}
