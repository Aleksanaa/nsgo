### Breaking

- `ui.Command.Empty` is a `core.Node` that takes the no-match message's place, and the message's words moved to `EmptyText` (#3024): replace `Empty: "Nothing found"` with `EmptyText: "Nothing found"`.

### Added

- Give `ui.Command`, and so `ui.CommandDialog`, `Header`, `Footer`, `SearchSuffix`, `RenderItem` and `RenderGroup` as `base.Command` has them, and export its default row as `ui.CommandRow` for a `RenderItem` to wrap (#3024).
