### Breaking

- `base.TableRow` is a struct of its own rather than a `base.TablePart` (#3046 by @oneo-me): write its fields in a `base.TableRow{...}` literal instead of converting a part with `base.TableRow(part)`.

### Added

- Make `base.Table` a keyboard grid or tree grid with `Mode`: one Tab stop whose rows and cells the arrow keys move through, rows that nest, expand and collapse, report their selection and take presses, and rows a `core.List` renders, revealed through `RevealRow`, with `TableRowHeader` naming a row (#3046 by @oneo-me).
- Add `core.RoleTreeGrid` and `core.RoleRowHeader`, mapped on every backend, and `View.AccessibilityPosition`, a row's index and its table's row count and an item's place among its siblings, for screen readers on the web, macOS, Windows and Linux (#3046 by @oneo-me).
- Report with `Scope.Spare` that a `core.List` cell went spare, for a group its row joined to leave it out until the cell shows a row again (#3046 by @oneo-me).
