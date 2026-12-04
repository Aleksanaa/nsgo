### Added

- Open the main window at a frame the app keeps in its storage with `desktop.SetMainWindowFrame`, called in the app function before `nsgo.SetMainView`, so a restored window no longer shows at `WindowSize` and then jumps (#2981 by @houko).
