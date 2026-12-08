### Added

- Preload the WebAssembly module and loader in web builds, ship client-decoded `.wasm.gzip`/`.wasm.brotli` copies (`web.compress` in `nsgo.yaml`, default `gzip`) for static hosts without `Content-Encoding` negotiation, and expose loader startup marks via `web.LoadTimings()` (#2688).
