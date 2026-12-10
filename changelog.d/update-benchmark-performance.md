### Changed

- Speed up reactive text updates, scrolling and cold start across `core`, `internal/layout` and the Apple backends by keeping unchanged or color-only `StyleFunc` updates on `commitFastTexts`, comparing only visible overflow past non-scroll leaf boxes in `MeasuresAsBefore`, drawing single-line CoreText directly without CTM double-flips or redundant language attributes, dispatching mount batches over GCD `dispatch_async_f`, skipping idle per-frame transactions and geometry/overlay scans, and deferring input/overlay/selection AppKit class registration until first use (by @oneo-me).
