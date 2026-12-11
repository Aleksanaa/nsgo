### Fixed

- Release `base/terminal`'s mutex before canvas painting, reuse unchanged rows via `RenderState` dirty tracking, eliminate redundant `follow()` double-commits, and bound the PTY input queue with a ring buffer (#3850).
