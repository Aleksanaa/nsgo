### Added

- Move a mini game's resources out of its 4 MB main package with `nsgo.yaml`'s `minigame.subpackages`: `build` lays them out in subpackages, declares them in `game.json` (`subPackages` on Douyin), and checks the sizes after the layout, naming the biggest resources when the main package is too large; preloaded subpackages load before the game starts behind a progress bar, and the others the first time the game reads one of their files (Refs #2671).

### Fixed

- `Scope.Secrets` in WeChat mini games uses WeChat's encrypted storage from base library 2.21.3, where it was always unavailable because mini games have no `wx.canIUse`.
