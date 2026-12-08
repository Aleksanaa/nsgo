### Added

- Add `PanelOptions.Frame` to show desktop panels at exact screen coordinates without clamping into the visible frame, and `PanelOptions.NoAnimation` to disable show/hide transitions on macOS and Windows (#2839).

### Fixed

- Preserve an explicit `desktop.SetWindowFrame` (with `Move: true`) applied to a panel before `Show()` instead of re-placing it inside the visible frame (#2839).
