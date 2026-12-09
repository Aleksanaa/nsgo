### Added

- `nsgotest.App.RecentFiles` and `RecentFilesCleared` record `desktop.AddRecentFile` and `desktop.ClearRecentFiles` calls (#3598).
- `nsgotest.App.PickFiles` and `App.PickDirectories` now answer `cx.PickFiles` and `cx.PickDirectories` (recording `FilePicks` / `DirectoryPicks` and cancelling when nil) under `nsgo test -target` on macOS, Windows and Linux without opening a system panel (#3600).
