### Fixed

- Reset queued and dirty state on remaining reactive computations (and upstream memos) when a flush aborts, so surviving effects keep updating after `core.Catch` handles a cycle or flush budget error (#3801).

### Added

- Separate per-computation reactive cycle detection (`core.RootOptions.MaxComputationRuns`, default 100) from the overall flush scheduling budget (`core.RootOptions.MaxFlushRuns`), report causal chains in `core.CycleError`, expose `core.Scope.FlushStats` metrics, and shrink oversized reactive flush queues after sustained low utilization (#3800, #3802).
- Document partial-mutation semantics when a handler or effect panics inside `core.Scope.Batch` and `core.Catch`, with regression tests for recovery and cleanup (#3803).
