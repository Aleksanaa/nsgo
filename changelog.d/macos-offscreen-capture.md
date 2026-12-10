### Fixed

- Fall back to Core Animation layer rendering for `Scope.Capture` on macOS when a window or `NoActivate` panel is hidden, placed off screen, or rejected by ScreenCaptureKit, so apps can capture views without activating (#3664 by @houko).
