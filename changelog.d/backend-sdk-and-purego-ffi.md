### Added

- Document the near-term Backend SDK maintenance boundary, separation from `nativeext`, and prerequisites for a future `experimental` Backend SDK (`docs/architecture/backend-sdk.md`) with headless contract and decoupling tests in `nsgotest/backend_sdk_boundary_test.go` (#3769).
- Formalize the measurement-driven Pure Go First exception gate and `purego`/`syscall` FFI safety checklist (`docs/architecture/pure-go-ffi.md`) alongside automated ABI layout, GC pinning, autorelease-pool thread-affinity, and cross-thread callback lifetime tests in `internal/platform/apple/ffi_lifecycle_test.go` and `nativeext/ffi_abi_test.go` (#3770).
