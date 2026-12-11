### Added

- Add `core.PointerKind` and `core.PanEvent.Pointer` so pan handlers know whether a drag started from a mouse, touch, pen, or touchpad (#3965).

### Fixed

- Reject non-finite channel and alpha values in `base.ColorField` and guard `base` color model updates against `NaN`/`Inf` (#3967).
- Remove automatic-ID `base.FloatingWindow` entries from `WindowStack` on unmount so repeated mounts stay bounded (#3966).
- Branch `base/camera` pan inertia on `core.PanEvent.Pointer` and `base.Combobox`/`base.NumberInput` keyboard behavior on `Env.HardwareKeyboard()` instead of `Env.Desktop()` (#3965).
- Return focus in `base.Select`, `base.Combobox`, and `base.DatePicker` via `popup.focusBack` as close starts, only when the popup still holds focus and without gating on `Env.Desktop()` (#3964).
