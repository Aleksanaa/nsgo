### Fixed

- Fix WebAssembly lazy-chunk splitting (`wasmsplit`) to trace full non-lazy reachability from `main.main` / `runtime.main` stopping at `core.LoadChunk` / `core.Deferred` boundaries, keep address-taken and interface-implementing packages in primary during transitive dependency partitioning, and report the unloaded symbol and chunk name through `__nsgo.unloadedTrap` instead of trapping silently with `unreachable` (#3831).
