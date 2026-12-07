### Breaking

- `ui` adapts to the device and the window only where the app asks with `ui.SetAdapt`, so phones and tablets now show the same 28-point controls and centered dialogs as desktops by default, and a `ui.Button` no longer grows on touch screens (#3349): to keep larger touch targets and a phone's sheets, call it at the root,

  ```go
  func Root(cx *core.Scope) core.Node {
  	ui.SetAdapt(cx, ui.Adapt{Touch: ui.TouchAuto, Compact: ui.CompactAuto})
  	// ...
  }
  ```

  or `ui.TouchOn` and `ui.CompactOn` to apply a way on every device, and change `ui.AdaptOf(cx)` in a subtree that adapts another way.
- Remove `Presentation` from `ui.Menu`, `ui.ContextMenu`, `ui.Select`, `ui.Combobox` and `ui.DatePicker` (#3349): drop the field, and give the subtree `ui.Adapt{Compact: ui.CompactOn}` where it set `base.PresentSheet`, or `ui.CompactAuto` for sheets in windows narrower than 600 points. `base`'s components keep `Presentation`.
- Remove `ui.Switch.Variant`, `ui.SwitchVariant`, `ui.SwitchDefault` and `ui.SwitchSystem` (#3349): drop `Variant`, and give the subtree `ui.Adapt{System: ui.SystemOn}` where it set `ui.SwitchSystem`, or `ui.SystemAuto` for the system's switch on macOS and iOS alone.

### Added

- `ui.SetAdapt` adapts a subtree three ways, each off, automatic or on with modes of its own: `Touch` (`ui.TouchAuto` on touch screens) lets buttons, menus' and popovers' triggers and pickers' fields take presses 44 points across without growing, so a field still lines up with a button beside it, and grows OTP cells and form rows; `Compact` (`ui.CompactAuto` in windows narrower than 600 points, following resizes) opens dialogs, menus and pickers as sheets; and `System` (`ui.SystemAuto` on macOS and iOS, `ui.SystemOn` on Android too) shows the platform's own switch. Each playground in the gallery shows the ways its component follows as knobs (#3349, #3236).
- `HitSlop` on `base.Menu`, `base.Popover`, `base.Select` and `base.DatePicker`, as `base.Button` has, widens where their triggers take presses (#3349).

### Fixed

- Take presses in a view's `HitSlop` where it reaches past its parent on iOS, macOS and Android, which looked only inside the parent's children (#3349).
