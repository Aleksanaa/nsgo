### Added

- Reach WeChat's and Douyin's mini program and mini game host APIs with package `miniprogram`: launch options and `OnShow`, share cards and the share menu, group share tickets, hosted data and a friend ranking drawn by an open data context (`minigame.friend_ranking`) and shown through `miniprogram.RankingImage`, rewarded, interstitial and banner ads, virtual payments, subscribe messages and the game club button, each gated by `Env.HasMiniProgramAPI` (Fixes #2672).
- Tell whether an app runs as a mini game or a mini program, and on which platform, with `miniprogram.Current()`, for leaving out what a platform's review refuses, such as external links, without NSGo's internal build tags (#2672).

### Changed

- The share item in a WeChat or Douyin mini program's or mini game's menu stays as the platform has it until the app calls `miniprogram.ShowShareMenu` or `miniprogram.OnShareRequest`: where the platform leaves it off (WeChat, and Douyin's mini programs below base library 2.91.0) existing apps keep it off, Douyin's mini programs answer no card of their own until the app sets one so the platform's card stays, and the card `OnShareRequest` sets is shared once the app asks (#2672).
