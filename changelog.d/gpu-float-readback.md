### Added

- Read back `RGBA16Float` and `RGB10A2Unorm` textures, and `RGBA32Float`, `R32Float` and `RG11B10Float` ones where the device creates them, with `gpu.Device.ReadTexture` on Metal and OpenGL in the software GPU's byte layout, which Direct3D 11 already returned, so HDR frames rendered with `gpu.NewHardwareRenderer` read back as they do on `gpu.NewSoftwareRenderer` (#3606 by @houko).
