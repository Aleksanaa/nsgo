### Added

- Report full-screen availability with `desktop.CanFullScreen` (`document.fullscreenEnabled` on the web) and surface full-screen and orientation lock failures through `desktop.OnFullScreenError` (`ErrFullScreenNotAllowed`, `ErrFullScreenUnsupported`) and `core.Scope.OnOrientationError` (`ErrOrientationNotAllowed`, `ErrOrientationUnsupported`) (#2690).
- Expose logical CPU core count (`core.Env.HardwareConcurrency`) and approximate physical RAM (`core.Env.DeviceMemoryGB`) across native and web targets, and GPU adapter identity (`gpu.DeviceCapabilities.Adapter`, `gpu.Device.Adapter`) across WebGPU, WebGL 2, Metal, Direct3D 11, OpenGL and Android GLES (#2690).
