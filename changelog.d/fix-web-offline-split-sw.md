### Fixed

- Web offline builds with `web.compress: brotli` now include both `.brotli` and uncompressed `.wasm`/`.nsgd` fallbacks in `nsgo-sw.js` for split boot, lazy, and data chunks, and `web.offline` now honors `Precaches("chunks/<name>")` so `web.offline: true` precaches lazy chunks unless configured as runtime-cached (#3845).
- Persist each release's offline manifest inside its versioned CacheStorage bucket during service worker install so an older active worker still verifies SRI and populates a waiting release's cache on multi-tab rollouts (#3845).
- Classify stale-deploy lazy chunk 404 and non-WASM responses against fresh `nsgo.json` as `ChunkVersionMismatchError` (`core.ChunkVersionMismatchError` / `core.ErrChunkVersionMismatch`) so web apps can prompt a clean reload (#3845).
