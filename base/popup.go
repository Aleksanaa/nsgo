package base

import (
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/base/internal/sheet"
	"github.com/nsgo-dev/nsgo/core"
)

// Popups (Popover, Tooltip, Menu, ContextMenu, Dialog, Sheet) share one
// contract, NSH's: Open makes them controlled and DefaultOpen starts them
// open otherwise; OnOpenChange reports each request that would change
// what is shown, with its reason, and a controlled popup shows what Open
// returns. OnOpen and OnClose follow it being shown and gone. OnCancel
// hears every attempt to close it (Escape or back, a press outside or on
// the backdrop, a sheet's swipe), and NoCloseOn... flags keep it open on that attempt.

// Reason is why a popup asks to open or close.
type Reason uint8

const (
	ReasonTriggerPress Reason = iota + 1
	ReasonPressOutside
	ReasonBackdropPress
	ReasonCancel
	ReasonSelect
	ReasonHover
	ReasonLongPress
	ReasonContextMenu
	// ReasonSwipe is a sheet swiped toward its edge, or in from the
	// window's edge (Sheet.EdgeSwipe): base.Sheet's, or an iOS dialog's.
	ReasonSwipe
	// ReasonFocus is a hover card's or a tooltip's trigger gaining or
	// losing the keyboard's focus.
	ReasonFocus
	// ReasonInputChange is typing in a combobox's input.
	ReasonInputChange
	// ReasonAnchorHidden is an anchored popup's anchor gone, out of the
	// window or scrolled out of sight.
	ReasonAnchorHidden
)

func (r Reason) String() string {
	return [...]string{"", "triggerPress", "pressOutside", "backdropPress", "cancel", "select",
		"hover", "longPress", "contextMenu", "swipe", "focus", "inputChange", "anchorHidden"}[r]
}

// popup is the open state of one popup.
type popup struct {
	open     func() bool
	own      *core.Signal[bool]
	onChange func(bool, Reason)
	onOpen   func()
	onClose  func()
	onCancel func(Reason)
	// mayClose, when set, may keep it open on an attempt to close it.
	mayClose func(Reason) bool
	// keepOn says which attempts its NoCloseOn... flags refuse, for
	// PopupState.Dismiss.
	keepOn func(Reason) bool
	// userClosed, for a controlled dialog, is set while the user closed
	// it and the app has not set Open false since.
	userClosed *core.Signal[bool]
	// asked is the reason of the last request, until it is answered.
	asked Reason
	// popupRef is the popup's view's, once focusBack watches it, and
	// heldFocus whether the focus was in it as a request closed it.
	popupRef  *core.Ref
	heldFocus bool
	// state is what it shows of itself, once shared, and aside keeps it
	// off its window's PopupStack, as a tooltip.
	state *PopupState
	aside bool
}

func newPopup(cx *core.Scope, open func() bool, def bool, onChange func(bool, Reason), onOpen, onClose func()) *popup {
	p := &popup{open: open, onChange: onChange, onOpen: onOpen, onClose: onClose}
	if open == nil {
		p.own = core.NewSignal(cx, def)
		p.open = p.own.Get
	}
	return p
}

// share makes given, or a new state when it is nil or follows another
// popup already, follow p in the phase phase says, and returns it.
func (p *popup) share(cx *core.Scope, given *PopupState, phase func() MotionPhase) *PopupState {
	st := given
	if st == nil || st.bound {
		st = NewPopupState(cx)
	}
	st.aside = p.aside
	p.state = st
	st.dismiss = func(r Reason) { p.cancel(r, p.keepOn != nil && p.keepOn(r)) }
	st.follow(cx, p.open, func(r Reason) { p.set(false, r) })
	cx.Effect(func() {
		ph := phase()
		cx.Untrack(func() { st.phase.Set(ph) })
	})
	return st
}

// phase is the motion's phase.
func (m *popupMotion) phase() MotionPhase {
	switch {
	case !m.shown.Get():
		return PhaseClosed
	case m.closing.Get():
		return PhaseEnding
	case !m.entered.Get():
		return PhaseStarting
	}
	return PhaseOpen
}

// popupPart is what the app adds to a popup's view: its ref, hooks,
// labels and description, with the part states of its state.
type popupPart struct {
	ref                   *core.Ref
	hooks                 Hooks
	labelledBy, described []*core.Ref
	state                 *PopupState
	// states are the component's own part states, if any.
	states func() []string
}

// partStates are the view's part states: the state's, the component's
// and the app's hooks'.
func (pp popupPart) partStates() func() core.PartStates {
	return func() core.PartStates {
		var data []string
		if pp.state != nil {
			data = pp.state.states()
		}
		if pp.states != nil {
			data = append(data, pp.states()...)
		}
		own := core.PartStates{Data: data}
		if pp.hooks.PartStates != nil {
			return parts.MergeStates(own, pp.hooks.PartStates())
		}
		return own
	}
}

// view gives v, the popup's view, the part's ref, hooks, labels and
// states; focusable makes it take the focus.
func (pp popupPart) view(v core.View, focusable bool) core.View {
	v.LabelledBy, v.DescribedBy = pp.labelledBy, pp.described
	if focusable {
		v.Focusable = func() bool { return true }
	}
	h := pp.hooks
	h.PartStates = pp.partStates()
	return h.apply(pp.ref, v)
}

// overlay gives o, the popup's overlay, what view gives a view.
func (pp popupPart) overlay(o core.Overlay, focusable bool) core.Overlay {
	v := pp.view(core.View{Ref: o.Ref, ClassFunc: o.ClassFunc, OnFocus: o.OnFocus, OnBlur: o.OnBlur, OnKeyDown: o.OnKeyDown}, focusable)
	o.Ref, o.ClassFunc, o.PartStates, o.OnFocus, o.OnBlur, o.OnKeyDown = v.Ref, v.ClassFunc, v.PartStates, v.OnFocus, v.OnBlur, v.OnKeyDown
	o.LabelledBy, o.DescribedBy, o.Focusable = v.LabelledBy, v.DescribedBy, v.Focusable
	return o
}

// focusIn moves the keyboard focus into the popup once there says it is
// in the tree on each opening: to what initial returns, nowhere when it
// returns nil, and to the popup itself without initial when def holds.
func focusIn(cx *core.Scope, there func() bool, popup *core.Ref, initial func() *core.Ref, def bool) {
	if initial == nil && !def {
		return
	}
	var was bool
	turn := 0
	cx.Effect(func() {
		is := there()
		if is == was {
			return
		}
		was = is
		turn++
		if !is {
			return
		}
		at := turn
		// After the commit that made the content, so its refs reach
		// their views.
		cx.Post(func() {
			if turn != at {
				return
			}
			target := popup
			if initial != nil {
				target = core.Untracked(cx, initial)
			}
			if target != nil {
				target.Focus()
			}
		})
	})
}

// keep holds content, made on first need, in a holder that keeps it with
// its state while the popup is closed, reading st as its popup's state;
// without keep it is made on each opening.
func keepContent(cx *core.Scope, keep bool, st *PopupState, children []core.Node) []core.Node {
	if !keep {
		return []core.Node{core.Func(func(cx *core.Scope) core.Node {
			popupStateKey.Provide(cx, st)
			return core.Group(children)
		})}
	}
	held := core.NewHolder(cx, func(cx *core.Scope) core.Node {
		popupStateKey.Provide(cx, st)
		return core.Group(children)
	})
	return []core.Node{held.Place()}
}

// lifecycle reports OnOpen and OnClose as there, tracked, turns: once a
// popup is all there and once it is all gone, a sheet after its motion.
// OnOpen comes after the commit that made the content, so the refs inside
// it reach their views and OnOpen's Focus moves the keyboard focus in; a
// popup gone before then reports neither.
func (p *popup) lifecycle(cx *core.Scope, there func() bool) {
	if p.onOpen == nil && p.onClose == nil {
		return
	}
	// opened is whether OnOpen was reported, turn the turn of each
	// opening, so a close reports OnClose only after it.
	var was, opened bool
	turn := 0
	cx.Effect(func() {
		is := there()
		if is == was {
			return
		}
		was = is
		turn++
		if is {
			at := turn
			cx.Post(func() {
				if turn != at {
					return
				}
				opened = true
				if p.onOpen != nil {
					p.onOpen()
				}
			})
			return
		}
		if opened {
			opened = false
			if p.onClose != nil {
				cx.Untrack(p.onClose)
			}
		}
	})
}

// set asks to open or close the popup for reason; a request matching
// what is shown reports nothing.
func (p *popup) set(open bool, r Reason) {
	p.request(open, r, nil)
}

// request is set running action, if any, once the popup is asked to change and before OnOpenChange hears it; a request matching what is shown runs nothing.
func (p *popup) request(open bool, r Reason, action func()) {
	if p.open() == open {
		return
	}
	p.asked = r
	if !open && p.popupRef != nil {
		// Before the popup can go with the focus in it.
		p.heldFocus = p.popupRef.HoldsFocus()
	}
	if p.state != nil {
		p.state.reason.Set(r)
	}
	if p.own != nil {
		p.own.Set(open)
	}
	if p.userClosed != nil && !open {
		p.userClosed.Set(true)
	}
	if action != nil {
		action()
	}
	if p.onChange != nil {
		p.onChange(open, r)
	}
}

// focusBack gives the keyboard focus inside the popup back as the
// popup starts to close, not once it is gone, so a key pressed while it
// goes is the trigger's: Return opens it again. It goes to what final
// returns, nowhere when that returns nil, and without final to what back
// returns. A press outside leaves the focus where it went.
func (p *popup) focusBack(cx *core.Scope, back func() *core.Ref, popup *core.Ref, final func() *core.Ref) {
	p.popupRef = popup
	var was bool
	cx.Effect(func() {
		is := p.open()
		held := p.heldFocus || popup.HoldsFocus()
		p.heldFocus = false
		if was && !is {
			if p.asked != ReasonPressOutside && held {
				cx.Untrack(func() {
					target := back
					if final != nil {
						target = final
					}
					if r := target(); r != nil {
						r.Focus()
					}
				})
			}
		}
		was, p.asked = is, 0
	})
}

// focusedBefore returns what held the focus as the popup last opened.
func (p *popup) focusedBefore(cx *core.Scope) func() *core.Ref {
	var held *core.Ref
	var was bool
	cx.Effect(func() {
		is := p.open()
		if is && !was {
			held = core.FocusedRef(cx)
		}
		was = is
	})
	return func() *core.Ref { return held }
}

// cancel reports an attempt to close the popup for r, which closes it
// unless keep holds or MayClose refuses.
func (p *popup) cancel(r Reason, keep bool) {
	if p.onCancel != nil {
		p.onCancel(r)
	}
	if keep || p.mayClose != nil && !p.mayClose(r) {
		return
	}
	p.set(false, r)
}

// confirm is what Return does on a dialog or sheet whose default action is action: run it and ask to close with ReasonSelect. It is nil for no action.
func (p *popup) confirm(action func()) func() {
	if action == nil {
		return nil
	}
	return func() {
		p.request(false, ReasonSelect, action)
	}
}

// popupMotion keeps an overlay popup (Popover, Tooltip, a menu's on
// desktops) in the tree while it comes in and goes, as Base UI's data-starting-style and
// data-ending-style do and as a Toast's phases: the popup takes its
// starting part in its first frame, so a transition in its style runs
// its entry from there, and its ending part as it closes, leaving the
// tree once that part's transition is over. Without an ending part, or
// while the user asks for less motion, it comes and goes at once.
type popupMotion struct {
	starting, ending part
	// shown: in the tree, while open and while it goes.
	shown *core.Signal[bool]
	// entered: past its first frame.
	entered *core.Signal[bool]
	// closing: it goes, and leaves once its transition ends.
	closing                    *core.Signal[bool]
	startingClass, endingClass string
}

// newPopupMotion returns the motion of a popup following open.
func newPopupMotion(cx *core.Scope, open func() bool, starting, ending part) *popupMotion {
	return newMotion(cx, open, false, starting, ending)
}

// newMotion returns the motion of what follows open: settled, shown and
// past its first frame, when settled is set and open holds already, as a
// panel open from the start comes in with no entry.
func newMotion(cx *core.Scope, open func() bool, settled bool, starting, ending part) *popupMotion {
	there := settled && core.Untracked(cx, open)
	m := &popupMotion{starting: starting, ending: ending,
		shown: core.NewSignal(cx, there), entered: core.NewSignal(cx, there), closing: core.NewSignal(cx, false),
		startingClass: parts.Important(starting.Class), endingClass: parts.Important(ending.Class)}
	cx.Effect(func() {
		o := open()
		cx.Untrack(func() { m.follow(cx, o) })
	})
	return m
}

func (m *popupMotion) follow(cx *core.Scope, open bool) {
	still := core.Untracked(cx, cx.Env().ReduceMotion)
	if open {
		// Opened again on its way out: back from where it is.
		m.closing.Set(false)
		if m.shown.GetUntracked() {
			return
		}
		m.entered.Set(still || !m.starting.Set())
		m.shown.Set(true)
		if !m.entered.GetUntracked() {
			// Past its first frame: the next display frame, or a frame's
			// time where none comes, whichever is first.
			enter := func() { m.entered.Set(true) }
			cx.RequestAnimationFrame(func(time.Time) { enter() })
			cx.AfterFunc(parts.FirstFrame, enter)
		}
		return
	}
	if !m.shown.GetUntracked() || m.closing.GetUntracked() {
		return
	}
	if still || !m.ending.Set() {
		m.shown.Set(false)
		return
	}
	m.closing.Set(true)
}

// transitionEnd is the popup's OnTransitionEnd: a closing popup leaves.
func (m *popupMotion) transitionEnd() {
	if m.closing.GetUntracked() {
		m.closing.Set(false)
		m.shown.Set(false)
	}
}

// class is the phase's class, after and over the popup's own.
func (m *popupMotion) class() string { return m.classed(m.startingClass, m.endingClass) }

// classed is starting or ending, by phase.
func (m *popupMotion) classed(starting, ending string) string {
	switch {
	case m.closing.Get():
		return ending
	case !m.entered.Get():
		return starting
	}
	return ""
}

// style merges the phase's style over fn's.
func (m *popupMotion) style(fn func() core.Style) func() core.Style {
	return m.styled(fn, m.starting.Style, m.ending.Style)
}

// styled merges starting or ending, by phase, over fn's style.
func (m *popupMotion) styled(fn func() core.Style, starting, ending core.Style) func() core.Style {
	return func() core.Style {
		var s core.Style
		if fn != nil {
			s = fn()
		}
		switch {
		case m.closing.Get():
			s = s.Merge(ending)
		case !m.entered.Get():
			s = s.Merge(starting)
		}
		return s
	}
}

// overlay gives o the motion's phases and the popup's part.
func (m *popupMotion) overlay(o core.Overlay, popup part) core.Overlay {
	o.Class, o.ClassFunc, o.Style, o.StyleFunc = popup.Class, m.class, popup.Style, m.style(popup.Fn)
	o.OnTransitionEnd = m.transitionEnd
	return o
}

// part is the class and styles the app gives one of a component's parts.
type part = parts.Part

// modalLayer shows m, holding the backdrop, the popup with content and
// what d lays out around it, while the motion keeps the popup in the
// tree.
func modalLayer(st *popup, motion *popupMotion, m core.Modal, d Dialog, part popupPart, content []core.Node) core.Node {
	backdrop, popup := parts.Of(d.BackdropClass, d.BackdropStyle, d.BackdropStyleFunc), parts.Of(d.PopupClass, d.PopupStyle, d.PopupStyleFunc)
	return core.Show{When: motion.shown.Get, Then: func(cx *core.Scope) core.Node {
		var nodes []core.Node
		if backdrop.Set() {
			startingClass, endingClass := parts.Important(d.BackdropStartingClass), parts.Important(d.BackdropEndingClass)
			nodes = append(nodes, core.View{Class: backdrop.Class, Style: parts.Fill.Merge(backdrop.Style),
				ClassFunc: func() string { return motion.classed(startingClass, endingClass) },
				StyleFunc: motion.styled(backdrop.Fn, d.BackdropStartingStyle, d.BackdropEndingStyle),
				OnPress:   func(core.PressEvent) { st.cancel(ReasonBackdropPress, d.NoCloseOnBackdropPress) }, NoFocus: true,
				TestID: d.BackdropTestID})
		}
		nodes = append(nodes, d.Before...)
		// Its blank space takes presses, which would reach the backdrop.
		role := d.Role
		if role == core.RoleNone {
			role = core.RoleDialog
		}
		nodes = append(nodes, part.view(core.View{Class: popup.Class, ClassFunc: motion.class, Style: popup.Style, StyleFunc: motion.style(popup.Fn), Role: role,
			OnPress: func(core.PressEvent) {}, NoFocus: true,
			OnTransitionEnd: motion.transitionEnd, Label: d.Label, LabelFunc: d.LabelFunc, AccessibilityDescription: d.AccessibilityDescription,
			AccessibilityDescriptionFunc: d.AccessibilityDescriptionFunc, TestID: d.TestID, Children: content}, d.InitialFocus != nil))
		nodes = append(nodes, d.After...)
		// What is going takes no more presses.
		nodes = append(nodes, core.Show{When: motion.closing.Get, Then: func(*core.Scope) core.Node {
			return core.View{Style: parts.Fill, OnPress: func(core.PressEvent) {}, NoFocus: true}
		}})
		m.Children = nodes
		// This owner shows only the modal, so its binding rests while another modal covers it (core.Scope.OnKey).
		if confirm := st.confirm(d.OnConfirm); confirm != nil {
			cx.OnKey("enter", confirm)
		}
		m.OnRequestClose = func(reason string) {
			if reason == "swipe" {
				// An iOS sheet's swipe; NoCloseOnSwipe kept it on screen.
				st.cancel(ReasonSwipe, m.NoCloseOnSwipe)
				return
			}
			st.cancel(ReasonCancel, d.NoCloseOnEscape)
		}
		return m
	}}
}

// dropdownFrame is where a dropdown goes and the parts of its frame:
// Select's, Combobox's and DatePicker's.
type dropdownFrame struct {
	placement       core.Placement
	align           core.Align
	offset, margin  core.Points
	popup, backdrop part
	presentation    Presentation
}

// dropdownCover is a view inside a dropdown laid over its trigger, a
// select's selected item.
type dropdownCover struct {
	view  *core.Ref
	shown *core.Signal[bool]
}

func newDropdownCover(cx *core.Scope) *dropdownCover {
	return &dropdownCover{view: new(core.Ref), shown: core.NewSignal(cx, false)}
}

// dropdown is what is open under a Select, a Combobox or a DatePicker: a
// popup at anchor, as wide as width says (the trigger's once laid out, -1
// before), at least that wide when fit, never past the room on its side;
// or, presented so, a sheet at the bottom over a backdrop.
type dropdown struct {
	anchor *core.Ref
	// onContent places it against what anchor holds, a trigger's element.
	onContent bool
	width     *core.Signal[core.Points]
	fit       bool
	cover     *dropdownCover
	frame     dropdownFrame
	open      func() bool
	// dismiss hears the user try to close it, and shown it being all there
	// and all gone.
	dismiss func(Reason)
	shown   func(bool)
	// content makes what it holds, for a sheet when true.
	content func(sheet bool) []core.Node
	// ref is the popup's view's, and keepMounted keeps the content, with
	// its state, from its first opening on.
	ref         *core.Ref
	keepMounted bool
	// onPosition hears where the popup went.
	onPosition func(SelectPosition)
}

// node is the dropdown.
func (d dropdown) node(cx *core.Scope) core.Node {
	onSheet := d.frame.presentation == PresentSheet
	leaveBar(cx)
	if d.keepMounted {
		content := d.content
		held := core.NewHolder(cx, func(cx *core.Scope) core.Node {
			onSheetKey.Provide(cx, onSheet)
			return core.Group(content(onSheet))
		})
		d.content = func(bool) []core.Node { return []core.Node{held.Place()} }
	}
	report := func(there func() bool) {
		var was bool
		cx.Effect(func() {
			is := there()
			if is != was {
				was = is
				cx.Untrack(func() { d.shown(is) })
			}
		})
	}
	if onSheet {
		m := sheet.NewMotion(cx, d.open, core.PlaceBottom)
		report(m.There)
		env := cx.Env()
		panel := d.frame.popup
		place := func() core.Style {
			s := core.Style{MaxHeight: core.Pt(env.Window().Height - env.SafeArea().Top)}.Merge(panel.Style)
			if panel.Fn != nil {
				s = s.Merge(panel.Fn())
			}
			return s
		}
		return sheet.Layer{Motion: m, Side: core.PlaceBottom, Backdrop: d.frame.backdrop,
			BackdropPress: func() { d.dismiss(ReasonBackdropPress) }, Cancel: func() { d.dismiss(ReasonCancel) },
			Panel: parts.Part{Class: panel.Class, Fn: place}, Content: d.lazyContent(true)}.Node()
	}
	// As wide as the trigger shows as it opens.
	cx.Effect(func() {
		if d.open() {
			cx.Untrack(d.measure)
		}
	})
	// It waits for the trigger's first layout, to be placed against it.
	there := func() bool { return d.open() && d.width.Get() >= 0 }
	report(there)
	return core.Show{When: there, Then: func(cx *core.Scope) core.Node {
		// Each opening lays its own cover view out again.
		if d.cover != nil {
			d.cover.shown.Set(false)
		}
		room := core.NewSignal(cx, core.Points(-1))
		env := cx.Env()
		size := func() core.Style {
			w := core.Pt(max(d.width.Get(), 0))
			height := room.Get()
			if height < 0 {
				// Until the core says where it went the window bounds it,
				// so the first layout gives the rows a viewport already.
				height = env.Window().Height
			}
			s := core.Style{MaxHeight: core.Pt(height)}
			if d.fit {
				s.MinWidth = w
			} else {
				s.Width = w
			}
			return s
		}
		popup := d.frame.popup
		o := core.Overlay{Ref: d.ref, Anchor: d.anchor, AnchorContent: d.onContent, Placement: d.frame.placement, Align: d.frame.align, Offset: d.frame.offset, Margin: d.frame.margin,
			Class: popup.Class, Children: d.lazyContent(false),
			StyleFunc: func() core.Style {
				s := size().Merge(popup.Style)
				if popup.Fn != nil {
					s = s.Merge(popup.Fn())
				}
				return s
			},
			OnPosition: func(p core.OverlayPosition) {
				room.Set(p.Available.Height)
				if d.onPosition != nil {
					d.onPosition(d.position(p))
				}
			},
			OnPressOutside: func(core.Point) { d.dismiss(ReasonPressOutside) },
			OnCancel:       func() { d.dismiss(ReasonCancel) }}
		if d.cover != nil {
			o.Cover, o.CoverShown = d.cover.view, d.cover.shown.Get
		}
		return o
	}}
}

// position is where the popup went, p, with the side and the alignment
// it took against its anchor.
func (d dropdown) position(p core.OverlayPosition) SelectPosition {
	out := SelectPosition{Placement: p.Placement, Align: d.frame.align, Available: p.Available, Popup: p.Bounds.Size}
	a, ok := d.anchor.Bounds()
	if d.onContent {
		a, ok = d.anchor.ContentBounds()
	}
	if !ok {
		return out
	}
	out.Anchor = a.Size
	if d.cover != nil && d.cover.shown.GetUntracked() {
		// Its selected row over the trigger.
		out.Align = core.AlignCenter
		return out
	}
	start, end, length := a.Origin.X, a.Origin.X+a.Size.Width, p.Bounds.Size.Width
	at := p.Bounds.Origin.X
	if p.Placement == core.PlaceLeft || p.Placement == core.PlaceRight {
		start, end, length, at = a.Origin.Y, a.Origin.Y+a.Size.Height, p.Bounds.Size.Height, p.Bounds.Origin.Y
	}
	near := func(x, y core.Points) bool { return x-y < 0.5 && y-x < 0.5 }
	switch {
	case near(at, start):
		out.Align = core.AlignStart
	case near(at+length, end):
		out.Align = core.AlignEnd
	case near(at+length/2, (start+end)/2):
		out.Align = core.AlignCenter
	}
	return out
}

// measure takes the trigger's width.
func (d dropdown) measure() {
	if !d.onContent {
		return
	}
	if b, ok := d.anchor.ContentBounds(); ok {
		d.width.Set(b.Size.Width)
	}
}

// lazyContent makes the content as the popup or the sheet shows it, each
// opening anew unless it is kept mounted.
func (d dropdown) lazyContent(onSheet bool) []core.Node {
	if d.keepMounted {
		return d.content(onSheet)
	}
	return []core.Node{core.Func(func(cx *core.Scope) core.Node {
		onSheetKey.Provide(cx, onSheet)
		return core.Group(d.content(onSheet))
	})}
}
