### Changed

- Shrink per-view structures across `core`, `internal/layout`, and the macOS, iOS, web and Windows backends, cache identical static `Icon` drawings, and reuse `Each` row state to cut mount memory by over 40% and single-row update allocations by 36x (#3399 by @oneo-me).

### Fixed

- Fix memory retention leaks in `base/richeditor`'s table-map cache, `core`'s `ViewStyle` cache and discarded-node cleanup, `base/textview/highlight`, `base/editor`, `base/terminal`, `nsgotest`, and macOS and web view deletion (#3399 by @oneo-me).
