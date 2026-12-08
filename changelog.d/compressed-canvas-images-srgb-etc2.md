### Added

- Support sRGB ETC2 texture formats (`gpu.FormatETC2RGB8UnormSRGB`, `gpu.FormatETC2RGBA8UnormSRGB`) and per-device compressed texture uploads across `gpu` backends (#2684).
- Support GPU-compressed textures (`core.ImageSource.Compressed`, `core.CompressedImage`, and KTX2 containers in `ImageSource.Data` / `URI`) for `core.Image`, `core.Canvas` (`DrawImage*`, `DrawAtlas`, `DrawVertices`), `core.Shader`, and `gpu.Device.CreateTextureFromImage`, with native GPU uploads on supported backends and cached one-time CPU decode fallback elsewhere (#2684).
