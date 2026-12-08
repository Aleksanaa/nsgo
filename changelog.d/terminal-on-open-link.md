### Added

- Add `View.OnOpenLink` and `Link` (carrying `URL`, resolved `Path`, and 1-based `Line` and `Column` parsed from trailing `:line[:col]` suffixes) on `base/terminal` and `ui/terminal` to intercept or handle modifier-click link activation before falling back to `Scope.OpenFile` or `Scope.OpenURL` (#2982).
