### Breaking

- In a `base/diff` `DiffView` with `Patch`, `Annotation.Line`, `Line.Line` and `LineRange`'s `Start` and `End` are lines of the file named by their new `File` field, as its numbers show them less one: `Annotation.Line` and `LineRange` were indices into every file's shown lines, and `Line.Line` from `OnLineNumberPress` an index into its file's shown lines, so `@@ -10` gave 0 for its first line where it now gives 9 (#3022 by @houko): give each annotation its file's path and that file's line, such as `diff.Annotation{ID: id, File: "b.go", Side: diff.New, Line: 0}` for b.go's line 1, and read `File` with the line in `OnLineNumberPress`, `OnLineSelectionChange`, `RenderAddAnnotation` and `Ref.SelectedLines`; `OldValue` and `NewValue` views leave `File` empty and count as before.

### Added

- Hold review comments per file in one multi-file `base/diff` patch view: annotations stay on their file's line as other files and hunks change and hide with a collapsed file, and lines selected on the numbers stay within one file (#3022 by @houko).
