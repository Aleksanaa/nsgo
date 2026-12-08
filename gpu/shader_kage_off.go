//go:build !nsgo_noshader && nsgo_nokage

package gpu

// CompileKage reports ErrUnsupported when built with nsgo_nokage.
func CompileKage(string) (*ShaderModule, error) {
	return nil, Error{Code: ErrUnsupported, Message: "runtime Kage shader compilation is disabled in this build; precompile with nsgo shader and load with gpu.LoadShaderIR"}
}
