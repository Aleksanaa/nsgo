### Added

- Add `gpu.Device.CreateTextureFromSource`, `gpu.AlphaMode`, `gpu.TextureDesc.GenerateMipmaps` and `core.ImageError` (`core.ImageNetwork`, `core.ImageDecode`) to decode encoded image sources into 2D GPU textures asynchronously with each platform's decoder, including `createImageBitmap` on the web (#2685).
