### Fixed

- Lower WGSL `arrayLength` on Metal via a dedicated `__nsgo_buffer_sizes` constant buffer populated from bound storage buffer byte lengths instead of `sizeof(...)`, and lower struct-embedded runtime-sized storage arrays in HLSL compute shaders via raw `ByteAddressBuffer`/`RWByteAddressBuffer` `GetDimensions` instead of `0u` (#3867).
