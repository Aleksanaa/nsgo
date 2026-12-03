### Added

- Reach WeChat's and Douyin's mini program and mini game host APIs with package `miniprogram`: launch options and `OnShow`, share cards and the share menu, group share tickets, hosted data and a friend ranking drawn by an open data context (`minigame.friend_ranking`) and shown through `miniprogram.RankingImage`, rewarded, interstitial and banner ads, virtual payments, subscribe messages and the game club button, each gated by `Env.HasMiniProgramAPI` (Fixes #2672).

### Changed

- Mini programs' share menu shares the app's page by default, with the card `miniprogram.OnShareRequest` sets once the app sets one (#2672).
