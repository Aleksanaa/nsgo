### Changed

- Reuse a persistent raster worker pool, triangle batch, and per-worker shading contexts across draws on the software GPU device, eliminating steady-state per-draw raster allocations and goroutine startups (#3385 by @houko).
