### Breaking

- `ui` adapts to the device and the window only where the app asks with `ui.SetAdapt`, so phones and tablets now show the same 28-point controls and centered dialogs as desktops by default (#3349): to keep touch sizes and a phone's sheets, call it at the root,

  ```go
  func Root(cx *core.Scope) core.Node {
  	ui.SetAdapt(cx, ui.Adapt{Touch: ui.AdaptAuto, Compact: ui.AdaptAuto})
  	// ...
  }
  ```

  or set a way to `ui.AdaptOn` to apply it on every device, and change `ui.AdaptOf(cx)` in a subtree that adapts another way.
- Remove `Presentation` from `ui.Menu`, `ui.ContextMenu`, `ui.Select`, `ui.Combobox` and `ui.DatePicker` (#3349): drop the field, and give the subtree `ui.Adapt{Compact: ui.AdaptOn}` where it set `base.PresentSheet`, or `ui.AdaptAuto` for sheets in windows narrower than 600 points. `base`'s components keep `Presentation`.
- Remove `ui.Switch.Variant`, `ui.SwitchVariant`, `ui.SwitchDefault` and `ui.SwitchSystem` (#3349): drop `Variant`, and give the subtree `ui.Adapt{System: true}` where it set `ui.SwitchSystem`.

### Added

- `ui.SetAdapt` adapts a subtree three ways, each off, automatic or on: `Touch` sizes buttons, single-line fields, pickers, `ui.NumberInput`, OTP cells and form rows for a finger, which lines a field up with a button beside it; `Compact` opens dialogs, menus and pickers as sheets in windows narrower than 600 points, following the window as it resizes; and `System` shows the platform's own switch on macOS, iOS and Android. The gallery's settings switch each way to show its forms (#3349, #3236).
