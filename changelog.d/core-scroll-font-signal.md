### Fixed

- Bound and compact `core` scroll tracker's pending command backlog and use modular `uint32` sequence comparisons so lost acknowledgements, out-of-order reports, remounts, and wraparound near `math.MaxUint32` keep memory bounded and final scroll positions deterministic (#3805)
- Scope `Scope.RegisterFont` invalidation by declared font family across text, input, canvas, and offscreen nodes (preserving full-tree fallback for system/fallback fonts and unparseable font data) (#3812)
- Check reactive graph goroutine ownership on `Signal.Get`, `Signal.GetUntracked`, `Memo.Get`, and `Memo.GetUntracked` in development and test builds (zero overhead in release builds), document the off-goroutine `core` API contract, and expand `-race` coverage (#3765)
