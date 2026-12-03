### Added

- Record an agent's `nsgo mcp` steps as an `nsgotest` test: each step answers its Go line, `view:` refs become stable selectors, and `export` writes a `_test.go` file that `go tool nsgo test` replays headless (#3078 by @houko).

### Changed

- `nsgo dev` no longer rebuilds and restarts the app when only a `_test.go` file changes (#3078 by @houko).
