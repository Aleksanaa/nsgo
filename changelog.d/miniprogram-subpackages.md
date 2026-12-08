### Breaking

- Rename `project.MiniGameSubpackage` to `project.Subpackage` and `project.MatchMiniGameResource` to `project.MatchSubpackageResource` so `miniprogram.subpackages` and `minigame.subpackages` share them (#3102): replace each `project.MiniGameSubpackage` with `project.Subpackage` and each `project.MatchMiniGameResource` with `project.MatchSubpackageResource`.

### Added

- Lay mini program resources out in subpackages from `nsgo.yaml`'s `miniprogram.subpackages`, declare them in `app.json` (`subPackages` and `preloadRule`), check the 2 MB package limits after layout, and load them before start or lazily on first read (#3102).
