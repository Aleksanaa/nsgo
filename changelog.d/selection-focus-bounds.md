### Breaking

- Make `core.TextSelection.Bounds` the box of the selected lines rather than of the texts the selection touches, on every target but Android (#3249 by @iFwu): an app that wants a whole text's box reads it from the text's `Ref.Bounds`.

### Added

- Report `core.TextSelection.FocusBounds`, the caret where the user's selection ends, to anchor actions beside it (#3249 by @iFwu).
