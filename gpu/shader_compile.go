//go:build !nsgo_noshader

package gpu

import "github.com/nsgo-dev/nsgo/internal/shader/wgsl"

// CompileShader compiles desc.Source as [CompileWGSL] does, recording desc.Label
// in nsgodev/nsgotest builds only.
func CompileShader(desc ShaderDesc) (*ShaderModule, error) {
	m, err := CompileWGSL(desc.Source)
	if err != nil {
		return nil, err
	}
	m.label = debugLabel(desc.Label)
	return m, nil
}

// CompileWGSL parses a WGSL 3D or compute module, type-checking and lowering
// its default entry points into portable shader IR. Other entry points are
// lowered when selected by a pipeline.
//
// The compiler accepts up to 256 KiB of source, including comments,
// whitespace and unused declarations. This bounds the input to compilation
// while leaving room for composed shader libraries. WGSL view shaders and
// effects compiled with core.CompileWGSL retain their 64 KiB limit.
func CompileWGSL(src string) (*ShaderModule, error) {
	p, err := wgsl.CompilePipeline(src)
	if err != nil {
		return nil, Error{Code: ErrShaderCompile, Message: err.Error(), Cause: err}
	}
	return &ShaderModule{
		ir:              p.IR,
		vertexEntries:   p.VertexEntries,
		fragmentEntries: p.FragmentEntries,
		computeEntries:  p.ComputeEntries,
		selectEntries:   p.SelectEntries,
		source:          src,
	}, nil
}

// MustCompileWGSL is like [CompileWGSL] but panics if compilation fails.
func MustCompileWGSL(src string) *ShaderModule {
	m, err := CompileWGSL(src)
	if err != nil {
		panic(err)
	}
	return m
}
