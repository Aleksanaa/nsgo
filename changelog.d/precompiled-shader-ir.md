### Added

- Add `nsgo shader` to precompile Kage and WGSL shaders into compact binary IR (`.nsgoir`) loaded via `core.LoadShaderIR`/`core.MustLoadShaderIR` and `gpu.LoadShaderIR`/`gpu.MustLoadShaderIR`, and automatically omit runtime Kage parsing (`nsgo_nokage`) from release builds that do not compile Kage source so web builds do not link `go/parser`, `go/ast` or `go/scanner` (#2919).
