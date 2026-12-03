### Fixed

- Keep a `gpu.SoftwareRenderer` from holding on to every frame it renders, so a long offscreen render no longer grows memory with its frame count: `FrameCount` reads a counter, and `DebugEvents` keeps the last 4096 events (#3084 by @houko).
