package base

import (
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// Tooltip shows a hint beside its trigger while the pointer rests on it
// (on desktops), at once while the focus the keyboard moved is on it or
// inside it (Tab, an arrow, a shortcut, the app's Focus after a key), in
// every idiom, until it leaves or Escape is pressed, or while the app
// opens it, the only other way on touch screens unless Toggleable. A
// press that focuses the trigger leaves it to the pointer, as
// focus-visible: does. It never takes the pointer unless Hoverable. A
// View's Tooltip is the shorter form, with the defaults.
type Tooltip struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Open         func() bool
	DefaultOpen  bool
	OnOpenChange func(open bool, reason Reason)
	OnOpen       func()
	OnClose      func()
	// State, when set, follows the tooltip (PopupState).
	State *PopupState
	// PopupRef and PopupHooks are the bubble's view's.
	PopupRef   *core.Ref
	PopupHooks Hooks

	// Anchor, when set, is what the bubble is placed against instead of
	// the trigger, as Popover's: with no Trigger it renders none, and the
	// app opens it.
	Anchor func() *core.Ref
	// OnPosition, AlignOffset, ArrowRef and ArrowPadding are Popover's.
	OnPosition func(PopupPosition)
	// Placement defaults to above the trigger.
	Placement core.Placement
	Align     core.Align
	// Offset and Margin are 4 when 0.
	Offset, Margin, AlignOffset core.Points
	ArrowRef                    *core.Ref
	ArrowPadding                core.Points
	// Delay before it opens on hover; half a second when 0, or the
	// TooltipGroup's around it.
	Delay time.Duration
	// Disabled, while it holds, keeps it hidden.
	Disabled func() bool
	// Hoverable lets the pointer move from the trigger into the bubble,
	// which stays open while the pointer is on either.
	Hoverable bool
	// Toggleable makes a press on the trigger open and close it, the way
	// to it on touch screens.
	Toggleable bool

	Class          string // the trigger's
	Style          core.Style
	StyleFunc      func() core.Style
	PopupClass     string
	PopupStyle     core.Style
	PopupStyleFunc func() core.Style
	// StartingStyle and EndingStyle are the popup's, as Popover's.
	StartingClass string
	StartingStyle core.Style
	EndingClass   string
	EndingStyle   core.Style
	Trigger       core.Node
	Children      []core.Node
	TestID        string

	// toggle, set by Render for a Toggleable tooltip, is what a press on
	// the trigger does, once Hint made it.
	toggle *func()
}

// How long a Hoverable tooltip waits for the pointer to reach it, and how
// long after a tooltip of a group closed the next opens without a delay.
const (
	tooltipGrace   = 100 * time.Millisecond
	tooltipTimeout = 400 * time.Millisecond
)

// TooltipGroup holds tooltips that show one at a time: one opening
// closes the one shown, and once one showed, the next opens at once until
// Timeout after the last one closed, as a toolbar's do.
type TooltipGroup struct {
	// Delay, when set, is how long its tooltips wait before opening,
	// over their own; Timeout is 400 ms when 0.
	Delay, Timeout time.Duration
	Children       []core.Node
}

type tooltipGroup struct {
	delay, timeout time.Duration
	// shown closes the tooltip shown, if any.
	shown *func()
	// closed is when the last one closed, or zero while one shows.
	closed time.Time
}

var tooltipGroupKey = core.NewKey[*tooltipGroup]("base.tooltipGroup", nil)

// Render implements core.Node.
func (g TooltipGroup) Render(cx *core.Scope) core.Node {
	timeout := g.Timeout
	if timeout == 0 {
		timeout = tooltipTimeout
	}
	tooltipGroupKey.Provide(cx, &tooltipGroup{delay: g.Delay, timeout: timeout})
	return core.Group(g.Children)
}

// warm reports whether a tooltip of g showed lately, so the next opens
// at once.
func (g *tooltipGroup) warm(cx *core.Scope) bool {
	return g.shown != nil || !g.closed.IsZero() && cx.Now().Sub(g.closed) < g.timeout
}

// Render implements core.Node.
func (t Tooltip) Render(cx *core.Scope) core.Node {
	if t.Trigger == nil && t.Anchor != nil {
		tip, _ := t.Hint(cx, nil)
		return tip
	}
	hint := t
	hint.Class, hint.Style, hint.StyleFunc, hint.TestID, hint.Trigger = "", core.Style{}, nil, "", nil
	v := core.View{Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc, TestID: t.TestID,
		Tooltip: hint, Children: []core.Node{t.Trigger}}
	if t.Toggleable {
		toggle := new(func())
		hint.toggle = toggle
		v.Tooltip = hint
		v.OnPress = func(core.PressEvent) {
			if *toggle != nil {
				(*toggle)()
			}
		}
	}
	return t.apply(t.Ref, v)
}

// Hint implements core.HintTooltip: given as a view's Tooltip, the
// tooltip shows against that view, Trigger left out.
func (t Tooltip) Hint(cx *core.Scope, anchor *core.Ref) (core.Node, func(core.HintChange)) {
	disabled := func() bool { return t.Disabled != nil && t.Disabled() }
	st := newPopup(cx, t.Open, t.DefaultOpen && !core.Untracked(cx, disabled), t.OnOpenChange, t.OnOpen, t.OnClose)
	if t.Disabled != nil {
		// A disabled tooltip never shows.
		open := st.open
		st.open = func() bool { return !disabled() && open() }
	}
	m := newPopupMotion(cx, st.open, parts.Part{Class: t.StartingClass, Style: t.StartingStyle},
		parts.Part{Class: t.EndingClass, Style: t.EndingStyle})
	st.lifecycle(cx, m.shown.Get)
	// A hint is no popup Escape or a press outside reaches.
	st.aside = true
	state := st.share(cx, t.State, m.phase)
	group := tooltipGroupKey.Use(cx)
	delay := t.Delay
	if group != nil && group.delay != 0 {
		delay = group.delay
	}
	if delay == 0 {
		delay = 500 * time.Millisecond
	}
	place := t.Placement
	if place == core.PlaceDefault {
		place = core.PlaceTop
	}
	offset, margin := t.Offset, t.Margin
	if offset == 0 {
		offset = 4
	}
	if margin == 0 {
		margin = 4
	}
	if group != nil {
		// One of the group shows at a time.
		closeIt := new(func())
		*closeIt = func() { st.set(false, ReasonHover) }
		cx.Effect(func() {
			open := st.open()
			cx.Untrack(func() {
				switch {
				case open:
					if other := group.shown; other != nil && other != closeIt {
						(*other)()
					}
					group.shown, group.closed = closeIt, time.Time{}
				case group.shown == closeIt:
					group.shown, group.closed = nil, cx.Now()
				}
			})
		})
		cx.Cleanup(func() {
			if group.shown == closeIt {
				group.shown = nil
			}
		})
	}
	var stop func() bool
	hovered, onBubble, pressed := false, false, false
	focused := core.NewSignal(cx, false)
	cancel := func() {
		if stop != nil {
			stop()
			stop = nil
		}
	}
	cx.Cleanup(cancel)
	// leave closes it unless the keyboard's focus, a press or, for a
	// Hoverable tooltip, the pointer on the bubble holds it.
	leave := func(r Reason) {
		if focused.GetUntracked() || pressed {
			return
		}
		if t.Hoverable {
			stop = cx.AfterFunc(tooltipGrace, func() {
				stop = nil
				if !hovered && !onBubble {
					st.set(false, r)
				}
			})
			return
		}
		st.set(false, r)
	}
	// The pointer resting on the trigger asks to open, on desktops, and
	// leaving it to close; the keyboard's focus asks at once, in every
	// idiom, and its leaving to close, unless the pointer is still on it.
	change := func(c core.HintChange) {
		cancel()
		switch c {
		case core.HintHover:
			hovered = true
			if !disabled() && !focused.GetUntracked() && cx.Env().Desktop() {
				open := func() { stop = nil; st.set(true, ReasonHover) }
				if group != nil && group.warm(cx) {
					open()
					return
				}
				stop = cx.AfterFunc(delay, open)
			}
		case core.HintLeave:
			hovered = false
			leave(ReasonHover)
		case core.HintFocus:
			focused.Set(true)
			if !disabled() {
				st.set(true, ReasonFocus)
			}
		case core.HintBlur:
			focused.Set(false)
			if !hovered {
				leave(ReasonFocus)
			}
		}
	}
	if t.toggle != nil {
		*t.toggle = func() {
			cancel()
			pressed = !core.Untracked(cx, st.open)
			if !disabled() || !pressed {
				st.set(pressed, ReasonTriggerPress)
			}
		}
		cx.Effect(func() {
			if !st.open() {
				pressed = false
			}
		})
	}
	// An element's tooltip has no trigger of its own: Class and Style
	// style the popup, under PopupClass and PopupStyle.
	class, style, fn := parts.JoinClasses(t.Class, t.PopupClass), t.Style.Merge(t.PopupStyle), t.PopupStyleFunc
	if t.StyleFunc != nil {
		fn = func() core.Style {
			s := t.StyleFunc()
			if t.PopupStyleFunc != nil {
				s = s.Merge(t.PopupStyleFunc())
			}
			return s
		}
	}
	pointer := core.PointerEventsNone
	if t.Hoverable {
		pointer = core.PointerEventsAuto
	}
	bubble := m.overlay(core.Overlay{Placement: place, Align: t.Align, Offset: offset, Margin: margin, AlignOffset: t.AlignOffset,
		Children: t.Children, PointerEvents: pointer}, parts.Of(class, style, fn))
	target := t.Anchor
	if target == nil {
		target = func() *core.Ref { return anchor }
	}
	bubble = anchorOverlay(cx, bubble, st, state, anchoring{align: t.Align, arrow: t.ArrowRef, arrowPadding: t.ArrowPadding,
		rtl: core.Untracked(cx, cx.Env().RTL)}, target, t.OnPosition)
	bubble = popupPart{ref: t.PopupRef, hooks: t.PopupHooks, state: state,
		states: func() []string { return state.position.Get().states() }}.overlay(bubble, false)
	if t.Hoverable {
		bubble.OnMouseEnter = func(core.MouseEvent) {
			onBubble = true
			cancel()
		}
		bubble.OnMouseLeave = func(core.MouseEvent) {
			onBubble = false
			leave(ReasonHover)
		}
	}
	if t.toggle != nil {
		bubble.OnPressOutside = func(core.Point) {
			if pressed {
				pressed = false
				st.set(false, ReasonPressOutside)
			}
		}
	}
	// The closed bubble stays mounted, hidden, so its text describes the trigger. It waits in its starting part, as a newly mounted popup starts: showing it then changes its display alone, and its transition runs from the starting style rather than from the shown or ending one.
	look, phase := bubble.StyleFunc, bubble.ClassFunc
	bubble.StyleFunc = func() core.Style {
		s := look()
		if !m.shown.Get() {
			s = s.Merge(m.starting.Style)
			s.Display = core.DisplayNone
		}
		return s
	}
	bubble.ClassFunc = func() string {
		if !m.shown.Get() {
			return m.startingClass
		}
		return phase()
	}
	// A disabled tooltip never shows, so it describes nothing either: assistive technology hears what sighted users see.
	var shown core.Node = bubble
	if t.Disabled != nil {
		shown = core.Show{When: func() bool { return !disabled() }, Then: func(*core.Scope) core.Node { return bubble }}
	}
	return core.Group{
		shown,
		// Escape hides what the keyboard's focus or a press shows (WAI-ARIA's
		// tooltip pattern), while it shows.
		core.Show{When: func() bool { return st.open() && (focused.Get() || t.toggle != nil) }, Then: func(cx *core.Scope) core.Node {
			cx.OnKey("escape", func() {
				focused.Set(false)
				pressed = false
				st.set(false, ReasonCancel)
			})
			return nil
		}},
	}, change
}
