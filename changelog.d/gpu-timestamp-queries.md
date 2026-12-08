### Added

- Implement per-pass GPU timestamp queries (`RenderPassDesc.TimingLabel` and `Device.CreateTimestampQuery`) on Metal, Direct3D 11, Linux OpenGL 3.3 / ES 3.0, WebGPU, and WebGL 2 when supported by the driver (#3112).
