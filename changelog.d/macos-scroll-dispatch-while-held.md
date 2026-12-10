### Fixed

- Wake the macOS engine via `Dispatch` instead of `DispatchBeforeFrame` when scroll events occur during a tick whose `FrameAt` is held for waiting batches (#3689 by @iFwu).
