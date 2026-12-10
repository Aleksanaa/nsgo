### Fixed

- Diff Apple text selection ranges through a dedicated `SelectionSync` tracker instead of clearing and redrawing unchanged views on every batch or drag, fixing backing-array aliasing across `selection.list()` (#3680 by @iFwu).
