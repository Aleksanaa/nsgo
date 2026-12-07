---
title: Native extensions
description: Load compiled desktop native extensions in-process through NSGo's versioned C ABI.
group: Toolchain
order: 61
---

Desktop NSGo apps on macOS, Windows, and Linux can load compiled native extensions into the host process at runtime through package `nativeext`. It complements [NSGo TSX](extensions.md#plugins) (signed, sandboxed packages) and [`nsgo-natives.yaml`](native-libraries.md) (compile-time bundled libraries) when a desktop app needs runtime-loaded native plugins without WebAssembly or a child process.

On iOS, tvOS, watchOS, Android, the web, HarmonyOS, and mini programs, `nativeext` builds cleanly with `nativeext.Supported == false` and returns `nativeext.ErrUnsupported`.

## Supported targets and formats

| Target | Library format | Host loader (`CGO_ENABLED=0`) |
| --- | --- | --- |
| `macos_arm64`, `macos_x64` | `.dylib` (`dylib`) | `purego.Dlopen` (`RTLD_NOW \| RTLD_LOCAL`) |
| `windows_x64`, `windows_arm64` | `.dll` (`dll`) | `LoadLibraryExW` (`LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR \| LOAD_LIBRARY_SEARCH_DEFAULT_DIRS`) |
| `linux_x64`, `linux_arm64` | `.so` (`so`) | `purego.Dlopen` (`RTLD_NOW \| RTLD_LOCAL`) |

## Security and trust model

Native extensions run in-process with the **host application's OS privileges**:

- Capability declarations (`log`, `engine_post`, `host_service`, `resources`) govern access to NSGo's host callback table only; they **do not** sandbox OS calls made by native code.
- Before any native binary is opened, `nativeext` requires a matching SHA-256 digest or a custom `Verifier` callback (unless `AllowUnverified: true` is set explicitly for development).
- Trust roots, signature verification, user consent, and application-specific permissions remain the host application's responsibility. Use [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) when you need a sandbox.

## Extension manifest (`nsgo-extension.yaml`)

Write extension manifests in YAML. Unknown fields are refused before any native code is loaded:

```yaml
schema_version: 1
id: com.example.wordcount
name: Word Count
version: 0.1.0
abi:
  major: 1
  minor: 0
entry: nsgo_nativeext_entry_v1   # optional default
unload_policy: resident          # "resident" (default) or "allow_unload"
capabilities:
  required: [host_service]
  optional: [log]
targets:
  macos_arm64:
    path: lib/macos-arm64/libwordcount.dylib
    format: dylib
    sha256: "<64 lowercase hex digits>"
    signature: "<optional signature metadata for Verifier>"
  windows_x64:
    path: lib/windows-x64/wordcount.dll
    sha256: "<64 lowercase hex digits>"
  linux_x64:
    path: lib/linux-x64/libwordcount.so
    sha256: "<64 lowercase hex digits>"
```

## Loading an extension and exposing host extension points

Create a `nativeext.Host` bound to your app's `*core.Scope`. Engine-bound services and extension callbacks run on the NSGo engine goroutine, and disposing the scope automatically deactivates and closes every loaded extension:

```go
host := nativeext.NewHost(cx, nativeext.HostOptions{
	Verifier: verifyExtensionSignature,
})

// Expose a command extension point whose callback is owned via an opaque handle.
_ = host.RegisterService("app.commands", "register", nativeext.ServiceOptions{},
	func(sctx *nativeext.ServiceContext, req nativeext.ServiceRequest) ([]byte, error) {
		_, cb, err := sctx.BindHandle(func() {
			// Automatically called on Deactivate or Close to remove the command.
		})
		if err != nil {
			return nil, err
		}
		registerCommand(req.Payload, cb)
		return nil, nil
	},
)

ext, err := host.LoadManifest(ctx, manifestPath, nativeext.LoadOptions{
	AllowedCapabilities: nativeext.CapLog | nativeext.CapHostService,
})
if err != nil {
	return err
}
if err := ext.Initialize(nil); err != nil {
	return err
}
if err := ext.Activate(); err != nil {
	return err
}
```

Keep rendering and view lifecycle under host control: extensions register declarative UI contribution data and command callbacks through host services, and your NSGo app renders them with ordinary `core` and `ui` components. See [`examples/nativeext`](https://github.com/nsgo-dev/nsgo/tree/main/examples/nativeext) for a complete runnable host and C plugin example.

## Lifecycle and restart semantics

Extensions progress through `Loaded → Initialized → Active ↔ Deactivated → Closed`:

- `Deactivate()` invokes the extension's `deactivate` callback, drains pending `post_engine` tasks with `NSGO_NATIVEEXT_ERR_CANCELLED`, and releases all bound handles in LIFO order.
- `Close()` deactivates if active, invokes `destroy`, and permanently invalidates the extension's opaque `host_handle`.
- By default, closed modules remain **resident** in process memory until application exit (`ext.Status().Resident == true`, `ext.Status().RestartRequired == true`, `host.RestartRequired() == true`), because `dlclose`/`FreeLibrary` is unsafe for C++, Rust, Objective-C, and Go `-buildmode=c-shared` runtimes. Prompt the user to restart the app (or call `cx.Restart()`) when upgrading or removing a resident module.
- Explicit unloading occurs only when `HostOptions.AllowUnload`, `LoadOptions.AllowUnload`, manifest `unload_policy: allow_unload`, and the extension's `NSGO_NATIVEEXT_FLAG_SAFE_UNLOAD` flag all opt in.

## Authoring a native extension

Include `nativeext/include/nsgo_nativeext.h` (also returned by `nativeext.CHeader()`) and export `nsgo_nativeext_entry_v1`:

- Extensions can be written in C, C++, Rust (`#[repr(C)]`), Zig, Swift (`@_cdecl`), or Go (`-buildmode=c-shared` with `unload_policy: resident`).
- Never pass or retain Go pointers or `core.Scope` values; interact with the host solely through `nsgo_nativeext_host_v1` and opaque `uint64_t` handles.
- Background OS threads may call `host->log`, `host->post_engine`, `host->cancel_task`, `host->invoke_host`, and `host->release_handle`. Do not block the engine thread waiting on a background thread that performs a synchronous engine-bound `host->invoke_host` call; use `host->post_engine` instead.
- Go's standard `plugin` package is intentionally not used because it lacks Windows support, requires `CGO_ENABLED=1`, and couples plugins to the host's exact Go toolchain and dependency graph.
