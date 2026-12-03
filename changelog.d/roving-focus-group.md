### Added

- Export `base.RovingGroup` with `RovingOptions` (orientation, Home and End, looping, manual activation, remembering the last item, focusable disabled items), which any view joins, keeping its own Tab stop if it asks, and `UseRovingGroup` to find the one a `Tabs`, `RadioGroup`, `Toolbar` or `ToggleGroup` makes (#3091 by @oneo-me).
- Tell a press from the arrows with `base.ActivationReason` in `Tab.OnActivate`, `Radio.OnChangeEvent` and `Toggle.OnChangeEvent`, which also gives a toggle its press (#3091 by @oneo-me).
- Give `base.Tabs` `Orientation`, `ManualActivation` and `FocusableWhenDisabled`, `RadioGroup` and `Toolbar` `NoLoop` and `FocusableWhenDisabled`, and `ToggleGroup` those, `Orientation` and a `Single` radio mode for segmented controls (#3091 by @oneo-me).
