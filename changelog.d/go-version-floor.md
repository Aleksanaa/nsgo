### Changed

- Build NSGo with Go 1.27.4 or later: an app that declares it selects it through `GOTOOLCHAIN` unless that names a fixed toolchain, and an app whose `go.mod` names an older Go raises it once with `go get` or `go mod tidy` (#3006 by @Laotree).
