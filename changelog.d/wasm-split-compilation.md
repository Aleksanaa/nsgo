### Added

- Add post-link WebAssembly splitting (`cmd/nsgo/internal/wasmsplit`), `nsgo.yaml`'s `wasm` configuration (`split`, `mode`: `shared`/`memregs`/`data`, `max_chunk_bytes`, `externalize_data`, `chunks`), and `core.Deferred` / `core.LoadChunk` so large web, mini program and mini game apps split across boot, data and on-demand lazy chunks while staying synchronous with zero overhead on native targets.
