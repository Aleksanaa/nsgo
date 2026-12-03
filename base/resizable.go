package base

import (
	"encoding/json"
	"log"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// Resizable panels follow gpui-base's resizable module, as NSH's do: a
// ResizablePanelGroup lays its ResizablePanels out along one axis with a
// handle between each two visible ones, whose drag resizes the panel
// before it; a ResizeHandle is the same band on its own, for anything
// else a drag resizes (a dock's edge).

// Axis is the axis resizable panels are laid out and resized along.
type Axis uint8

const (
	// Horizontal lays panels out side by side, their handles dragged left
	// and right.
	Horizontal Axis = iota
	// Vertical stacks them, their handles dragged up and down.
	Vertical
)

// PanelMinSize is the smallest a resizable panel gets by default, and
// PanelMaxSize what it is unbounded at.
const (
	PanelMinSize core.Points = 100
	PanelMaxSize core.Points = math.MaxFloat32
)

// A handle's band is 3 points across, its line in the middle, and takes
// 10 points more either side on touch screens; screen readers move it 10
// points a step.
const (
	handleSlop  core.Points = 10
	handleStep  core.Points = 10
	handleGroup             = "resize-handle"
	// minSlack is how far past its minimum a panel laid out on pixels
	// still is at it.
	minSlack core.Points = 0.5
)

// ResizablePanelGroup lays out its panels along Axis, inside its padding,
// each visible one at the size it wants: the size the user last dragged it
// to, else its Size or SizePercent. Panels without a size share what is
// left; when every panel has one, they share what is left over in
// proportion. A group too small for them shrinks them, fixed ones aside,
// and they come back as room returns; one too short for their minimums
// shares its length in proportion to them.
//
// Its panels are Panels, with a handle on each boundary between two
// visible ones; without Panels they are the ResizablePanels among its
// Children, with the ResizableHandles the app places between them. Its
// parts keep the order they are first made in: hide a panel with Visible
// rather than leaving it out.
//
// A handle is a band with the resize cursor and the adjustable role,
// whose drag resizes the panel before it, taking from the panels after
// it, nearest first, as far as their minimums let it; a Collapsible
// panel collapses as a drag takes it past half its minimum, and expands
// as one gives it as much back. Screen readers move it Step a step. With
// Keyboard a handle is a Tab stop, which the arrows along Axis move by
// Step, and with Shift, Page Up and Page Down by LargeStep, stopping at a
// panel's minimum unless StepCollapses; Home and End move it as far as it
// goes, collapsing a panel that can, and Enter collapses the Collapsible
// panel beside it or brings it back to the size it had. Escape during a
// drag puts the layout back as it was. The band is a group (Style.Group
// "resize-handle"), so the app's HandleStyle and HandleThumbStyle follow
// its hover and press with a GroupStyle.
type ResizablePanelGroup struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Axis   Axis
	Panels []ResizablePanel
	// Children are its parts when it has no Panels: ResizablePanels and
	// ResizableHandles.
	Children []core.Node
	// OnResize receives every visible panel's size after a drag or a
	// screen reader's step changed them, never after the group resized;
	// OnResizePercent receives their shares of the room the handles and
	// gaps leave, in percent.
	OnResize        func(sizes []core.Points)
	OnResizePercent func(percents []float32)
	// OnDragStart and OnDragEnd hear a drag of a handle start and end, told
	// the boundary it is on: after the handle'th visible panel. A press is a
	// drag that did not move, Escape ends one, and OnDragEnd follows the
	// drag's OnResize, whether or not it moved the panels.
	OnDragStart, OnDragEnd func(handle int)
	// OnResizing hears each change of the layout before it is made, every
	// step of a drag, a key or a screen reader, and Escape putting a
	// drag's layout back, and cancels it by returning false: the layout
	// stays as it was.
	OnResizing func(change ResizeChange) bool
	// Keyboard makes the handles Tab stops that the keys move.
	Keyboard bool
	// Step is how far an arrow key or a screen reader's step moves a
	// handle, 10 points when 0; LargeStep is how far Shift with an arrow,
	// Page Up and Page Down move it, 4 steps when 0.
	Step, LargeStep core.Points
	// StepCollapses has a key that steps a Collapsible panel already at its
	// minimum further collapse it, rather than stop there.
	StepCollapses bool
	// AutoSave keeps the panels' shares and collapsed states in the app's
	// storage under this key after each drag, and starts from them: a
	// layout the user comes back to. Read as it is made.
	AutoSave string
	Disabled func() bool

	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	// HandleStyle styles each handle's line: 1 point across and as long
	// as the boundary unless it says otherwise. A ResizableHandle's own
	// style merges over it.
	HandleClass     string
	HandleStyle     core.Style
	HandleStyleFunc func() core.Style
	// HandleThumbClass or HandleThumbStyle, when set, styles a grip
	// centered on the line, drawn upright as on a vertical line and
	// turned a quarter on a horizontal one.
	HandleThumbClass     string
	HandleThumbStyle     core.Style
	HandleThumbStyleFunc func() core.Style
	// RenderHandle renders what is inside each handle's line, told which
	// handle it is and how far the pointer has gone with it; it is drawn
	// again when the handle's state changes, never as a drag moves. A
	// ResizableHandle with children draws them instead.
	RenderHandle func(cx *core.Scope, h ResizeHandleContext) core.Node
	// HandleLabel names the handles for assistive technology.
	HandleLabel string
	// HandleValuePercent reports each handle's value to assistive
	// technology as the share of the room the panel before it takes, in
	// percent, rather than its size in points. Either way the value ranges
	// over the sizes Home and End take that panel to.
	HandleValuePercent bool
	// HandleValueText, when set, is what assistive technology reads for a
	// handle's value.
	HandleValueText func(v ResizeHandleValue) string
	TestID          string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// ResizeReason is what changes a ResizablePanelGroup's layout.
type ResizeReason uint8

const (
	// ResizeReasonDrag is a drag of a handle, or a press, a drag that did
	// not move.
	ResizeReasonDrag ResizeReason = iota + 1
	// ResizeReasonKey is a key on a handle with the focus.
	ResizeReasonKey
	// ResizeReasonStep is a screen reader's increment or decrement.
	ResizeReasonStep
	// ResizeReasonCancel is Escape putting a drag's layout back.
	ResizeReasonCancel
)

func (r ResizeReason) String() string {
	return [...]string{"", "drag", "key", "step", "cancel"}[r]
}

// ResizeChange is a layout a ResizablePanelGroup is about to take: every
// visible panel's, in order.
type ResizeChange struct {
	Sizes []core.Points
	// Percents are the sizes' shares of the room the handles and gaps
	// leave, nil before the group is laid out.
	Percents  []float32
	Collapsed []bool
	Reason    ResizeReason
}

// ResizeHandleState is how far the pointer has gone with a handle. A
// drag takes the pointer off the band within a point or two, so the
// handle follows its progression itself rather than its hover.
type ResizeHandleState uint8

const (
	// HandleIdle is a handle the pointer is elsewhere from.
	HandleIdle ResizeHandleState = iota
	// HandleHovered is one the pointer is over.
	HandleHovered
	// HandlePressed is one the pointer went down on and has not dragged.
	HandlePressed
	// HandleDragging is one being dragged.
	HandleDragging
)

func (s ResizeHandleState) String() string {
	return [...]string{"idle", "hovered", "pressed", "dragging"}[s]
}

// Active reports whether the pointer holds the handle: pressed on it or
// dragging it.
func (s ResizeHandleState) Active() bool { return s == HandlePressed || s == HandleDragging }

// ResizeHandleContext is what RenderHandle is told about a handle.
type ResizeHandleContext struct {
	// Index is the boundary after the Index'th visible panel.
	Index int
	Axis  Axis
	State ResizeHandleState
}

// ResizeHandleValue is what HandleValueText is told about a handle: the
// panel before it.
type ResizeHandleValue struct {
	// Index is the boundary after the Index'th visible panel.
	Index int
	// Size is the panel's along the axis, and Percent its share of the room
	// the handles and gaps leave, 0 before the group is laid out.
	Size      core.Points
	Percent   float32
	Collapsed bool
}

// ResizablePanel is one panel of a ResizablePanelGroup: one of its
// Panels, or a part among its Children.
type ResizablePanel struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// Size is the size the panel wants along the group, within its
	// range; a new one from the app replaces what the user dragged it to.
	// Without it, or while it returns 0, the panel shares what the others
	// leave. SizePercent is the same as a share of the room the handles
	// and gaps leave, in percent, over Size.
	Size        func() core.Points
	SizePercent func() float32
	// MinSize and MaxSize bound it: PanelMinSize when MinSize is 0 and
	// none when it is negative, unbounded when MaxSize is 0. MinPercent and
	// MaxPercent, when positive, bound it as shares of the room in percent,
	// over them. A panel with a share keeps the share the user drags it to
	// as the group resizes, rather than the size.
	MinSize, MaxSize       core.Points
	MinPercent, MaxPercent float32
	// Fixed keeps its size while the group is too small for the panels.
	Fixed bool
	// Collapsible collapses it to CollapsedSize as a drag takes it past
	// half its minimum, and expands it as a drag gives it as much back;
	// CollapsedPercent, when positive, is that size as a share of the room
	// in percent, over CollapsedSize. Collapsed is whether it is, the
	// app's, a change of it reported with OnCollapse; without it the panel
	// keeps its own. Either way Enter brings it back to the size it had as
	// it collapsed.
	Collapsible      bool
	CollapsedSize    core.Points
	CollapsedPercent float32
	Collapsed        func() bool
	OnCollapse       func(collapsed bool)
	// Visible hides the panel while it returns false; it comes back at
	// the size it wanted.
	Visible func() bool
	// OnResize receives its size after a drag or a step changed it.
	OnResize  func(size core.Points)
	Class     string
	Style     core.Style
	StyleFunc func() core.Style
	Children  []core.Node
	TestID    string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

func (p *ResizablePanel) limits() (lo, hi core.Points) {
	lo, hi = p.MinSize, p.MaxSize
	switch {
	case lo == 0:
		lo = PanelMinSize
	case lo < 0:
		lo = 0
	}
	if hi <= 0 {
		hi = PanelMaxSize
	}
	return lo, max(hi, lo)
}

// shares says the panel keeps a share of the room rather than a size.
func (p *ResizablePanel) shares() bool {
	return p.SizePercent != nil || p.MinPercent > 0 || p.MaxPercent > 0
}

// resizableKey is how a group's parts find it.
var resizableKey = core.NewKey[*resizableCtl]("base.resizable", nil)

// resizableCtl is what a group's panels and handles share.
type resizableCtl struct {
	cx         *core.Scope
	g          ResizablePanelGroup
	horizontal bool
	// parts are the panels and handles in the order they were made.
	parts   []*resizablePart
	order   int
	changed *core.Signal[int]
	// frame is the group's length along the axis, length that inside its
	// padding and border, room what its handles that take room take of it,
	// and gaps what the space between its children does.
	frame, room, gaps *core.Signal[core.Points]
	// laid counts the layouts that resized or moved a panel.
	laid   *core.Signal[int]
	length *core.Memo[core.Points]
	ref    *core.Ref
	scale  *core.Memo[float32]
	shown  *core.Memo[[]*resizablePart]
	// drag is the resize a drag started from, moved where it took it;
	// before is what the panels wanted as it started, which Escape puts
	// back, dragAt the handle dragged, and dragging says one is under way.
	drag, moved *groupResize
	before      []panelWant
	dragAt      int
	dragging    *core.Signal[bool]
	// saved is what AutoSave kept, nil for nothing.
	saved *resizableLayout
}

// resizablePart is a panel, or a handle when p is nil.
type resizablePart struct {
	order int
	p     *ResizablePanel
	// user is what a drag gave the panel; own its collapsed state when
	// the app keeps none.
	user *core.Signal[userSize]
	own  *core.Signal[bool]
	// measured is its laid out size along the axis, at offset.
	measured, offset core.Points
	// restore is the size the panel had as it last collapsed, by a drag,
	// a key or the app, which Enter brings it back to.
	restore core.Points
	// room is what a handle takes of the group's length.
	room core.Points
}

// panelWant is what a panel wanted: its user size and its own collapsed
// state.
type panelWant struct {
	pt   *resizablePart
	user userSize
	own  bool
}

// userSize is a size a drag gave a panel, in points or, for one that
// shares the room, in percent.
type userSize struct {
	v        float32
	pct, set bool
}

// resizableLayout is what AutoSave keeps: each panel's share in percent,
// negative for none, and whether it is collapsed, in the panels' order.
type resizableLayout struct {
	Sizes     []float32 `json:"sizes"`
	Collapsed []bool    `json:"collapsed"`
}

func resizableStorageKey(name string) string { return "nsgo.resizable." + name }

// groupResize is a resize of the visible panels: their sizes, ranges and
// fixed flags, and which are collapsed.
type groupResize struct {
	st        *resizeState
	panels    []*resizablePart
	collapsed []bool
}

func (r *groupResize) clone() *groupResize {
	st := r.st.clone()
	st.ranges = slices.Clone(r.st.ranges)
	return &groupResize{st: st, panels: r.panels, collapsed: slices.Clone(r.collapsed)}
}

func (c *resizableCtl) add(cx *core.Scope, p *ResizablePanel) *resizablePart {
	pt := &resizablePart{order: c.order, p: p}
	c.order++
	if p != nil {
		index := 0
		for _, o := range c.parts {
			if o.p != nil {
				index++
			}
		}
		pt.user = core.NewSignal(cx, userSize{})
		pt.own = core.NewSignal(cx, false)
		if l := c.saved; l != nil {
			if index < len(l.Sizes) && l.Sizes[index] >= 0 {
				pt.user.Set(userSize{v: l.Sizes[index], pct: true, set: true})
			}
			if index < len(l.Collapsed) {
				pt.own.Set(l.Collapsed[index] && p.Collapsible)
			}
		}
		if p.Collapsible {
			// The size it was laid out at as it collapses, before it is laid
			// out collapsed.
			was := false
			cx.Effect(func() {
				now := c.collapsed(pt)
				if now && !was {
					pt.restore = pt.measured
				}
				was = now
			})
		}
		if p.Size != nil || p.SizePercent != nil {
			// A new size from the app replaces the user's.
			first := true
			cx.Effect(func() {
				if p.SizePercent != nil {
					p.SizePercent()
				}
				if p.Size != nil {
					p.Size()
				}
				if !first {
					cx.Untrack(func() { pt.user.Set(userSize{}) })
				}
				first = false
			})
		}
	}
	c.parts = append(c.parts, pt)
	cx.Untrack(func() { c.changed.Update(func(n int) int { return n + 1 }) })
	cx.Cleanup(func() {
		c.parts = slices.DeleteFunc(c.parts, func(o *resizablePart) bool { return o == pt })
		cx.Untrack(func() { c.changed.Update(func(n int) int { return n + 1 }) })
	})
	return pt
}

func (c *resizableCtl) visible(pt *resizablePart) bool {
	return pt.p.Visible == nil || pt.p.Visible()
}

// avail is the room the handles and gaps leave the panels.
func (c *resizableCtl) avail() core.Points {
	return max(c.length.Get()-c.room.Get()-c.gaps.Get(), 0)
}

// laidOut takes a panel's layout.
func (c *resizableCtl) laidOut(pt *resizablePart, b core.Bounds) {
	size, offset := b.Size.Width, b.Origin.X
	if !c.horizontal {
		size, offset = b.Size.Height, b.Origin.Y
	}
	if size == pt.measured && offset == pt.offset {
		return
	}
	pt.measured, pt.offset = size, offset
	c.cx.Batch(func() {
		c.measureGaps()
		c.laid.Update(func(n int) int { return n + 1 })
	})
}

// measureGaps measures the gaps between the group's children as what the
// span of its visible panels has besides them and the handles' room,
// whatever sets them: Style, StyleFunc or Class.
func (c *resizableCtl) measureGaps() {
	var gaps core.Points
	c.cx.Untrack(func() {
		shown := c.shown.Get()
		if len(shown) < 2 {
			return
		}
		start, end := core.Points(math.MaxFloat32), core.Points(-math.MaxFloat32)
		var sum core.Points
		for _, o := range shown {
			start, end = min(start, o.offset), max(end, o.offset+o.measured)
			sum += o.measured
		}
		gaps = max(end-start-sum-c.room.Get(), 0)
	})
	// Rounding to pixels moves a gap less than a point.
	if d := gaps - c.gaps.GetUntracked(); d >= 0.5 || d <= -0.5 {
		c.gaps.Set(gaps)
	}
}

func (c *resizableCtl) pct(v float32) core.Points { return core.Points(v) * c.avail() / 100 }

// collapsedSize is the panel's size while it is collapsed.
func (c *resizableCtl) collapsedSize(p *ResizablePanel) core.Points {
	if p.CollapsedPercent > 0 {
		return c.pct(p.CollapsedPercent)
	}
	return p.CollapsedSize
}

func (c *resizableCtl) collapsed(pt *resizablePart) bool {
	switch {
	case !pt.p.Collapsible:
		return false
	case pt.p.Collapsed != nil:
		return pt.p.Collapsed()
	}
	return pt.own.Get()
}

// expanded is the panel's range while it is not collapsed, its minimum
// cut by the group's scale.
func (c *resizableCtl) expanded(pt *resizablePart) (lo, hi core.Points) {
	lo, hi = pt.p.limits()
	if pt.p.MinPercent > 0 {
		lo = c.pct(pt.p.MinPercent)
	}
	if pt.p.MaxPercent > 0 {
		hi = c.pct(pt.p.MaxPercent)
	}
	return lo * core.Points(c.scale.Get()), max(hi, lo)
}

// ranged is the panel's range: its size alone while it is collapsed.
func (c *resizableCtl) ranged(pt *resizablePart) (lo, hi core.Points) {
	if c.collapsed(pt) {
		cs := c.collapsedSize(pt.p)
		return cs, cs
	}
	return c.expanded(pt)
}

// wanted is the size the panel wants, a share in percent when pct is
// positive, if any.
func (c *resizableCtl) wanted(pt *resizablePart) (size core.Points, pct float32, ok bool) {
	if c.collapsed(pt) {
		return c.collapsedSize(pt.p), 0, true
	}
	if u := pt.user.Get(); u.set {
		if u.pct {
			return c.pct(u.v), u.v, true
		}
		return core.Points(u.v), 0, true
	}
	if f := pt.p.SizePercent; f != nil {
		if v := f(); v > 0 {
			return c.pct(v), v, true
		}
	}
	if f := pt.p.Size; f != nil {
		if size := f(); size > 0 {
			return size, 0, true
		}
	}
	return 0, 0, false
}

func (c *resizableCtl) panelStyle(pt *resizablePart) func() core.Style {
	return func() core.Style {
		if !c.visible(pt) {
			return core.Style{Display: core.DisplayNone}
		}
		lo, hi := c.ranged(pt)
		all := true
		for _, o := range c.shown.Get() {
			if _, _, ok := c.wanted(o); !ok {
				all = false
			}
		}
		var s core.Style
		if w, pct, ok := c.wanted(pt); ok && pct > 0 {
			// A share lays out as one of the group's length until the group
			// is measured, then of the room the handles and gaps leave.
			s.FlexBasis, s.FlexGrow, s.FlexShrink = core.Pct(pct), 0, core.Shrink(1)
			if w > 0 {
				s.FlexBasis = core.Pt(w)
			}
			if all {
				s.FlexGrow = pct
			}
			if pt.p.Fixed {
				s.FlexShrink = core.NoShrink
			}
		} else if ok {
			w = min(max(w, lo), hi)
			s.FlexBasis, s.FlexGrow, s.FlexShrink = core.Pt(w), 0, core.Shrink(float32(w))
			if all {
				s.FlexGrow = float32(w)
			}
			if pt.p.Fixed || c.collapsed(pt) {
				s.FlexShrink = core.NoShrink
			}
		} else {
			s.FlexBasis, s.FlexGrow, s.FlexShrink = core.Pt(0), 1, core.Shrink(1)
		}
		if c.horizontal {
			s.MinWidth, s.MaxWidth = core.Pt(lo), maxLength(hi)
		} else {
			s.MinHeight, s.MaxHeight = core.Pt(lo), maxLength(hi)
		}
		if f := pt.p.StyleFunc; f != nil {
			s = s.Merge(f())
		}
		return s
	}
}

func (c *resizableCtl) disabled() bool { return is(c.g.Disabled) }

// start is a resize of the visible panels as they are laid out.
func (c *resizableCtl) start() *groupResize {
	r := &groupResize{st: &resizeState{container: core.Untracked(c.cx, c.avail)}}
	c.cx.Untrack(func() {
		r.panels = c.shown.Get()
		for _, pt := range r.panels {
			lo, hi := c.ranged(pt)
			r.st.sizes = append(r.st.sizes, pt.measured)
			r.st.ranges = append(r.st.ranges, [2]core.Points{lo, hi})
			r.st.fixed = append(r.st.fixed, pt.p.Fixed)
			r.collapsed = append(r.collapsed, c.collapsed(pt))
		}
	})
	return r
}

// resize is from with the panel before handle h given d more, collapsing
// or expanding the panels either side of the handle as it passes half
// their minimum, and going on past one it collapsed after the handle; a
// step stops at a minimum rather than collapse, unless StepCollapses and
// the panel is at its minimum already, and expands a collapsed panel it
// moves toward.
func (c *resizableCtl) resize(from *groupResize, h int, d core.Points, step bool) *groupResize {
	to := from.clone()
	if h < 0 || h+1 >= len(from.panels) {
		return to
	}
	target := from.st.sizes[h] + d
	var collapsedAt [2]core.Points
	c.cx.Untrack(func() {
		collapsedAt[0] = c.collapsedSize(from.panels[h].p)
		collapsedAt[1] = c.collapsedSize(from.panels[h+1].p)
	})
	half := func(k int) (lo, hi, at core.Points) {
		c.cx.Untrack(func() { lo, hi = c.expanded(from.panels[k]) })
		cs := collapsedAt[k-h]
		return lo, hi, cs + (lo-cs)/2
	}
	if before := from.panels[h].p; before.Collapsible {
		lo, hi, at := half(h)
		switch {
		case step && to.collapsed[h] && target > from.st.sizes[h]:
			to.collapsed[h], to.st.ranges[h] = false, [2]core.Points{lo, hi}
			target = max(target, lo)
		case step && !to.collapsed[h] && target < lo && c.g.StepCollapses && from.st.sizes[h] <= lo+minSlack:
			to.collapsed[h], to.st.ranges[h] = true, [2]core.Points{collapsedAt[0], collapsedAt[0]}
			target = collapsedAt[0]
		case step && !to.collapsed[h] && target < lo:
			target = min(lo, from.st.sizes[h])
		case to.collapsed[h] && target >= at:
			to.collapsed[h], to.st.ranges[h] = false, [2]core.Points{lo, hi}
			target = max(target, lo)
		case to.collapsed[h]:
			target = from.st.sizes[h]
		case target < lo && target <= at:
			to.collapsed[h], to.st.ranges[h] = true, [2]core.Points{collapsedAt[0], collapsedAt[0]}
			target = collapsedAt[0]
		case target < lo:
			target = lo
		}
	}
	if after := from.panels[h+1].p; after.Collapsible {
		lo, hi, at := half(h + 1)
		rest := from.st.sizes[h+1] - (target - from.st.sizes[h])
		switch {
		case step && to.collapsed[h+1] && target < from.st.sizes[h]:
			to.collapsed[h+1], to.st.ranges[h+1] = false, [2]core.Points{lo, hi}
			target = from.st.sizes[h] - (max(rest, lo) - from.st.sizes[h+1])
		case step && !to.collapsed[h+1] && target > from.st.sizes[h] && rest < lo && c.g.StepCollapses && from.st.sizes[h+1] <= lo+minSlack:
			to.collapsed[h+1], to.st.ranges[h+1] = true, [2]core.Points{collapsedAt[1], collapsedAt[1]}
			target = from.st.sizes[h] + from.st.sizes[h+1] - collapsedAt[1]
		case step:
		case to.collapsed[h+1] && target < from.st.sizes[h] && rest >= at:
			to.collapsed[h+1], to.st.ranges[h+1] = false, [2]core.Points{lo, hi}
			target = from.st.sizes[h] - (max(rest, lo) - from.st.sizes[h+1])
		case to.collapsed[h+1] && target < from.st.sizes[h]:
			target = from.st.sizes[h]
		case !to.collapsed[h+1] && target > from.st.sizes[h] && rest < lo && rest <= at:
			to.collapsed[h+1], to.st.ranges[h+1] = true, [2]core.Points{collapsedAt[1], collapsedAt[1]}
			target = max(target, from.st.sizes[h]+from.st.sizes[h+1]-collapsedAt[1])
		}
	}
	to.st.resizeAtHandle(h, target)
	return to
}

// same says a and b are one layout.
func (a *groupResize) same(b *groupResize) bool {
	return slices.Equal(a.st.sizes, b.st.sizes) && slices.Equal(a.collapsed, b.collapsed)
}

// change asks the app about to, the layout from moves to, and has the
// panels take it; false when the app refused it.
func (c *resizableCtl) change(from, to *groupResize, reason ResizeReason) bool {
	if from.same(to) {
		return true
	}
	if f := c.g.OnResizing; f != nil {
		ch := ResizeChange{Sizes: slices.Clone(to.st.sizes), Collapsed: slices.Clone(to.collapsed), Reason: reason}
		if avail := core.Untracked(c.cx, c.avail); avail > 0 {
			for _, size := range to.st.sizes {
				ch.Percents = append(ch.Percents, float32(size*100/avail))
			}
		}
		if !f(ch) {
			return false
		}
	}
	c.apply(from, to)
	return true
}

// steps are the group's Step and LargeStep.
func (c *resizableCtl) steps() (step, large core.Points) {
	step, large = c.g.Step, c.g.LargeStep
	if step <= 0 {
		step = handleStep
	}
	if large <= 0 {
		large = 4 * step
	}
	return step, large
}

// stepBy moves handle h by d for reason and reports the layout.
func (c *resizableCtl) stepBy(h int, d core.Points, step bool, reason ResizeReason) {
	from := c.start()
	if to := c.resize(from, h, d, step); c.change(from, to, reason) {
		c.report(from, to)
	}
}

// reach is the smallest and largest sizes the panel before handle h
// takes as the layout stands, which Home and End take it to: a collapsed
// panel keeps the range it expands in. It is tracked, following the
// panels' layouts.
func (c *resizableCtl) reach(h int) (lo, hi core.Points) {
	c.laid.Get()
	c.avail()
	c.scale.Get()
	length := c.length.Get()
	for _, pt := range c.shown.Get() {
		c.collapsed(pt)
		c.wanted(pt)
	}
	from := c.start()
	lo = c.resize(from, h, -length, false).st.sizes[h]
	hi = c.resize(from, h, length, false).st.sizes[h]
	return lo, max(hi, lo)
}

// toggle collapses the Collapsible panel beside handle h, the one before
// it first, or brings it back to the size it had, reporting whether there
// is one.
func (c *resizableCtl) toggle(h int) bool {
	from := c.start()
	if h < 0 || h+1 >= len(from.panels) {
		return false
	}
	k := h
	if !from.panels[k].p.Collapsible {
		k = h + 1
	}
	pt := from.panels[k]
	if !pt.p.Collapsible {
		return false
	}
	target := core.Untracked(c.cx, func() core.Points { return c.collapsedSize(pt.p) })
	if from.collapsed[k] {
		var lo core.Points
		c.cx.Untrack(func() { lo, _ = c.expanded(pt) })
		target = max(pt.restore, lo)
	}
	d := target - from.st.sizes[k]
	if k == h+1 {
		d = -d
	}
	to := c.resize(from, h, d, false)
	if c.change(from, to, ResizeReasonKey) {
		c.report(from, to)
	}
	return true
}

// key moves handle h for e, reporting whether it took the key.
func (c *resizableCtl) key(h int, e core.KeyEvent) bool {
	if h < 0 {
		return false
	}
	m := e.Modifiers
	if m.Control || m.Alt || m.Platform {
		return false
	}
	step, large := c.steps()
	if m.Shift {
		step = large
	}
	back, on := "left", "right"
	if !c.horizontal {
		back, on = "up", "down"
	} else if core.Untracked(c.cx, c.cx.Env().RTL) {
		back, on = on, back
	}
	switch e.Key {
	case back:
		c.stepBy(h, -step, true, ResizeReasonKey)
	case on:
		c.stepBy(h, step, true, ResizeReasonKey)
	case "pageup":
		c.stepBy(h, large, true, ResizeReasonKey)
	case "pagedown":
		c.stepBy(h, -large, true, ResizeReasonKey)
	case "home":
		c.stepBy(h, -core.Untracked(c.cx, c.length.Get), false, ResizeReasonKey)
	case "end":
		c.stepBy(h, core.Untracked(c.cx, c.length.Get), false, ResizeReasonKey)
	case "enter":
		return !m.Shift && c.toggle(h)
	default:
		return false
	}
	return true
}

// wants is what every panel wants, for Escape to put back.
func (c *resizableCtl) wants() []panelWant {
	var out []panelWant
	c.cx.Untrack(func() {
		for _, pt := range c.parts {
			if pt.p != nil {
				out = append(out, panelWant{pt: pt, user: pt.user.Get(), own: pt.own.Get()})
			}
		}
	})
	return out
}

// cancelDrag puts the layout back as it was when the drag started.
func (c *resizableCtl) cancelDrag() {
	if c.drag == nil {
		return
	}
	if c.moved != nil && !c.moved.same(c.drag) {
		if f := c.g.OnResizing; f != nil {
			ch := ResizeChange{Sizes: slices.Clone(c.drag.st.sizes), Collapsed: slices.Clone(c.drag.collapsed), Reason: ResizeReasonCancel}
			if avail := core.Untracked(c.cx, c.avail); avail > 0 {
				for _, size := range c.drag.st.sizes {
					ch.Percents = append(ch.Percents, float32(size*100/avail))
				}
			}
			if !f(ch) {
				return
			}
		}
		var collapses []func()
		c.cx.Batch(func() {
			for _, w := range c.before {
				collapsed := core.Untracked(c.cx, func() bool { return c.collapsed(w.pt) })
				w.pt.user.Set(w.user)
				if w.pt.p.Collapsed == nil {
					w.pt.own.Set(w.own)
				}
				if p := w.pt.p; p.Collapsible && p.OnCollapse != nil {
					if k := slices.Index(c.drag.panels, w.pt); k >= 0 && c.drag.collapsed[k] != collapsed {
						was := c.drag.collapsed[k]
						collapses = append(collapses, func() { p.OnCollapse(was) })
					}
				}
			}
		})
		for _, f := range collapses {
			f()
		}
	}
	c.endDrag()
}

// endDrag ends the drag under way and reports it.
func (c *resizableCtl) endDrag() {
	h := c.dragAt
	c.drag, c.moved, c.before = nil, nil, nil
	c.dragging.Set(false)
	if f := c.g.OnDragEnd; f != nil {
		f(h)
	}
}

// apply has the panels a resize moved want their new sizes, and those it
// collapsed or expanded follow it; the one panel without a size, when
// there is one, keeps none and takes the rest, which is what the resize
// gives it.
func (c *resizableCtl) apply(from, to *groupResize) {
	unsized, count := -1, 0
	c.cx.Untrack(func() {
		for k, pt := range to.panels {
			if _, _, ok := c.wanted(pt); !ok {
				unsized, count = k, count+1
			}
		}
	})
	avail := core.Untracked(c.cx, c.avail)
	var collapses []func()
	c.cx.Batch(func() {
		for k, pt := range to.panels {
			if now := core.Untracked(c.cx, func() bool { return c.collapsed(pt) }); now != to.collapsed[k] {
				collapsed, p := to.collapsed[k], pt.p
				if p.Collapsed == nil {
					pt.own.Set(collapsed)
				}
				if p.OnCollapse != nil {
					collapses = append(collapses, func() { p.OnCollapse(collapsed) })
				}
			}
			if to.collapsed[k] || to.st.sizes[k] == from.st.sizes[k] || count == 1 && k == unsized {
				continue
			}
			if pt.p.shares() || c.g.AutoSave != "" {
				if avail > 0 {
					pt.user.Set(userSize{v: float32(to.st.sizes[k] * 100 / avail), pct: true, set: true})
				}
			} else {
				pt.user.Set(userSize{v: float32(to.st.sizes[k]), set: true})
			}
		}
	})
	for _, f := range collapses {
		f()
	}
}

func (c *resizableCtl) report(from, to *groupResize) {
	if slices.Equal(from.st.sizes, to.st.sizes) && slices.Equal(from.collapsed, to.collapsed) {
		return
	}
	for k, pt := range to.panels {
		if f := pt.p.OnResize; f != nil && from.st.sizes[k] != to.st.sizes[k] {
			f(to.st.sizes[k])
		}
	}
	if c.g.OnResize != nil {
		c.g.OnResize(slices.Clone(to.st.sizes))
	}
	avail := core.Untracked(c.cx, c.avail)
	if c.g.OnResizePercent != nil && avail > 0 {
		percents := make([]float32, len(to.st.sizes))
		for k, size := range to.st.sizes {
			percents[k] = float32(size * 100 / avail)
		}
		c.g.OnResizePercent(percents)
	}
	c.save()
}

// save keeps the layout under AutoSave.
func (c *resizableCtl) save() {
	if c.g.AutoSave == "" {
		return
	}
	var l resizableLayout
	c.cx.Untrack(func() {
		for _, pt := range c.parts {
			if pt.p == nil {
				continue
			}
			share := float32(-1)
			if u := pt.user.Get(); u.set && u.pct {
				share = u.v
			}
			l.Sizes = append(l.Sizes, share)
			l.Collapsed = append(l.Collapsed, c.collapsed(pt))
		}
	})
	if data, err := json.Marshal(l); err == nil {
		if err := c.cx.Storage().SetItem(resizableStorageKey(c.g.AutoSave), string(data)); err != nil {
			log.Printf("ResizablePanelGroup: saving %q: %v", c.g.AutoSave, err)
		}
	}
}

// Render implements core.Node.
func (g ResizablePanelGroup) Render(cx *core.Scope) core.Node {
	c := &resizableCtl{cx: cx, g: g, horizontal: g.Axis != Vertical, changed: core.NewSignal(cx, 0),
		frame: core.NewSignal(cx, core.Points(0)), room: core.NewSignal(cx, core.Points(0)), gaps: core.NewSignal(cx, core.Points(0)),
		laid: core.NewSignal(cx, 0), dragging: core.NewSignal(cx, false), ref: refOr(g.Ref)}
	// The panels share what is inside the group's padding and border, once
	// it is laid out.
	c.length = core.NewMemo(cx, func() core.Points {
		frame := c.frame.Get()
		if box, ok := c.ref.ContentBox(); ok && frame > 0 {
			if c.horizontal {
				return box.Size.Width
			}
			return box.Size.Height
		}
		return frame
	})
	if g.AutoSave != "" {
		var data string
		var ok bool
		cx.Untrack(func() { data, ok = cx.Storage().GetItem(resizableStorageKey(g.AutoSave)) })
		if ok {
			var l resizableLayout
			if json.Unmarshal([]byte(data), &l) == nil {
				c.saved = &l
			}
		}
	}
	c.shown = core.NewMemoFunc(cx, func() []*resizablePart {
		c.changed.Get()
		var out []*resizablePart
		for _, pt := range c.parts {
			if pt.p != nil && c.visible(pt) {
				out = append(out, pt)
			}
		}
		return out
	}, slices.Equal)
	// scale cuts every minimum by one ratio when the group is too short
	// for them together.
	c.scale = core.NewMemo(cx, func() float32 {
		var sum core.Points
		for _, pt := range c.shown.Get() {
			if c.collapsed(pt) {
				sum += c.collapsedSize(pt.p)
				continue
			}
			lo, _ := pt.p.limits()
			if pt.p.MinPercent > 0 {
				lo = c.pct(pt.p.MinPercent)
			}
			sum += lo
		}
		if l := c.avail(); sum > l && l > 0 {
			return float32(l / sum)
		}
		return 1
	})
	resizableKey.Provide(cx, c)
	children := g.Children
	if g.Panels != nil {
		children = make([]core.Node, 0, 2*len(g.Panels))
		for i, p := range g.Panels {
			if i > 0 {
				testID := ""
				if g.TestID != "" {
					testID = g.TestID + "-handle-" + strconv.Itoa(i-1)
				}
				children = append(children, ResizableHandle{TestID: testID})
			}
			children = append(children, p)
		}
	}
	children = append(slices.Clip(children), bindWhile(c.dragging.Get, core.KeyAlways, false, controlKey{"escape", false, c.cancelDrag}))
	style := func() core.Style {
		out := core.Style{Direction: core.Row}
		if !c.horizontal {
			out.Direction = core.Column
		}
		if g.StyleFunc != nil {
			out = out.Merge(g.StyleFunc())
		}
		return out
	}
	// It fills its container, as NSH's does, unless the app sizes it.
	return g.apply(c.ref, core.View{Class: strings.TrimSpace("size-full " + g.Class), Style: g.Style, StyleFunc: style, TestID: g.TestID, Tooltip: g.Tooltip,
		OnLayout: func(b core.Bounds) {
			size := b.Size.Width
			if !c.horizontal {
				size = b.Size.Height
			}
			if size != c.frame.GetUntracked() {
				c.frame.Set(size)
			}
			if g.OnLayout != nil {
				g.OnLayout(b)
			}
		},
		Children: children})
}

// Render implements core.Node: a panel among a ResizablePanelGroup's
// Children, or one of its Panels.
func (p ResizablePanel) Render(cx *core.Scope) core.Node {
	c := resizableKey.Use(cx)
	// Its content's handles are not the group's.
	resizableKey.Provide(cx, nil)
	if c == nil {
		return p.apply(p.Ref, core.View{Class: p.Class, Style: p.Style, StyleFunc: p.StyleFunc, TestID: p.TestID, OnLayout: p.OnLayout, Tooltip: p.Tooltip, Children: p.Children})
	}
	pt := c.add(cx, &p)
	return p.apply(p.Ref, core.View{Class: p.Class, Style: p.Style, StyleFunc: c.panelStyle(pt), TestID: p.TestID, Tooltip: p.Tooltip,
		OnLayout: func(b core.Bounds) {
			c.laidOut(pt, b)
			if p.OnLayout != nil {
				p.OnLayout(b)
			}
		},
		Children: p.Children})
}

// ResizableHandle is a handle of the ResizablePanelGroup around it,
// which the app places between two of its panels: on the boundary
// between the panel before it and the one after, while that one is
// visible and one before it is. The group's handle classes and styles
// go under its own, and its RenderHandle draws inside its line when it
// has no children.
type ResizableHandle struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	// TakesRoom lays the band out between the panels, Thickness across,
	// rather than over their boundary taking none.
	TakesRoom bool
	// Thickness is the band's width across the axis, which takes the
	// drag: 3 points when 0.
	Thickness      core.Points
	Class          string // the line's
	Style          core.Style
	StyleFunc      func() core.Style
	ThumbClass     string
	ThumbStyle     core.Style
	ThumbStyleFunc func() core.Style
	// Label names it for assistive technology, the group's HandleLabel
	// when empty.
	Label string
	// OnDoublePress hears a double click or tap, which apps take to bring
	// the panels back to their default sizes.
	OnDoublePress func()
	// Disabled keeps it from moving while it returns true, as the group's
	// Disabled keeps every handle.
	Disabled func() bool
	// Children are the app's, inside the line.
	Children []core.Node
	TestID   string
}

// Render implements core.Node.
func (r ResizableHandle) Render(cx *core.Scope) core.Node {
	c := resizableKey.Use(cx)
	if c == nil {
		return nil
	}
	me := c.add(cx, nil)
	// next is the panel made right after it, nil for none.
	next := func() *resizablePart {
		c.changed.Get()
		for _, pt := range c.parts {
			if pt.p != nil && pt.order > me.order {
				return pt
			}
		}
		return nil
	}
	// at is the boundary it is on: after the at'th visible panel.
	at := func() int {
		n := next()
		if n == nil {
			return -1
		}
		return slices.Index(c.shown.Get(), n) - 1
	}
	return core.Show{When: func() bool { return at() >= 0 }, Then: func(cx *core.Scope) core.Node {
		cx.Cleanup(func() {
			if me.room != 0 {
				c.room.Set(c.room.GetUntracked() - me.room)
				me.room = 0
			}
		})
		return r.band(cx, c, me, at)
	}}
}

func (r ResizableHandle) band(cx *core.Scope, c *resizableCtl, me *resizablePart, at func() int) core.Node {
	g := c.g
	off := func() bool { return c.disabled() || is(r.Disabled) }
	pan := func(e core.PanEvent) {
		switch e.Phase {
		case core.GestureBegan:
			h := core.Untracked(cx, at)
			if off() || h < 0 {
				return
			}
			c.drag, c.moved, c.before, c.dragAt = c.start(), nil, c.wants(), h
			c.dragging.Set(true)
			if g.OnDragStart != nil {
				g.OnDragStart(h)
			}
		case core.GestureEnded, core.GestureCancelled:
			// A drag ends even when the handle was disabled during it.
			if c.drag == nil {
				return
			}
			if c.moved != nil {
				c.report(c.drag, c.moved)
			}
			c.endDrag()
			return
		}
		h := core.Untracked(cx, at)
		if off() || c.drag == nil || h < 0 {
			return
		}
		d := e.Translation.X
		if !c.horizontal {
			d = e.Translation.Y
		} else if cx.Env().RTL() {
			d = -d
		}
		prev := c.moved
		if prev == nil {
			prev = c.drag
		}
		if to := c.resize(c.drag, h, d, false); c.change(prev, to, ResizeReasonDrag) {
			c.moved = to
		}
	}
	step := func(name string) {
		h := core.Untracked(cx, at)
		if off() || h < 0 {
			return
		}
		d, _ := c.steps()
		switch name {
		case core.ActionIncrement:
		case core.ActionDecrement:
			d = -d
		default:
			return
		}
		c.stepBy(h, d, false, ResizeReasonStep)
	}
	value := func() core.AccessibilityValue {
		h := at()
		if h < 0 {
			return core.AccessibilityValue{}
		}
		before := c.shown.Get()[h]
		collapsed := c.collapsed(before)
		lo, hi := c.reach(h)
		size, _, ok := c.wanted(before)
		if !ok {
			size = before.measured
		}
		if collapsed {
			size = c.collapsedSize(before.p)
		}
		size = min(max(size, lo), hi)
		v := core.AccessibilityValue{Min: float32(lo), Max: float32(hi), Now: float32(size)}
		avail := c.avail()
		var percent float32
		if avail > 0 {
			percent = float32(size * 100 / avail)
		}
		if g.HandleValuePercent && avail > 0 {
			v = core.AccessibilityValue{Min: float32(lo * 100 / avail), Max: float32(hi * 100 / avail), Now: percent}
		}
		if g.HandleValueText != nil {
			v.Text = g.HandleValueText(ResizeHandleValue{Index: h, Size: size, Percent: percent, Collapsed: collapsed})
		}
		return v
	}
	state := core.NewSignal(cx, HandleIdle)
	var content core.Node
	switch {
	case len(r.Children) > 0:
		content = core.Group(r.Children)
	case g.RenderHandle != nil:
		content = core.Dynamic(func(cx *core.Scope) core.Node {
			return g.RenderHandle(cx, ResizeHandleContext{Index: at(), Axis: g.Axis, State: state.Get()})
		})
	}
	label := r.Label
	if label == "" {
		label = g.HandleLabel
	}
	thickness := r.Thickness
	if thickness <= 0 {
		thickness = parts.HandleBand
	}
	under := func(groupFn, fn func() core.Style) func() core.Style {
		switch {
		case groupFn == nil:
			return fn
		case fn == nil:
			return groupFn
		}
		return func() core.Style { return groupFn().Merge(fn()) }
	}
	line := parts.Of(parts.JoinClasses(g.HandleClass, r.Class), g.HandleStyle.Merge(r.Style), under(g.HandleStyleFunc, r.StyleFunc))
	thumb := parts.Of(parts.JoinClasses(g.HandleThumbClass, r.ThumbClass), g.HandleThumbStyle.Merge(r.ThumbStyle), under(g.HandleThumbStyleFunc, r.ThumbStyleFunc))
	v := handleBandNode(handleBandSpec{horizontal: c.horizontal, room: r.TakesRoom, thickness: thickness, line: line, thumb: thumb, label: label, testID: r.TestID,
		disabled: off, onPan: pan, onStep: step, onDoublePress: r.OnDoublePress, value: value, touch: !core.Untracked(cx, cx.Env().Desktop),
		state: state, content: content})
	if g.Keyboard {
		v.Focusable = func() bool { return !off() }
		v.OnKeyDown = func(e core.KeyEvent) bool { return !off() && c.key(core.Untracked(cx, at), e) }
	}
	if r.TakesRoom {
		v.OnLayout = func(b core.Bounds) {
			size := b.Size.Width
			if !c.horizontal {
				size = b.Size.Height
			}
			if size != me.room {
				cx.Batch(func() {
					c.room.Set(c.room.GetUntracked() - me.room + size)
					me.room = size
					c.measureGaps()
				})
			}
		}
	}
	return r.apply(r.Ref, v)
}

// maxLength is a maximum size, none when unbounded.
func maxLength(hi core.Points) core.Length {
	if hi >= PanelMaxSize {
		return core.Length{}
	}
	return core.Pt(hi)
}

func isNaN(p core.Points) bool { return p != p }

// resizeState is gpui-base's sizing as data: the visible panels' sizes,
// ranges and fixed flags in a container, which a drag resizes.
type resizeState struct {
	sizes     []core.Points
	ranges    [][2]core.Points
	fixed     []bool
	container core.Points
}

func (s *resizeState) clone() *resizeState {
	return &resizeState{sizes: slices.Clone(s.sizes), ranges: s.ranges, fixed: s.fixed, container: s.container}
}

// resizeAtHandle gives the panel before handle ix size: growing takes
// from the panels after it, nearest first, as far as their minimums let
// it, passing over fixed ones but the next; shrinking below its minimum
// takes from the panels before it, and the panel after the handle gets
// what it gave. The total never exceeds the container.
func (s *resizeState) resizeAtHandle(ix int, size core.Points) {
	old := s.sizes
	if len(old) == 0 || ix >= len(old)-1 {
		return
	}
	moved := size - old[ix]
	if moved == 0 {
		return
	}
	lo, hi := s.ranges[ix][0], s.ranges[ix][1]
	next := min(max(size, lo), hi)
	main := ix
	sizes := slices.Clone(old)
	if moved > 0 {
		changed := next - old[ix]
		sizes[ix] = next
		for changed > 0 && ix < len(old)-1 {
			ix++
			if s.fixed[ix] && ix != main+1 {
				continue
			}
			take := min(changed, max(sizes[ix]-s.ranges[ix][0], 0))
			sizes[ix] -= take
			changed -= take
		}
	} else {
		changed := next - size
		sizes[ix] = next
		for changed > 0 && ix > 0 {
			ix--
			if s.fixed[ix] {
				continue
			}
			take := min(changed, max(sizes[ix]-s.ranges[ix][0], 0))
			changed -= take
			sizes[ix] -= take
		}
		sizes[main+1] += old[main] - size - changed
	}
	var total core.Points
	for _, x := range sizes {
		total += x
	}
	if total > s.container {
		sizes[main] = max(sizes[main]-(total-s.container), lo)
	}
	s.sizes = sizes
}
