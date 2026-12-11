### Added

- Add `Editor.OnEdit` (`EditEvent`, `Change`) and lazy `Ref.Version`, `Ref.LineCount` and `Ref.Line` accessors in `base/editor` so apps can observe edits on large files without materializing the full document string on every keystroke (#3849).

### Changed

- Make `base/editor` display relayout, variable-height row geometry, syntax token shifts, gutter fold-marker checks, and search updates incremental instead of O(N) per keystroke, skip eager full-text materialization when `OnChange` is unset, and cap undo history by a 32 MiB byte budget alongside the 1000-step limit (#3849).
