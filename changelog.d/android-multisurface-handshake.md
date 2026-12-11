### Added

- Add an Android startup protocol version, engine ID, and feature-bitmap handshake (`ENGINE_HANDSHAKE` / `EXT_ENGINE_HANDSHAKE`) with compatibility negotiation, legacy v1 degradation, deterministic incompatible-version rejection, and 64-bit generation fencing on surface events (#3810).
- Support attaching new and multiple independent `NsgoView` surfaces (`SurfaceAttach` / `destroySurface`) to a live `NsgoEngine` with surface-tagged frame routing and isolated teardown (#3808, #3762).
- Add opt-in `PreserveState` checkpoint/restore on `core.WebView` (non-sensitive navigation history only, excluding `Incognito` views and form state) and `core.Video` (playback position, rate, and play state) across Android surface detach and reattach with safe fallback to `Source` (#3809).

### Fixed

- Release `NsgoEngine`'s retained strong references to detached `NsgoView` and `Activity` instances (including on the stderr logger thread) and move process-wide service dispatch onto an application-context handler so destroyed Activities are garbage-collected while the engine continues running (#3807, #3762).
