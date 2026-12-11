### Fixed

- Signal `gpu.FrameFence` callbacks on dropped, suspended, disposed, and closed frames across `gpu.Device` and platform backends so `Device.BeginFrame` cannot deadlock (#3773).
