### Added

- Add `core.WrapRegion`, which builds a node in place of each branch, fallback or row a `Show`, `Dynamic`, `Catch`, `Presence`, `PresenceOf`, `Suspense` or `Each` builds (#2975 by @houko).

### Fixed

- Give `ui.FormSection` hairlines between the rows a `core.Catch`, `core.Presence`, `core.PresenceOf` or `core.Suspense` renders and none for one that renders nothing, and none for a `core.Each` row that renders nothing (#2975 by @houko).
