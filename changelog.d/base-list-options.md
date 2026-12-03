### Breaking

- `base.List.OnSelectionChange` and `ui.List.OnSelectionChange` take the `ListChange` that made the change (#3092 by @oneo-me): write `func(s *base.Selection, c base.ListChange)`, or `func(s *ui.Selection, c ui.ListChange)`, ignoring `c` to keep what they did.

### Added

- `base.List` takes per-row `Disabled` and `FocusableWhenDisabled`, group headings and separators through `RowKind`, `FocusRows` for a keyboard focus on its rows, `Horizontal`, `Loop`, `Deselectable`, `PageSize`, `CursorApart` for a multiple selection apart from the cursor, `OnCursorChange` and change reasons, runs `OnLoadMore` as the keys reach the last row, and passes `OnViewableItemsChange`, `ViewabilityConfig` and `LoadMoreThreshold` to `core.List` (#3092 by @oneo-me).
- `base.ListNav` and `base.Typeahead` move a list's cursor with `List`'s keys and typeahead from another view, such as a combobox's input, and `core.Ref.ListShownRows` reads the rows a list shows whole (#3092 by @oneo-me).
