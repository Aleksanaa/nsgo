package base

import (
	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// Dialog is a layer over the app: an optional backdrop and a popup
// centered on it, modal unless Modality or ModalWhen says otherwise.
type Dialog struct {
	Open         func() bool
	DefaultOpen  bool
	OnOpenChange func(open bool, reason Reason)
	OnOpen       func()
	OnClose      func()
	// OnCancel hears every attempt to close it and why, allowed or not.
	OnCancel func(Reason)
	// MayClose, when set, is asked before Escape or back, a backdrop
	// press, a press outside or a swipe closes it; false keeps it open.
	MayClose func(Reason) bool
	// State, when set, follows the dialog (PopupState).
	State *PopupState
	// KeepMounted makes the content on first opening and keeps it, with
	// its state, while the dialog is closed.
	KeepMounted bool
	// Modality is how much of the app the open dialog holds: all of it
	// by default. ModalWhen, when set, makes a DialogModal dialog modal
	// only while it holds, nothing covering the page and the backdrop
	// hidden otherwise, as a drawer resting below a snap point.
	Modality  DialogModality
	ModalWhen func() bool
	// CloseOnPressOutside closes a dialog that is not modal on a press
	// outside its popup.
	CloseOnPressOutside bool
	// PopupRef, PopupHooks, PopupLabelledBy and PopupDescribedBy are the
	// popup's view's; it shows nested and nested-open as it holds open
	// popups or is one's.
	PopupRef                          *core.Ref
	PopupHooks                        Hooks
	PopupLabelledBy, PopupDescribedBy []*core.Ref
	// InitialFocus, when set, returns what takes the focus as the dialog
	// opens, PopupRef's popup itself among them, or nil for nothing;
	// without it the focus stays, or with DialogTrapFocus goes to the
	// popup. FinalFocus, when set, returns what takes it back as the
	// dialog closes, nil for nothing; without it what held it before the
	// dialog opened does.
	InitialFocus, FinalFocus func() *core.Ref
	// OnConfirm, when set, is the default action: Return runs it while the dialog is the topmost modal, then asks to close with ReasonSelect, once however often Return is pressed as it goes. A focused button, menu row or text input inside keeps Return for itself (core.KeyAuto). Without it Return does what it did.
	OnConfirm func()

	Animation core.ModalAnimation
	// TransitionShader, when set, is how the dialog comes and goes
	// instead of Animation, where the platform draws it.
	TransitionShader       *core.TransitionShader
	NoCloseOnEscape        bool
	NoCloseOnBackdropPress bool
	// Presentation and NoCloseOnSwipe are iOS's, IOS and Android hold the
	// props only one of them has, and StatusBar is set over the app's
	// while the dialog is open, as core.Modal's are.
	Presentation   core.ModalPresentation
	NoCloseOnSwipe bool
	IOS            core.IOSModalProps
	Android        core.AndroidModalProps
	StatusBar      core.StatusBarSetting
	StatusBarFunc  func() core.StatusBarSetting
	// BackdropClass, BackdropStyle or BackdropStyleFunc, when set, draws a
	// backdrop whose press asks to close; BackdropTestID names it.
	BackdropClass     string
	BackdropStyle     core.Style
	BackdropStyleFunc func() core.Style
	BackdropTestID    string
	PopupClass        string
	PopupStyle        core.Style
	PopupStyleFunc    func() core.Style
	// StartingStyle styles the popup in its first frame and EndingStyle as
	// it goes (popupMotion), as Popover's, so a Transition in its style
	// comes in and goes in the tree, with the modal held until it went;
	// BackdropStartingStyle and BackdropEndingStyle style the backdrop in
	// those phases. Without them Animation is the platform's entrance.
	StartingClass         string
	StartingStyle         core.Style
	EndingClass           string
	EndingStyle           core.Style
	BackdropStartingClass string
	BackdropStartingStyle core.Style
	BackdropEndingClass   string
	BackdropEndingStyle   core.Style
	// Before and After are laid out in the layer around the popup, such
	// as spacers that place it off center, while it is modal.
	Before, After []core.Node
	// LayerClass and LayerStyle style the layer that holds the backdrop
	// and the popup, over its default, which centers the popup, while it
	// is modal; otherwise the popup is centered where its insets leave it.
	LayerClass string
	LayerStyle core.Style
	Children   []core.Node
	// Label names the dialog for screen readers, which announce it with
	// its role as it opens, a dialog or with Role an alert dialog, and
	// AccessibilityDescription after it, as a confirmation's message.
	Label                        string
	LabelFunc                    func() string
	Role                         core.Role
	AccessibilityDescription     string
	AccessibilityDescriptionFunc func() string
	TestID                       string
}

// DialogModality is how much of the app an open Dialog holds.
type DialogModality uint8

const (
	// DialogModal covers the app, which takes neither presses nor keys
	// nor the focus until the dialog closes.
	DialogModal DialogModality = iota
	// DialogTrapFocus keeps the focus inside the popup, the app usable
	// with the pointer underneath.
	DialogTrapFocus
	// DialogNonModal leaves the focus and the app free.
	DialogNonModal
)

// Render implements core.Node.
func (d Dialog) Render(cx *core.Scope) core.Node {
	st := newPopup(cx, d.Open, d.DefaultOpen, d.OnOpenChange, d.OnOpen, d.OnClose)
	st.onCancel, st.mayClose = d.OnCancel, d.MayClose
	st.keepOn = func(r Reason) bool {
		switch r {
		case ReasonCancel:
			return d.NoCloseOnEscape
		case ReasonBackdropPress:
			return d.NoCloseOnBackdropPress
		case ReasonSwipe:
			return d.NoCloseOnSwipe
		case ReasonPressOutside:
			return !d.CloseOnPressOutside
		}
		return false
	}
	// Moving between modal and not, as ModalWhen says, reports nothing.
	var reported bool
	if d.ModalWhen != nil && (d.OnOpen != nil || d.OnClose != nil) {
		st.onOpen = func() {
			if !reported {
				reported = true
				if d.OnOpen != nil {
					d.OnOpen()
				}
			}
		}
		st.onClose = func() {
			if reported && !core.Untracked(cx, st.open) {
				reported = false
				if d.OnClose != nil {
					d.OnClose()
				}
			}
		}
	}
	if d.Open != nil {
		// Closed by the user, it stays closed while Open stays true, until
		// the app sets it false and true again.
		st.userClosed = core.NewSignal(cx, false)
		cx.Effect(func() {
			if !d.Open() {
				st.userClosed.Set(false)
			}
		})
		st.open = func() bool { return d.Open() && !st.userClosed.Get() }
	}
	motion := newPopupMotion(cx, st.open, parts.Part{Class: d.StartingClass, Style: d.StartingStyle},
		parts.Part{Class: d.EndingClass, Style: d.EndingStyle})
	state := st.share(cx, d.State, motion.phase)
	popupRef := refOr(d.PopupRef)
	focusIn(cx, motion.shown.Get, popupRef, d.InitialFocus, d.Modality == DialogTrapFocus)
	st.focusBack(cx, st.focusedBefore(cx), popupRef, d.FinalFocus)
	content := keepContent(cx, d.KeepMounted || d.ModalWhen != nil, state, d.Children)
	part := popupPart{ref: popupRef, hooks: d.PopupHooks, labelledBy: d.PopupLabelledBy, described: d.PopupDescribedBy, state: state}
	modal := func() bool { return d.Modality == DialogModal && (d.ModalWhen == nil || d.ModalWhen()) }
	if d.Modality == DialogModal && d.ModalWhen == nil {
		return d.modal(cx, st, motion, part, content)
	}
	return core.Show{When: modal, Then: func(cx *core.Scope) core.Node {
		return d.modal(cx, st, motion, part, content)
	}, Else: func(cx *core.Scope) core.Node {
		return d.free(cx, st, motion, part, content)
	}}
}

// modal is the dialog while it is modal: a core.Modal over the app.
func (d Dialog) modal(cx *core.Scope, st *popup, motion *popupMotion, part popupPart, content []core.Node) core.Node {
	// OnOpen and OnClose follow the platform's presentation and dismissal reports (EventModalShown, EventModalDismissed); the core reports a removed modal dismissed itself when the platform's report does not come (core.Modal.OnDismissed). A motion in the tree holds the modal until its ending transition finishes.
	disposed := false
	cx.Cleanup(func() { disposed = true })
	report := func(fn func()) func() {
		if fn == nil {
			return nil
		}
		return func() {
			if !disposed {
				cx.Untrack(fn)
			}
		}
	}
	m := core.Modal{Animation: d.Animation, TransitionShader: d.TransitionShader, Presentation: d.Presentation, NoCloseOnSwipe: d.NoCloseOnSwipe,
		NoCloseOnEscape: d.NoCloseOnEscape, NoCloseOnBackdropPress: d.NoCloseOnBackdropPress,
		IOS: d.IOS, Android: d.Android, StatusBar: d.StatusBar, StatusBarFunc: d.StatusBarFunc, Class: d.LayerClass,
		OnShown: report(st.onOpen), OnDismissed: report(st.onClose),
		Style: core.Style{JustifyContent: core.JustifyCenter, AlignItems: core.AlignCenter}.Merge(d.LayerStyle)}
	return modalLayer(st, motion, m, d, part, content)
}

// free is the dialog while it is not modal: its popup over the app,
// which stays usable, holding the focus with DialogTrapFocus.
func (d Dialog) free(cx *core.Scope, st *popup, motion *popupMotion, part popupPart, content []core.Node) core.Node {
	st.lifecycle(cx, motion.shown.Get)
	popup := parts.Of(d.PopupClass, d.PopupStyle, d.PopupStyleFunc)
	return core.Show{When: motion.shown.Get, Then: func(cx *core.Scope) core.Node {
		role := d.Role
		if role == core.RoleNone {
			role = core.RoleDialog
		}
		o := motion.overlay(core.Overlay{Centered: true, Role: role, Label: d.Label, LabelFunc: d.LabelFunc,
			AccessibilityDescription: d.AccessibilityDescription, AccessibilityDescriptionFunc: d.AccessibilityDescriptionFunc,
			TestID: d.TestID, Children: content,
			OnCancel:       func() { st.cancel(ReasonCancel, d.NoCloseOnEscape) },
			OnPressOutside: func(core.Point) { st.cancel(ReasonPressOutside, !d.CloseOnPressOutside) },
		}, popup)
		if d.Modality == DialogTrapFocus {
			// The focus leaving the popup comes back to it while it is open.
			ref := part.ref
			o.OnFocusOut = func() {
				cx.Post(func() {
					if core.Untracked(cx, st.open) && !ref.HoldsFocus() {
						ref.Focus()
					}
				})
			}
		}
		if confirm := st.confirm(d.OnConfirm); confirm != nil {
			cx.OnKey("enter", confirm)
		}
		return part.overlay(o, d.InitialFocus != nil || d.Modality == DialogTrapFocus)
	}}
}
