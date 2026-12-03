### Breaking

- `nsgo mcp` reserves the tool names `record` and `export`, so `automation.Register` now refuses an app-defined tool by either name (#3078 by @houko): rename such a tool.

### Added

- Record an agent's `nsgo mcp` steps as an `nsgotest` test: each step answers its Go line, `view:` refs become stable selectors, and `export` writes a `_test.go` file, starting the app at the main window's size and in the locale it ran in and advancing the clock between steps by as long as the live app ran, that `go tool nsgo test` replays headless (#3078 by @houko).
- `nsgotest.Locale` starts a test's app in a locale, keeping the rest of its default environment (#3078 by @houko).

### Changed

- `nsgo dev` no longer rebuilds and restarts the app when only a `_test.go` file changes (#3078 by @houko).

### Fixed

- `nsgotest.Idiom` and `nsgotest.VerticalBarEdge` without `nsgotest.Environment` keep the headless default of `Env.CanRenderDrawings` (#3078 by @houko).
