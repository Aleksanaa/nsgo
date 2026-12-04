### Added

- Add `minigame.webgl` to `nsgo.yaml`: `false` keeps a mini game's 2D screen and leaves the shader compilers out whatever packages it links, so a game that needs WeChat's iOS high-performance mode but draws no shader no longer draws through WebGL 2, and `true` takes WebGL 2 without a shader (Fixes #3119 by @houko).

### Changed

- Name the package and call that put a mini game on WebGL 2 in `nsgo build`, with `minigame.webgl: false` as the way out, and drop the iOS WebGL 2 warning for a game that sets it (#3119 by @houko).
