### Fixed

- Read bundled files with `Scope.ReadAsset` in mini programs, which answered `ErrAssetsUnavailable` for every asset, from the package's `resources/` folder; a missing file answers `ErrAssetNotFound` (#3060 by @houko).
