package base

import (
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
	return parts.Apply(parts.Hooks(h), ref, v)
}

// refOr is ref, or a new one when it is nil, for a component that needs
// its root's ref itself.
func refOr(ref *core.Ref) *core.Ref {
	if ref == nil {
		return new(core.Ref)
	}
	return ref
}

// optionalPart is a part's view with the app's ref and hooks, or none when
// the app leaves the part out.
func optionalPart(omit bool, h Hooks, ref *core.Ref, v core.View) []core.Node {
	if omit {
		return nil
	}
	return []core.Node{h.apply(ref, v)}
}
