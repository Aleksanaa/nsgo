### Fixed

- Emit executable zero-initialization for `shaderir.Init` and local declarations in GLSL, HLSL, and WGSL pipeline shaders, implement HLSL `textureDimensions` for all texture kinds, fix GLSL/MSL/WGSL storage-texture codegen, transpose HLSL rectangular matrix constructors and column indexing, and reject `matCx2` types in uniform buffers where std140/cbuffer layouts diverge (#3866, #3868, #3869).
