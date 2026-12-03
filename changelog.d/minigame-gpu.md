### Added

- Draw shader views, shader effects, canvas shaders and `gpu.View` in mini games through the screen's WebGL 2 context, built with the shader compilers only when the game compiles shaders or links `gpu`, with `Env.SupportsGPU()` true where WebGL 2 exists (Fixes #3073).

### Changed

- Warn in `nsgo build` and `nsgo check` for a mini program whose app compiles shaders or links `gpu`, which mini programs cannot draw (#3073).
- Warn in `nsgo build` for a WeChat mini game that draws with WebGL 2 without `minigame.ios_high_performance`, as WeChat on iOS has WebGL 2 only in its high-performance modes (#3073).
