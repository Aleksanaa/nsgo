package base

import (
	"slices"

	"github.com/nsgo-dev/nsgo/base/internal/parts"
	"github.com/nsgo-dev/nsgo/core"
)

// Hooks are what an app, or a library wrapping a component, adds to the
// view a component renders as its root, beside its Ref: every component
// of base embeds them. The component's own come first: the classes go
// after its own, which they win over, the states merge with its own, and
// OnFocus and OnBlur run after its own. OnKeyDown runs before the
// component's, which it keeps a key from by returning true.
type Hooks struct {
	// ClassFunc is Tailwind CSS classes that follow signals, as
	// core.View's, such as a library's data-* states.
	ClassFunc func() string
	// PartStates styles the view in the states it returns, as
	// core.View's, without reporting them to assistive technology.
	PartStates func() core.PartStates
	OnFocus    func()
	OnBlur     func()
	OnKeyDown  func(core.KeyEvent) bool
}

// apply returns v with h and ref: ref is v's when v has none, and must
// otherwise be v's already, as the component renders its root with the
// app's ref when it has one.
func (h Hooks) apply(ref *core.Ref, v core.View) core.View {
	if v.Ref == nil {
		v.Ref = ref
	}
	if h.ClassFunc != nil {
		if own := v.ClassFunc; own != nil {
			v.ClassFunc = func() string { return parts.JoinClasses(own(), h.ClassFunc()) }
		} else {
			v.ClassFunc = h.ClassFunc
		}
	}
	if h.PartStates != nil {
		if own := v.PartStates; own != nil {
			v.PartStates = func() core.PartStates { return mergeStates(own(), h.PartStates()) }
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

// refOr is ref, or a new one when it is nil, for a component that needs
// its root's ref itself.
func refOr(ref *core.Ref) *core.Ref {
	if ref == nil {
		return new(core.Ref)
	}
	return ref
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

func mergeStates(a, b core.PartStates) core.PartStates {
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
