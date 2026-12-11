### Added

- Add `nsgotest.App.Fling` (with native `SwipeSurface` fast-swipe support on Android) and `tools/perfcheck` `capture-android`, `merge`, and `frametimeline.sql` for reproducible 60/120 Hz Android variable-height list fling profiling (#3822).

### Fixed

- Avoid redundant `setLayoutParams` and `HandleView` invalidations on unchanged Android scroll-content layouts, and record scroll-driven frame work and Go-to-pipe batch latency in `PerfMonitor` on Android (#3822).
