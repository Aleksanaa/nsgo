package base

import (
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// Popover shows content beside its trigger: pressing the trigger opens
// it, pressing outside or Escape closes it. On desktops a press outside
// goes on to what is under the pointer; on touch screens a transparent
// backdrop takes it, so it only closes the popover.
type Popover struct {
	// Ref is its root view's, as a core.View's.
	Ref *core.Ref
	Hooks
	Open         func() bool
	DefaultOpen  bool
	OnOpenChange func(open bool, reason Reason)
	OnOpen       func()
	OnClose      func()
	// OnCancel hears every attempt to close it and why, allowed or not.
	OnCancel func(Reason)
	// MayClose, when set, is asked before Escape or a press outside closes
	// it; false keeps it open.
	MayClose func(Reason) bool
	// Disabled stops the trigger's presses, and the pointer resting on it
	// with OpenOnHover, and is reported to assistive technology, as a
	// Button's; its Tooltip still shows, and the app can still open it.
	Disabled func() bool
	// OnPress, when set, hears a press on the trigger that would open the
	// popover, before it opens, and keeps it closed by returning false: a
	// trigger that runs its action at once in some states and asks first
	// in others.
	OnPress func() bool
	// State, when set, follows the popover (PopupState).
	State *PopupState
	// KeepMounted makes the content on first opening and keeps it, with
	// its state, while the popover is closed.
	KeepMounted bool
	// PopupRef, PopupHooks, PopupLabelledBy and PopupDescribedBy are the
	// popup's view's, as Dialog's.
	PopupRef                          *core.Ref
	PopupHooks                        Hooks
	PopupLabelledBy, PopupDescribedBy []*core.Ref
	// InitialFocus, when set, returns what takes the focus as the popover
	// opens, the popup itself among them, or nil for nothing; without it
	// the focus stays. FinalFocus, when set, returns what takes it back as
	// the popover closes, nil for nothing; without it the trigger does.
	InitialFocus, FinalFocus func() *core.Ref
	// Anchor, when set, is what the popup is placed against, again as
	// what it returns changes, instead of the trigger: with no Trigger
	// the popover renders none, and the app opens it from views of its
	// own, several sharing one popover.
	Anchor func() *core.Ref
	// OnPosition reports where the popup went, again as it moves (also
	// State's Position): the other side of Placement when only that one
	// had room, its alignment, the arrow's offset and the room on that
	// side. The popup shows side-* and align-* states.
	OnPosition func(PopupPosition)

	Placement core.Placement
	Align     core.Align
	// Offset is the gap to the anchor, Margin keeps the popup off the
	// window's edges, and AlignOffset moves it along the anchor's side.
	Offset, Margin, AlignOffset core.Points
	// HoldToRoom keeps the popup no taller than the room on its side,
	// what it holds scrolling past that.
	HoldToRoom bool
	// ArrowRef is the arrow's view inside the popup, whose offset along
	// the side Position reports, kept ArrowPadding off the corners.
	ArrowRef     *core.Ref
	ArrowPadding core.Points
	// OpenOnHover opens it on desktops as a HoverCard does, once the
	// pointer rested on the trigger for OpenDelay, and keeps it while the
	// pointer is on the trigger or the popup, closing it CloseDelay after
	// it left both; a press still opens and closes it.
	OpenOnHover           bool
	OpenDelay, CloseDelay time.Duration
	NoCloseOnEscape       bool
	NoCloseOnPressOutside bool

	Class          string // the trigger's
	Style          core.Style
	StyleFunc      func() core.Style
	PopupClass     string
	PopupStyle     core.Style
	PopupStyleFunc func() core.Style
	// StartingStyle styles the popup in its first frame and EndingStyle
	// as it goes (popupMotion); they merge over PopupStyle, and their
	// classes are important.
	StartingClass string
	StartingStyle core.Style
	EndingClass   string
	EndingStyle   core.Style
	Trigger       core.Node
	Children      []core.Node
	Label         string
	LabelFunc     func() string
	TestID        string
	// OnLayout and Tooltip are its view's, as a core.View's.
	OnLayout func(core.Bounds)
	Tooltip  core.Node
}

// Render implements core.Node.
func (p Popover) Render(cx *core.Scope) core.Node {
	st := newPopup(cx, p.Open, p.DefaultOpen, p.OnOpenChange, p.OnOpen, p.OnClose)
	st.onCancel, st.mayClose = p.OnCancel, p.MayClose
	st.keepOn = func(r Reason) bool {
		switch r {
		case ReasonCancel:
			return p.NoCloseOnEscape
		case ReasonPressOutside:
			return p.NoCloseOnPressOutside
		}
		return false
	}
	m := newPopupMotion(cx, st.open, parts.Part{Class: p.StartingClass, Style: p.StartingStyle},
		parts.Part{Class: p.EndingClass, Style: p.EndingStyle})
	st.lifecycle(cx, m.shown.Get)
	state := st.share(cx, p.State, m.phase)
	trigger, panel := refOr(p.Ref), refOr(p.PopupRef)
	anchor := p.Anchor
	if anchor == nil {
		anchor = func() *core.Ref { return trigger }
	}
	desktop := core.Untracked(cx, cx.Env().Desktop)
	var intent *hoverIntent
	if p.OpenOnHover && desktop {
		intent = newHoverIntent(cx, st, p.OpenDelay, p.CloseDelay)
	}
	// Opened by the pointer resting, it leaves the focus where it is.
	focusIn(cx, func() bool { return m.shown.Get() && state.reason.Get() != ReasonHover }, panel, p.InitialFocus, false)
	st.focusBack(cx, func() *core.Ref { return core.Untracked(cx, anchor) }, panel, p.FinalFocus)
	outside := func() { st.cancel(ReasonPressOutside, p.NoCloseOnPressOutside) }
	content := keepContent(cx, p.KeepMounted, state, p.Children)
	part := popupPart{ref: panel, hooks: p.PopupHooks, labelledBy: p.PopupLabelledBy, described: p.PopupDescribedBy, state: state,
		states: func() []string { return state.position.Get().states() }}
	place := anchoring{align: p.Align, arrow: p.ArrowRef, arrowPadding: p.ArrowPadding, rtl: core.Untracked(cx, cx.Env().RTL)}
	around := popupBar(cx)
	popover := core.Show{When: m.shown.Get, Then: func(cx *core.Scope) core.Node {
		if intent != nil {
			cx.Cleanup(func() { intent.onPopup = false })
		}
		popup := m.overlay(core.Overlay{
			AnchorContent: p.Anchor == nil, Placement: p.Placement, Align: p.Align, Offset: p.Offset, Margin: p.Margin,
			AlignOffset: p.AlignOffset, HoldToRoom: p.HoldToRoom,
			Children: content, Role: core.RoleDialog, Ref: panel,
			OnCancel: func() { st.cancel(ReasonCancel, p.NoCloseOnEscape) },
		}, parts.Of(p.PopupClass, p.PopupStyle, p.PopupStyleFunc))
		popup = part.overlay(anchorOverlay(cx, popup, st, state, place, anchor, p.OnPosition), p.InitialFocus != nil)
		if intent != nil {
			popup.OnMouseEnter = func(core.MouseEvent) { intent.enterPopup() }
			popup.OnMouseLeave = func(core.MouseEvent) { intent.leavePopup() }
		}
		if desktop {
			popup.OnPressOutside = func(core.Point) { outside() }
			return popup
		}
		// The backdrop leaves as the popover closes, so a press goes
		// on while it goes.
		return core.Group{core.Show{When: st.open, Then: func(*core.Scope) core.Node { return touchBackdrop(outside) }}, popup}
	}}
	if p.Trigger == nil && p.Anchor != nil {
		return popover
	}
	view := core.View{Ref: trigger, Class: p.Class, Style: p.Style, StyleFunc: p.StyleFunc, Label: p.Label, LabelFunc: p.LabelFunc, TestID: p.TestID, OnLayout: p.OnLayout, Tooltip: p.Tooltip, Role: core.RoleButton,
		Expanded: st.open, ShowsExpanded: true, Disabled: p.Disabled,
		OnPress: func(core.PressEvent) {
			if p.OnPress != nil && !core.Untracked(cx, st.open) && !p.OnPress() {
				return
			}
			if intent != nil {
				intent.press()
				return
			}
			st.set(!st.open(), ReasonTriggerPress)
		},
		Children: []core.Node{p.Trigger}}
	if intent != nil {
		view.OnMouseEnter = func(core.MouseEvent) {
			if p.Disabled == nil || !p.Disabled() {
				intent.enterTrigger()
			}
		}
		view.OnMouseLeave = func(core.MouseEvent) { intent.leaveTrigger() }
	}
	return core.Group{barTrigger(cx, around, p.apply(trigger, view)), popover}
}

// touchBackdrop is a transparent layer over the root view that takes a
// press outside a popup on a touch screen, so it goes no further.
func touchBackdrop(press func()) core.Node {
	return core.Overlay{Style: parts.Cover, Children: []core.Node{
		core.View{Style: parts.Fill, NoFocus: true, OnPress: func(core.PressEvent) { press() }}}}
}
