### Fixed

- Evict offscreen `CALayer` backing stores, viewport-clip oversized text layers at 3x scale, and gate canvas `drawsAsynchronously` by paint frequency and static layer caching on iOS (#3838).
