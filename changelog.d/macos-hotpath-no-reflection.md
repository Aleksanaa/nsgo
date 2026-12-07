### Changed

- Replace reflective `objc.ID.Send` calls on macOS scroll, hit-testing, cursor/tracking, and mount/layout hot paths with pre-bound `apple.Msg*` / `objc_msgSend` trampolines (#3316 by @Heyana).
