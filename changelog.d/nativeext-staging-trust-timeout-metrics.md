### Security

- Stage desktop `nativeext` binaries by default into a host-owned private (`0700`) directory with `0500` staged permissions, rejecting symlinks and verifying SHA-256 and `Verifier` against the immutable staged copy before `dlopen`/`LoadLibraryExW` to eliminate load-time filesystem TOCTOU races (#3820).
- Clarify `nativeext`'s non-sandbox in-process privilege boundary (`Capability` flags are API-surface gates only) and add `HostOptions.RequireVerifier` alongside default rejection of unverified extension loads (#3817).

### Added

- Add bounded timeouts (`HostOptions.SyncInvokeTimeout`, `StatusTimeout` / `ErrTimeout`, wait-cycle diagnostics) and non-blocking `NSGO_NATIVEEXT_INVOKE_ASYNC` dispatch for cross-thread `invoke_host` calls in `nativeext` (#3818).
- Add `Host.ResidentMetrics()` (`ResidentMetrics`, `ResidentLibraryInfo`) and `Extension.StagedPath()` to report resident shared-library counts, unique paths/IDs, upgraded IDs, and pending-restart state (#3819).
