### Added

- Support mounting into opened windows and panels from another scope on the shared reactive graph via `Window.Scope`, `Window.Mount`, `Window.SetFrame`, `Window.OnClose`, `PanelOptions.Key`, `PanelOptions.CloseOnBlur`, and running-owner surface targeting in `core.NewElement` (#3794).

### Fixed

- Update `Window.Visible` reactively when a secondary window or panel closes (#3794).
