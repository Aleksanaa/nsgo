### Added

- Report whether a tray icon can be seen through `Tray.Visible`, tracked, which macOS turns false while its menu bar has no room for the icon, as behind a MacBook's notch, and `nsgotest` `SetTrayVisible` to test an app's fallback (#2863 by @houko).
