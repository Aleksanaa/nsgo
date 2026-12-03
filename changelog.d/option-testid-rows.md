### Fixed

- Name a `ui.Select` or `ui.Combobox` option's row by the option's `TestID` when it has one, so tests can press an option independent of its position; a select's other rows keep the field's `TestID`, `-` and their index (#3020).
