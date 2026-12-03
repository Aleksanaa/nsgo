package base

import (
	"slices"
	"sync"

	"github.com/nsgo-dev/nsgo/core"
)

// MotionPhase is where a popup is in its coming and going, as Base UI's
// data-starting-style and data-ending-style say.
type MotionPhase uint8

const (
	// PhaseClosed: out of the tree, or kept there hidden (KeepMounted).
	PhaseClosed MotionPhase = iota
	// PhaseStarting: in its first frame, in its starting part.
	PhaseStarting
	// PhaseOpen: shown.
	PhaseOpen
	// PhaseEnding: closed, in its ending part until its transition ends.
	PhaseEnding
)

func (p MotionPhase) String() string {
	return [...]string{"closed", "starting", "open", "ending"}[p]
}

// PopupState is what one popup shows of itself to its app and to the
// popups around it: Dialog, Sheet, Popover, HoverCard and Tooltip take
// one as State, and what their content makes reads its own with
// PopupStateOf. Its methods are tracked.
type PopupState struct {
	open       *core.Signal[bool]
	reason     *core.Signal[Reason]
	phase      *core.Signal[MotionPhase]
	position   *core.Signal[PopupPosition]
	nestedOpen *core.Signal[int]
	parent     *PopupState
	stack      *PopupStack
	// dismiss is an attempt to close it, as Escape is.
	dismiss func(Reason)
	// bound: a popup follows it already.
	bound bool
	// aside: a tooltip's, on no stack and counted open in no parent.
	aside bool
}

// NewPopupState returns a state for a popup to follow, read before it is
// shown as closed.
func NewPopupState(cx *core.Scope) *PopupState {
	return &PopupState{open: core.NewSignal(cx, false), reason: core.NewSignal(cx, Reason(0)),
		phase: core.NewSignal(cx, PhaseClosed), position: core.NewSignal(cx, PopupPosition{}),
		nestedOpen: core.NewSignal(cx, 0), stack: PopupStackOf(cx)}
}

var popupStateKey = core.NewKey[*PopupState]("base.popupState", nil)

// PopupStateOf returns the state of the popup whose content cx is in, or
// nil outside any.
func PopupStateOf(cx *core.Scope) *PopupState { return popupStateKey.Use(cx) }

// Open reports whether the popup is open, as its Open says.
func (s *PopupState) Open() bool { return s.open.Get() }

// Reason is why it last opened or was asked to close.
func (s *PopupState) Reason() Reason { return s.reason.Get() }

// Phase is where it is in its motion.
func (s *PopupState) Phase() MotionPhase { return s.phase.Get() }

// Shown reports whether it is in the tree to be seen: open, or going.
func (s *PopupState) Shown() bool { return s.phase.Get() != PhaseClosed }

// Nested reports whether it opened from inside another popup's content,
// which it closes with.
func (s *PopupState) Nested() bool { return s.parent != nil }

// NestedOpen is how many popups nested in it are open.
func (s *PopupState) NestedOpen() int { return s.nestedOpen.Get() }

// StackIndex is its place in its window's PopupStack, the first opened
// 0, or -1 while it is not open.
func (s *PopupState) StackIndex() int {
	return slices.Index(s.stack.list.Get(), s)
}

// Position is where an anchored popup (Popover, HoverCard, Tooltip)
// went, once laid out.
func (s *PopupState) Position() PopupPosition { return s.position.Get() }

// Dismiss tries to close the popup for r, as Escape, a press outside or
// a swipe does: its OnCancel hears it, and its NoCloseOn... flags and
// MayClose may keep it open.
func (s *PopupState) Dismiss(r Reason) {
	if s.dismiss != nil {
		s.dismiss(r)
	}
}

// states are the part states a popup's view shows of s: nested and
// nested-open.
func (s *PopupState) states() []string {
	var data []string
	if s.parent != nil {
		data = append(data, "nested")
	}
	if s.nestedOpen.Get() > 0 {
		data = append(data, "nested-open")
	}
	return data
}

// PopupStack is a window's open popups, in the order they opened: the
// one Escape and presses outside reach first is the last. Popups outside
// base, such as a library's menu or toast region, join it with Join, so
// the window's popups know of each other.
type PopupStack struct {
	list *core.Signal[[]*PopupState]
}

var (
	stacksMu sync.Mutex
	stacks   = map[*core.Env]*PopupStack{}
)

// PopupStackOf returns the stack of the window cx is in.
func PopupStackOf(cx *core.Scope) *PopupStack {
	env := cx.Env()
	stacksMu.Lock()
	defer stacksMu.Unlock()
	s := stacks[env]
	if s == nil {
		s = &PopupStack{list: core.NewSignalFunc[[]*PopupState](cx, nil, nil)}
		stacks[env] = s
	}
	return s
}

// Active returns the open popups, the first opened first.
func (s *PopupStack) Active() []*PopupState { return slices.Clone(s.list.Get()) }

// Top returns the last opened popup still open, or nil.
func (s *PopupStack) Top() *PopupState {
	if l := s.list.Get(); len(l) > 0 {
		return l[len(l)-1]
	}
	return nil
}

// Join puts a popup outside base on the stack while open holds, nested
// in the popup whose content cx is in, if any: it closes as that one
// closes, by dismiss with that one's reason, and dismiss hears what
// PopupState.Dismiss asks. It returns the popup's state.
func (s *PopupStack) Join(cx *core.Scope, open func() bool, dismiss func(Reason)) *PopupState {
	st := NewPopupState(cx)
	st.stack = s
	st.dismiss = dismiss
	st.follow(cx, open, func(r Reason) {
		if dismiss != nil {
			dismiss(r)
		}
	})
	cx.Effect(func() {
		phase := PhaseClosed
		if open() {
			phase = PhaseOpen
		}
		st.phase.Set(phase)
	})
	return st
}

func (s *PopupStack) push(st *PopupState) {
	l := s.list.GetUntracked()
	if !slices.Contains(l, st) {
		s.list.Set(append(slices.Clone(l), st))
	}
}

func (s *PopupStack) remove(st *PopupState) {
	l := s.list.GetUntracked()
	if i := slices.Index(l, st); i >= 0 {
		s.list.Set(slices.Delete(slices.Clone(l), i, i+1))
	}
}

// follow makes s follow a popup open says, nested in the popup whose
// content cx is in: on the stack while open, counted open in its parent,
// and closed by close with the parent's reason as the parent closes.
func (s *PopupState) follow(cx *core.Scope, open func() bool, close func(Reason)) {
	s.bound = true
	s.parent = popupStateKey.Use(cx)
	var was bool
	settle := func(is bool) {
		if is == was {
			return
		}
		was = is
		if s.aside {
			return
		}
		if is {
			s.stack.push(s)
		} else {
			s.stack.remove(s)
		}
		if p := s.parent; p != nil {
			n := p.nestedOpen.GetUntracked()
			if is {
				n++
			} else {
				n--
			}
			p.nestedOpen.Set(n)
		}
	}
	cx.Effect(func() {
		is := open()
		cx.Untrack(func() {
			s.open.Set(is)
			settle(is)
		})
	})
	cx.Cleanup(func() { settle(false) })
	if p := s.parent; p != nil {
		cx.Effect(func() {
			if !p.Open() && core.Untracked(cx, open) {
				cx.Untrack(func() { close(p.reason.GetUntracked()) })
			}
		})
	}
}
