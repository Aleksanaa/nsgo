### Added

- `core.Scope.OnMemoryPressure` delivers `core.MemoryPressureWarning` and `core.MemoryPressureCritical` events on iOS, tvOS, macOS, Android, HarmonyOS, Windows and Linux, trims NSGo's rebuildable image caches and idle decoded sounds and runs `debug.FreeOSMemory` after handlers return, and can be driven in headless tests with `nsgotest.App.SimulateMemoryPressure` (#2673).
