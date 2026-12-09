### Added

- `Ref.BeginScrollDrag` and `Ref.EndScrollDrag` report a drag through a control the app draws over a `Scroll` or `List`, so its `OnScrollDragStart`, `OnScrollDragEnd` and `OnScrollEnd` run as for the platform's scroll bar.

### Fixed

- A drag of `base.Scrollbar`'s thumb runs its target's `OnScrollDragStart`, `OnScrollDragEnd` and `OnScrollEnd`, as the platform's scroll bar does.
