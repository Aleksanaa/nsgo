### Added

- Add `Editor.LineSpans` (`StyledSpan`) in `base/editor` (and `ui/editor`) for synchronous per-line custom colors and font styles on mounted rows without copying the whole document (#4097).

### Changed

- Binary-search `e.marks` by line in `base/editor`'s `rowSpans` (and `shapesIn` / hover lookup) and store `Decoration` and `Diagnostic` values in contiguous backing slices in `setMarks` to avoid per-mark heap escapes (#4097).
