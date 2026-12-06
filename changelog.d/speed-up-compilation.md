### Changed

- Speed up `nsgo` compilation, dev hot reloads and checks by decoupling `cmd/nsgo` from `core`, caching license classification, catalog checks, `go env` and `actool` lookups, unifying `go list` passes, optimizing generated i18n catalogs, and parallelizing universal builds and host checks (by @oneo-me).
