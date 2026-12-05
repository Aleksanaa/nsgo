### Added

- Add `Scope.WordRange`, `Scope.NextWord`, and `core.NextWord`, and use native Apple `CFStringTokenizer` (with UAX #29 fallback elsewhere) plus character-under-pointer hit testing for word selection and word movement across selectable text and `base/richeditor` (#3253 by @iFwu).
