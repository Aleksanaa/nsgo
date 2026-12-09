### Changed

- Require Go 1.27.5 (#3546): an app that declares this floor selects it automatically through `GOTOOLCHAIN`; if `GOTOOLCHAIN` names a fixed toolchain, install and select Go 1.27.5 or later. Raise an older `go` line in the app's `go.mod` once with `go get` or `go mod tidy` when updating NSGo.
