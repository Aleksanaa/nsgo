### Fixed

- Parent the desktop main window opened by `SetMainView` and additional iPadOS scenes to the `AppRoot` scope so `Key.Provide` values set on the app scope remain visible via `Key.Use`, including after `desktop.OnReopen` (#3450 by @oneo-me).
