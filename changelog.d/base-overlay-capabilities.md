### Breaking

- `OnCancel` of `base.Dialog`, `base.Sheet`, `base.Popover`, `base.Menu` and `base.ContextMenu` hears why the popup was asked to close, as `base.Select`'s does (#3093): write `OnCancel: func(base.Reason) { … }`.
- `base.Popover`'s and `base.HoverCard`'s `OnPosition` take a `base.PopupPosition`, with the side, alignment and arrow offset, instead of a `core.OverlayPosition` (#3093): read `Side` for `Placement`.
- `base.Tooltip`'s `Disabled` is a `func() bool` that may change (#3093): write `Disabled: func() bool { return true }`.

### Added

- `base.Dialog`, `base.Sheet`, `base.Popover`, `base.HoverCard` and `base.Tooltip` take `KeepMounted`, `PopupRef`, `PopupHooks`, `PopupLabelledBy`, `PopupDescribedBy`, `InitialFocus`, `FinalFocus`, `MayClose` and a `State` (`base.PopupState`: open, reason, `MotionPhase`, nesting and place in the window's `base.PopupStack`), nest in each other's content, and move the focus into the popup as they open (#3093).
- `base.Dialog` takes `Modality` (`DialogModal`, `DialogTrapFocus`, `DialogNonModal`) with `CloseOnPressOutside`, and `ModalWhen`, which `base.Sheet` takes too (#3093).
- `base.Popover`, `base.HoverCard` and `base.Tooltip` go against an `Anchor` of the app's, report a `base.PopupPosition` with their arrow's offset (`ArrowRef`, `ArrowPadding`), take `AlignOffset`, and close with `ReasonAnchorHidden` once their anchor goes; `base.Popover` opens on hover with `OpenOnHover`, and `base.Tooltip` takes `Hoverable`, `Toggleable` and a `base.TooltipGroup` (#3093).
- `base.Sheet` closes on a swipe toward any side, reports a drag's `OnProgress`, and opens from a drag in from the window's edge with `EdgeSwipe` (#3093).
- `core.View` and `core.Overlay` take `DescribedBy`, and `core.Overlay` takes the focus, keys, part states and labels a `core.View` does, `AnchorFunc`, `AlignOffset` and `Centered`, and reports its anchor in `OverlayPosition` (#3093).
