### Added

- Report structured `nsgo dev` reload phase latency metrics (`detect`, `build`, `handoff`, `start`, `ready`, `total`) and preserved state key counts in dev logs and at authenticated `/_nsgo/metrics` (#3767).
- Extend ready-gated process overlap handoff with failure/crash rollback, atomic binary swap on Linux, versioned staging with stale-directory cleanup on Windows, asset-only fast-path resource reloads across macOS, Linux, Windows and web, and secondary window state snapshots in `/_nsgo/state` (#3767).
