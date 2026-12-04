### Added

- Render offscreen on the hardware GPU without a window through `gpu.NewHardwareRenderer`, with Metal on macOS and iOS, Direct3D 11 on Windows and OpenGL on Linux, whose `WaitIdle` delivers readbacks on the rendering goroutine and which returns `gpu.ErrUnsupported` where no hardware GPU is, so callers fall back to `gpu.NewSoftwareRenderer` (#3205 by @oneo-me).
