# Native extensions

Package `nativeext` defines NSGo's versioned in-process native extension ABI (`nsgo_nativeext_entry_v1`, header `nativeext/include/nsgo_nativeext.h`) and desktop dynamic loader for macOS, Windows, and Linux ([#3305](https://github.com/nsgo-dev/nsgo/issues/3305)). It provides a compiled native extension path alongside [NSGo TSX](tsx.md)'s signed packages without WebAssembly or a child process.

## Supported targets and module formats

| Target | Format | Dynamic loader | Host cgo |
| --- | --- | --- | --- |
| `macos_arm64`, `macos_x64` | `.dylib` (`dylib`) | `purego.Dlopen` (`RTLD_NOW \| RTLD_LOCAL`), `purego.Dlsym`, `purego.Dlclose` | `CGO_ENABLED=0` |
| `windows_x64`, `windows_arm64` | `.dll` (`dll`) | `kernel32.dll` `LoadLibraryExW` (`LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR \| LOAD_LIBRARY_SEARCH_DEFAULT_DIRS`), `GetProcAddress`, `FreeLibrary` | `CGO_ENABLED=0` |
| `linux_x64`, `linux_arm64` | `.so` (`so`) | `purego.Dlopen` (`RTLD_NOW \| RTLD_LOCAL`), `purego.Dlsym`, `purego.Dlclose` | `CGO_ENABLED=0` |
| iOS, tvOS, watchOS, Android, Web, HarmonyOS, mini programs | — | Stub returning `nativeext.ErrUnsupported` (`nativeext.Supported == false`) | `CGO_ENABLED=0` |

`RTLD_NOW | RTLD_LOCAL` fails eagerly on unresolved symbols and prevents extensions from polluting the host process's global symbol table. On Windows, `LoadLibraryExW` with `LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | LOAD_LIBRARY_SEARCH_DEFAULT_DIRS` loads peer DLLs from the extension's directory without searching the current working directory.

## Evaluation of dynamic loading mechanisms

| Mechanism | Strengths | Limits and why NSGo does or does not use it |
| --- | --- | --- |
| Go `plugin` (`pkg.go.dev/plugin`) | Native Go types inside Go plugins. | **Rejected as the loader contract.** Unsupported on Windows; requires `CGO_ENABLED=1` on the host (breaking NSGo's cgo-free desktop builds); requires identical Go compiler version, build flags, and shared module dependency graph between host and plugin; cannot unload modules; excludes C/C++/Rust/Zig/Swift extensions. |
| Go `-buildmode=c-shared` | Lets extension authors write extensions in Go that export `nsgo_nativeext_entry_v1`. | **Supported as an extension authoring option (resident only), not as a host requirement.** Building a `c-shared` library requires cgo on the extension author's machine, embeds a second Go runtime and GC into the host process, increases module size, and cannot be safely unloaded with `dlclose`/`FreeLibrary` (must declare `unload_policy: resident` and omit `NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD`). |
| C-ABI shared libraries via `purego` / `syscall` | Keeps the NSGo host strictly `CGO_ENABLED=0` across macOS, Windows, and Linux; toolchain- and language-independent (C, C++, Rust, Zig, Swift `@_cdecl`, or Go `-buildmode=c-shared`); versioned binary contract decoupled from Go internal layouts. | **Chosen contract.** Requires explicit ABI versioning, handle tables, and manual buffer ownership across the C boundary, which `nativeext` standardizes in `nsgo_nativeext.h`. |

## Versioned ABI contract

`nativeext/include/nsgo_nativeext.h` (also embedded via `nativeext.CHeader()`) defines ABI v1 (`ABIMajor = 1`, `ABIMinor = 0`) using fixed-width integer types (`uint32_t`, `uint64_t`, `int32_t`, `uintptr_t`) with zero implicit struct padding on 64-bit desktop targets. Every function crossing the boundary takes only scalar and pointer arguments (no structs by value), ensuring uniform calling conventions across System V AMD64, Win64, and ARM64 with `purego.SyscallN` and `purego.NewCallback`.

### Handshake and compatibility negotiation

1. Before opening any native file, `Host.LoadManifest` / `Host.LoadWithManifest` checks desktop target support, manifest ABI compatibility, required capabilities against `LoadOptions.AllowedCapabilities`, and default verification requirements (`SHA256` digest and/or `Verifier`, unless `LoadOptions.AllowUnverified` is explicitly enabled; `HostOptions.RequireVerifier` enforces a `Verifier` even when a manifest declares `sha256`).
2. `Host` stages a single-pass copy of the source binary (rejecting symlinks and non-regular files) into a host-owned private (`0700`) staging directory (`HostOptions.StagingDir`, or an ephemeral private temp directory cleaned up on `Host.Close`) with read-only permissions (`0500`), verifies the SHA-256 over the copied bytes, and runs any configured `Verifier` against the immutable staged path (`VerificationInfo.Path`, with the original path in `VerificationInfo.SourcePath`).
3. After staging and verification succeed, the host opens the staged copy (`Extension.StagedPath()`), resolves `nsgo_nativeext_entry_v1` (or the manifest's `entry` override), and passes `nsgo_nativeext_handshake_v1` (`struct_size`, `host_abi_major`, `host_abi_minor`, `host_capabilities`) and a zeroed `nsgo_nativeext_descriptor_v1` (with `struct_size` set to the host's descriptor size).
4. **Version rules:** `descriptor.abi_major` must equal `ABIMajor` (1), `descriptor.abi_minor` must be `<= ABIMinor`, and `descriptor.struct_size` must be at least the host's v1 descriptor size. Mismatches return `*ABIMismatchError` (wrapping `ErrABIMismatch`).
5. **Manifest consistency:** When loaded from a manifest, the runtime descriptor's `id`, `abi`, and `required_capabilities` must match the manifest; a binary cannot silently demand capabilities omitted from its manifest (`ErrInvalidDescriptor`).
6. **Capability negotiation:** Granted capabilities equal `(required | optional) & allowed`. Any missing required capability returns `*CapabilityError` (`ErrCapabilityDenied`).

## Opaque handles, memory, and callback ownership

- **No Go values cross the ABI.** Go pointers, interfaces, `*core.Scope`, slices, and runtime-owned types never cross into native code. Cross-boundary identities are monotonic non-zero `uint64` `Handle` values stored in host-owned handle tables.
- **Static callback trampolines.** `nativeext` allocates one fixed process-wide set of six `purego.NewCallback` trampolines (for `log`, `post_engine`, `cancel_task`, `invoke_host`, `create_resource`, and `release_handle`). Every host callback takes `host_handle` as its first argument. This avoids exhausting `purego`/`syscall` callback slots across repeated loads and ensures stale calls from a resident library after `Close` always return `NSGO_NATIVEEXT_ERR_INVALID_HANDLE`.
- **Pinned memory.** `cHostV1` is pinned with `runtime.Pinner` for the lifetime of the loaded module (unpinned only if the module is actually unloaded). Every Go byte slice passed into C (`config`, `method`, `input`, output buffer) is pinned with a call-scoped `runtime.Pinner` before its address is placed inside `cBytesV1` or `cBufferV1`, preventing Go stack growth during re-entrant C-to-Go callbacks from moving buffers out from under native code.
- **Buffer ownership.** Input slices (`nsgo_nativeext_bytes_v1`) are borrowed for the duration of the call; retained data must be copied. Output buffers (`nsgo_nativeext_buffer_v1`) are caller-owned; returning `NSGO_NATIVEEXT_ERR_BUFFER_TOO_SMALL` with `output->len` set to the required byte count causes `Callback.Invoke` and `Extension.Invoke` to reallocate up to 16 MiB and retry once.
- **Resource handles.** Handles created via `host->create_resource` or `ServiceContext.BindHandle` are scoped to their owning extension; cross-extension access returns `ERR_INVALID_HANDLE`. Remaining handles are automatically released in LIFO order on `Deactivate` or `Close`, running both Go `onRelease` hooks and the extension's optional `nsgo_nativeext_release_fn`.

## Threading and engine goroutine scheduling

- **Engine-owned lifecycle and callbacks.** `initialize`, `activate`, `deactivate`, `destroy`, `invoke`, posted `nsgo_nativeext_task_fn` tasks, and `nsgo_nativeext_handler_fn` callbacks run on the NSGo engine goroutine.
- **Background OS threads.** Extensions may call `host->log`, `host->post_engine`, `host->cancel_task`, `host->invoke_host`, and `host->release_handle` from background threads (`pthread`, Win32 threads, Rust/C++ worker pools).
- **`post_engine` and cancellation.** `post_engine` schedules `task_fn` through `core.Scope.Post` (or `HostOptions.Scheduler`) and returns immediately with a `task_id`.
  - Calling `cancel_task(task_id)` before execution removes the task and returns `OK` without invoking `task_fn` (so the caller avoids mutex re-entrancy and reclaims `user_data` directly). If the task already ran or is unknown, `cancel_task` returns `ERR_NOT_FOUND`.
  - Calling `post_engine` when the extension is inactive or its scope is disposed returns `ERR_INVALID_STATE` or `ERR_DISPOSED` immediately without queuing.
  - On `Deactivate()`, `Close()`, or `core.Scope` disposal, all still-pending tasks are drained deterministically by invoking `task_fn` with `NSGO_NATIVEEXT_ERR_CANCELLED` or `NSGO_NATIVEEXT_ERR_DISPOSED` before `destroy()` runs, guaranteeing `user_data` cleanup even if `core.Scope` drops queued closures after disposal.
- **Re-entrancy detection, async dispatch, and bounded timeouts for `invoke_host`.** During every host-to-extension call, `Host` locks the calling OS thread (`runtime.LockOSThread`), records its OS thread ID (`pthread_self` on macOS, `syscall.Gettid` on Linux, `GetCurrentThreadId` on Windows), and tracks active engine-callback depth.
  - Synchronous `invoke_host` calls from that same engine thread run inline without deadlocking.
  - **Recommended pattern for background threads:** use `host->post_engine`, fire-and-forget `NSGO_NATIVEEXT_INVOKE_ASYNC` (when no synchronous output buffer is needed), or register concurrent services with `ServiceOptions{ThreadSafe: true}` so worker threads never block waiting on the engine goroutine.
  - **Bounded synchronous wait timeout:** synchronous calls from background OS threads to engine-bound services (`ServiceOptions.ThreadSafe == false`) marshal onto `Scope.Post` and wait with a bounded timeout (`HostOptions.SyncInvokeTimeout`, defaulting to `DefaultSyncInvokeTimeout`, 5s), unblocking with `ERR_CANCELLED` or `ERR_DISPOSED` if deactivated or disposed, or `NSGO_NATIVEEXT_ERR_TIMEOUT` (`ErrTimeout`) if the timeout expires. On timeout, the pending engine closure is atomically cancelled so it does not execute late or leak bound handles; if the engine thread was inside a native callback when the timeout fired, `Host` logs a wait-cycle warning diagnostic through `HostOptions.Log`.

## Lifecycle and resident restart semantics

```text
Load ──► Loaded ──► Initialize ──► Initialized ──► Activate ──► Active
                                                      ▲            │
                                                      │         Deactivate
                                                      │            ▼
                                                      └────── Deactivated
Any state ──► Close ──► Closed (Resident by default; RestartRequired = true)
```

In-process native unloading (`dlclose` / `FreeLibrary`) is unsafe for most compiled modules: C++ static destructors, thread-local storage, Objective-C classes, Rust global allocators, and Go `-buildmode=c-shared` runtimes can crash the host process if unmapped. Therefore:

- By default, `Close()` deactivates the extension, invokes `destroy()`, permanently invalidates its `host_handle`, cleans up the staged file (deferring via a `.cleanup` marker swept on next host startup if locked on Windows), and leaves the dynamic library mapped (`Status().Resident == true`, `Status().Unloaded == false`, `Status().RestartRequired == true`, `Host.RestartRequired() == true`).
- `Host.ResidentMetrics()` exposes structured resident-mapping state (`ResidentCount`, `ActiveResidentCount`, `ClosedResidentCount`, `TotalResidentLoads`, `UnloadedCount`, `UniqueExtensionIDs`, `UniqueBinaryPaths`, `RestartRequired`, `PendingRestartIDs`, `UpgradedIDs`, and per-mapping `Libraries`) so host applications can surface restart-required UX and monitor accumulated resident mappings across upgrades.
- Because `Host` stages binaries into a private directory before opening, replacing a source binary on disk succeeds without file-lock conflicts even while an older version remains resident; reclaiming the older mapped image still requires restarting the host application (for example via `core.Scope.Restart`). Zero-downtime hot upgrades for arbitrary native plugins require an out-of-process plugin host.
- Unloading is performed only when **all** parties explicitly opt in: `HostOptions.AllowUnload`, `LoadOptions.AllowUnload`, manifest `unload_policy: allow_unload` (when loaded via manifest), and the extension descriptor's `NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD` flag.

## Security and privilege model

- **Host process privileges (non-sandbox model).** Loaded desktop native extensions execute native machine code in the host application's address space with the same OS privileges, file access, network access, environment, and memory visibility as the host process.
- **Capabilities are API-surface gates, not an OS sandbox.** `nativeext.Capability` flags (`log`, `engine_post`, `host_service`, `resources`) enforce access to NSGo's host callback table only. They **cannot** sandbox native code from calling OS APIs or reading host memory directly. For untrusted third-party plugins, use out-of-process isolation (a dedicated plugin process communicating over IPC) or sandboxed [NSGo TSX](tsx.md).
- **Verified loading by default.** `Host` rejects unverified binaries by default unless a SHA-256 digest and/or a custom `Verifier` is configured (explicitly opted out only via `LoadOptions.AllowUnverified: true` for development and tests). Trust roots, code-signing verification (Apple codesign, Authenticode, Ed25519, GPG), user consent prompts, and application-specific permissions remain the host application's responsibility; hosts loading manifests from untrusted sources should set `HostOptions.RequireVerifier: true` alongside `HostOptions.Verifier` so self-declared manifest digests cannot bypass signature verification.
- **TOCTOU-safe default staging.** `Host` copies each source binary (rejecting symlinks) in a single pass into a host-owned `0700` staging directory (`HostOptions.StagingDir` or an ephemeral private temp directory), locks the staged copy to `0500`, verifies SHA-256 over the copied bytes, runs `Verifier` against the immutable staged file (`VerificationInfo.Path`), and passes only the staged path to `dlopen`/`LoadLibraryExW`. Staged files are cleaned up on `Close`, on load failure, and on `Host.Close` (with `.cleanup` marker sweep on startup for Windows locked-DLL recovery).
