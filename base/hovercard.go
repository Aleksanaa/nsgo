package base

import (
	"math"
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// How long a HoverCard waits by default.
const (
	hoverOpenDelay  = 600 * time.Millisecond
	hoverCloseDelay = 300 * time.Millisecond
)

// HoverNever is a HoverCard's delay that never ends: it opens or closes
// only as the app or a press says.
const HoverNever time.Duration = math.MaxInt64

// HoverCard previews what its trigger points at. On desktops it opens once
// the pointer rested on the trigger for OpenDelay or the keyboard focus
// came to it, stays while the pointer or the focus is on the trigger or
// the card, and closes CloseDelay after both left; Escape and a press
// outside close it at once. On touch screens a press on the trigger opens
// and closes it and a press outside closes it. The card takes presses and
// looks like nothing.
type HoverCard struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Open         func() bool
	DefaultOpen  bool
	OnOpenChange func(open bool, reason Reason)
	OnOpen       func()
	OnClose      func()
	// OnCancel hears every attempt to close it by Escape or a press
	// outside, allowed or not, and MayClose, when set, may refuse one.
	OnCancel func(Reason)
	MayClose func(Reason) bool
	// State, when set, follows the card (PopupState).
	State *PopupState
	// KeepMounted makes the content on first opening and keeps it, with
	// its state, while the card is closed.
	KeepMounted bool
	// PopupRef, PopupHooks, PopupLabelledBy and PopupDescribedBy are the
	// card's view's, as Dialog's.
	PopupRef                          *core.Ref
	PopupHooks                        Hooks
	PopupLabelledBy, PopupDescribedBy []*core.Ref
	// InitialFocus, when set, returns what takes the focus as the card
	// opens, nil for nothing; without it the focus stays. FinalFocus is
	// Popover's.
	InitialFocus, FinalFocus func() *core.Ref
	// OpenDelay is how long the pointer rests or the focus stays before
	// the card opens, 600 ms when 0; CloseDelay how long both are away
	// before it closes, 300 ms when 0. HoverNever waits for good.
	OpenDelay, CloseDelay time.Duration

	// Anchor, OnPosition, Placement, Align, Offset, Margin, AlignOffset,
	// HoldToRoom, ArrowRef and ArrowPadding are Popover's: with Anchor
	// and no Trigger the app opens the card against its own view.
	Anchor                      func() *core.Ref
	OnPosition                  func(PopupPosition)
	Placement                   core.Placement
	Align                       core.Align
	Offset, Margin, AlignOffset core.Points
	HoldToRoom                  bool
	ArrowRef                    *core.Ref
	ArrowPadding                core.Points

	PopupClass     string
	PopupStyle     core.Style
	PopupStyleFunc func() core.Style
	// StartingStyle and EndingStyle are the popup's, as Popover's.
	StartingClass string
	StartingStyle core.Style
	EndingClass   string
	EndingStyle   core.Style
	// Trigger keeps its own role, presses and look.
	Trigger  core.Node
	Children []core.Node
	TestID   string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (h HoverCard) Render(cx *core.Scope) core.Node {
	st := newPopup(cx, h.Open, h.DefaultOpen, h.OnOpenChange, h.OnOpen, h.OnClose)
	st.onCancel, st.mayClose = h.OnCancel, h.MayClose
	m := newPopupMotion(cx, st.open, parts.Part{Class: h.StartingClass, Style: h.StartingStyle},
		parts.Part{Class: h.EndingClass, Style: h.EndingStyle})
	st.lifecycle(cx, m.shown.Get)
	state := st.share(cx, h.State, m.phase)
	panel := refOr(h.PopupRef)
	content := keepContent(cx, h.KeepMounted, state, h.Children)
	part := popupPart{ref: panel, hooks: h.PopupHooks, labelledBy: h.PopupLabelledBy, described: h.PopupDescribedBy, state: state,
		states: func() []string { return state.position.Get().states() }}
	focusIn(cx, m.shown.Get, panel, h.InitialFocus, false)
	intent := newHoverIntent(cx, st, h.OpenDelay, h.CloseDelay)
	// An attempt to close it at once, which MayClose may refuse.
	dismiss := func(r Reason) {
		intent.stop()
		st.cancel(r, false)
	}
	trigger := new(core.Ref)
	anchor := h.Anchor
	if anchor == nil {
		anchor = func() *core.Ref { return trigger }
	}
	st.focusBack(cx, func() *core.Ref { return core.Untracked(cx, anchor) }, panel, h.FinalFocus)
	desktop := core.Untracked(cx, cx.Env().Desktop)
	leaveBar(cx)
	place := anchoring{align: h.Align, arrow: h.ArrowRef, arrowPadding: h.ArrowPadding, rtl: core.Untracked(cx, cx.Env().RTL)}
	card := core.Show{When: m.shown.Get, Then: func(cx *core.Scope) core.Node {
		// The card leaves with the pointer on it: it hears no leave.
		cx.Cleanup(func() { intent.onPopup = false })
		o := m.overlay(core.Overlay{AnchorContent: h.Anchor == nil, Placement: h.Placement, Align: h.Align,
			Offset: h.Offset, Margin: h.Margin, AlignOffset: h.AlignOffset, HoldToRoom: h.HoldToRoom,
			OnPressOutside: func(core.Point) {
				if core.Untracked(cx, st.open) {
					dismiss(ReasonPressOutside)
				}
			},
			OnCancel: func() {
				if core.Untracked(cx, st.open) {
					dismiss(ReasonCancel)
				}
			},
		}, parts.Of(h.PopupClass, h.PopupStyle, h.PopupStyleFunc))
		o = anchorOverlay(cx, o, st, state, place, anchor, h.OnPosition)
		o.Children = content
		o = part.overlay(o, h.InitialFocus != nil)
		if desktop {
			o.OnMouseEnter = func(core.MouseEvent) { intent.enterPopup() }
			o.OnMouseLeave = func(core.MouseEvent) { intent.leavePopup() }
		}
		return o
	}}
	if h.Trigger == nil && h.Anchor != nil {
		// The app's view is the trigger, which opens it as it likes.
		return card
	}
	view := core.View{Ref: trigger, Children: []core.Node{h.Trigger}, NoFocus: true}
	root := core.View{TestID: h.TestID, OnLayout: h.OnLayout, Tooltip: h.Tooltip}
	if desktop {
		root.OnFocusIn, root.OnFocusOut = intent.focus, intent.blur
		view.OnMouseEnter = func(core.MouseEvent) { intent.enterTrigger() }
		view.OnMouseLeave = func(core.MouseEvent) { intent.leaveTrigger() }
	} else {
		// No pointer to rest: a press opens and closes it. A disclosure
		// there, it says whether its card is open.
		view.Expanded = st.open
		view.OnPress = func(core.PressEvent) {
			intent.stop()
			st.set(!core.Untracked(cx, st.open), ReasonTriggerPress)
		}
	}
	root.Children = []core.Node{view, card}
	return h.apply(h.Ref, root)
}

// anchorOverlay places o, an anchored popup's overlay, against what
// anchor returns, again as that changes, reports where it went to state
// and onPosition, and tries to close the popup as its anchor hides.
func anchorOverlay(cx *core.Scope, o core.Overlay, st *popup, state *PopupState, a anchoring, anchor func() *core.Ref, onPosition func(PopupPosition)) core.Overlay {
	o.AnchorFunc = anchor
	o.OnPosition = func(p core.OverlayPosition) {
		pos := a.position(p)
		state.position.Set(pos)
		if onPosition != nil {
			onPosition(pos)
		}
		if pos.AnchorHidden && core.Untracked(cx, st.open) {
			st.cancel(ReasonAnchorHidden, false)
		}
	}
	return o
}
