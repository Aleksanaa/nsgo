### Added

- Read the time since the user's last input in any app with `desktop.IdleTime` and `desktop.CanReadIdleTime`, and hear them go idle and come back with `desktop.WatchIdle`, on macOS, Windows, and Linux under GNOME, X11 or KDE Plasma; `nsgotest.App.SetIdleTime` drives it in tests and `core.AccessIdleTime` gates it (#2977 by @houko).
