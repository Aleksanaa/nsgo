package parts

import (
	"slices"

	"github.com/nsgo-dev/nsgo/core"
)

// Hooks are base.Hooks' fields, which base and its packages merge into a
// component's root view with Apply.
type Hooks struct {
	ClassFunc  func() string
	PartStates func() core.PartStates
	OnFocus    func()
	OnBlur     func()
	OnKeyDown  func(core.KeyEvent) bool
}

// Apply returns v with h and ref: ref is v's when v has none, and must
// otherwise be v's already, as the component renders its root with the
// app's ref when it has one. h's classes go after v's, which they win
// over, its states merge with v's, OnFocus and OnBlur run after v's, and
// OnKeyDown runs before v's, which it keeps a key from by returning true.
func Apply(h Hooks, ref *core.Ref, v core.View) core.View {
	if v.Ref == nil {
		v.Ref = ref
	}
	if h.ClassFunc != nil {
		if own := v.ClassFunc; own != nil {
			v.ClassFunc = func() string { return JoinClasses(own(), h.ClassFunc()) }
		} else {
			v.ClassFunc = h.ClassFunc
		}
	}
	if h.PartStates != nil {
		if own := v.PartStates; own != nil {
			v.PartStates = func() core.PartStates { return MergeStates(own(), h.PartStates()) }
		} else {
			v.PartStates = h.PartStates
		}
	}
	v.OnFocus = chain(v.OnFocus, h.OnFocus)
	v.OnBlur = chain(v.OnBlur, h.OnBlur)
	if h.OnKeyDown != nil {
		if own := v.OnKeyDown; own != nil {
			v.OnKeyDown = func(e core.KeyEvent) bool { return h.OnKeyDown(e) || own(e) }
		} else {
			v.OnKeyDown = h.OnKeyDown
		}
	}
	return v
}

func chain(a, b func()) func() {
	switch {
	case a == nil:
		return b
	case b == nil:
		return a
	}
	return func() { a(); b() }
}

// MergeStates is a's states with b's.
func MergeStates(a, b core.PartStates) core.PartStates {
	a.Checked = a.Checked || b.Checked
	a.Indeterminate = a.Indeterminate || b.Indeterminate
	a.Selected = a.Selected || b.Selected
	a.Disabled = a.Disabled || b.Disabled
	a.Invalid = a.Invalid || b.Invalid
	a.Focused = a.Focused || b.Focused
	if len(b.Data) > 0 {
		a.Data = append(slices.Clip(a.Data), b.Data...)
	}
	return a
}
