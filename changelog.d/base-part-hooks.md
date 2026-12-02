### Added

- Give every `base` component with a root view a `Ref` (`ViewRef` where `Ref` is a handle) and `base.Hooks`, its `ClassFunc`, `PartStates`, `OnFocus`, `OnBlur` and `OnKeyDown` merged with the component's own, so libraries wrapping `base` no longer rewrite the view it renders (#2949 by @oneo-me).
