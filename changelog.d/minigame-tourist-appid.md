### Changed

- `nsgo build -target minigame_wechat` warns when the game has no AppID (#3114 by @houko): WeChat's developer tool refuses to open a mini game with `touristappid`, so the warning says to set `minigame.appid.wechat` to the game's AppID or a test account's from the sandbox.
