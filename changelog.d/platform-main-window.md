### Fixed

- `desktop.MainWindow` and `desktop.CurrentWindow` now return the existing main window for `nsgo.Run(Root)` on Windows and Linux, whose close runs `OnClosing` and follows `desktop.SetShutdownMode`, so the app keeps running while other windows stay open or with `ShutdownOnExplicit` (#2841 by @J4ck1e2000).
