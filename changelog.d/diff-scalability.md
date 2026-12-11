### Fixed

- Eliminate quadratic unified hunk building, quadratic line-span slicing, full-row hunk action scans, and uncapped per-file syntax lexing goroutines in `base/diff` by using linear two-pointer sweeps, O(1) hunk row indexing, a 10,000-byte syntax lexing line cap, and a bounded cancellable worker pool with coalesced updates (#3874).
