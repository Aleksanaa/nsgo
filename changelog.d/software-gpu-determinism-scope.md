### Fixed

- Document that the software GPU (`gpu.SoftwareRenderer`, headless `GPUReadPixels`) is bit-exact only on one architecture, as fused multiply-add on arm64 and other FMA targets moves a few edge pixels by one level, so cross-architecture goldens need a per-channel tolerance (#3085 by @houko).
