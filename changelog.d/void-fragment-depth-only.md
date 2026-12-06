### Added

- Allow void `@fragment` entry points for depth-only alpha-discard pipelines across all shader backends and `GPUSoftwareDevice`, omitting synthetic default color targets on WebGPU when `Targets` is empty and `DepthStencil` is set (#3290).
