//go:build !nsgo_noshader && !nsgo_nokage

package gpu

import "github.com/nsgo-dev/nsgo/internal/shader"

// CompileKage compiles a Kage fragment shader into a ShaderModule.
func CompileKage(src string) (*ShaderModule, error) {
	ir, err := shader.CompileFragment([]byte(src))
	if err != nil {
		return nil, Error{Code: ErrShaderCompile, Message: err.Error(), Cause: err}
	}
	return &ShaderModule{
		ir:              ir,
		fragmentEntries: []string{"Fragment"},
		source:          src,
	}, nil
}
