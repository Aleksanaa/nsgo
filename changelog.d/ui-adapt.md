### Breaking

- `ui` takes its touch sizes and forms only where the app asks with `ui.SetAdapt`, so phones and tablets now show the same 28-point controls and popups as desktops by default (#3349): to keep the touch form, call it at the root,

  ```go
  func Root(cx *core.Scope) core.Node {
  	ui.SetAdapt(cx, ui.AdaptAuto)
  	// ...
  }
  ```

  or `ui.AdaptTouch` for the touch form on every device, and `ui.AdaptNone` in a subtree that keeps the default one.
- Remove `Presentation` from `ui.Menu`, `ui.ContextMenu`, `ui.Select`, `ui.Combobox` and `ui.DatePicker` (#3349): drop the field, and give the subtree `ui.SetAdapt(cx, ui.AdaptTouch)` where it set `base.PresentSheet` on every device, or `ui.AdaptAuto` for sheets on touch devices alone. `base`'s components keep `Presentation`.

### Added

- `ui.SetAdapt` gives a subtree touch sizes and forms: single-line fields, pickers and `ui.NumberInput` as tall as a default button, which leaves a field beside a button lined up, with taller buttons, OTP cells and form rows, and dialogs, menus and pickers as sheets, which the gallery's settings switch among to show each form (#3349, #3236).
