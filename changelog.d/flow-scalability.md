### Fixed

- Cache `base/flow` `View.Data` content lookups per evaluation so mounting N nodes runs in O(N) with O(1) `Data()` calls, replace `crossings()` with O(E log V) Fenwick-tree inversion counting, coalesce layout measurement passes before and after readiness, and prune removed node IDs from `State.sizes` (#3876).
