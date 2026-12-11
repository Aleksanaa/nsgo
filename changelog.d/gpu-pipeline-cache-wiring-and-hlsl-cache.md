### Fixed

- Wire `gpu.PipelineCache` cached shader artifacts and native backend blobs across Apple Metal, Windows Direct3D 11, Linux OpenGL, Android GLES, WebGPU, and WebGL 2, cache compiled HLSL DXBC bytecode across Direct3D 11 devices, and always unblock `CreatePipelineAsync`'s `Done()` channel and `PrecompilePipelines` callbacks on scope disposal or device loss (#3828, #3718).
