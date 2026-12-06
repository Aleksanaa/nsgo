### Added

- Run Kage programs (`core.CompileShader`) in `core.ShaderEffect`, `core.ScreenEffect`, `core.ShaderTransition`, `core.ScreenTransition` and `core.TransitionShader` across all backends, bind auxiliary `Images`/`ImagesFunc` textures (`image1At`–`image3At`) on `core.ShaderEffect` and `core.ScreenEffect`, and report unavailable or incompatible programs through `OnError` (#2686).
