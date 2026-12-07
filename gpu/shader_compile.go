//go:build !nsgo_noshader

package gpu

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/shader"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// ShaderModule is a portable compiled WGSL or Kage shader module ready to be attached to one or more Pipelines or ComputePipelines.
type ShaderModule struct {
	label           string
	ir              *shaderir.Program
	vertexEntries   []string
	fragmentEntries []string
	computeEntries  []string
	selectEntries   func(vertex, fragment, compute string) (*shaderir.Program, error)
	source          string
}

// Label returns the shader module's debug label (always empty in release builds).
func (m *ShaderModule) Label() string {
	if m == nil {
		return ""
	}
	return m.label
}

// HasVertexEntry reports whether m defines a @vertex entry point named name
// (or any vertex entry point when name is empty).
func (m *ShaderModule) HasVertexEntry(name string) bool {
	if m == nil || m.ir == nil || m.ir.VertexFunc.Block == nil {
		return false
	}
	if name == "" {
		return true
	}
	return slices.Contains(m.vertexEntries, name) || m.ir.VertexEntry == name
}

// HasFragmentEntry reports whether m defines a @fragment entry point named name
// (or any fragment entry point when name is empty).
func (m *ShaderModule) HasFragmentEntry(name string) bool {
	if m == nil || m.ir == nil || m.ir.FragmentFunc.Block == nil {
		return false
	}
	if name == "" {
		return true
	}
	return slices.Contains(m.fragmentEntries, name) || m.ir.FragmentEntry == name
}

// HasComputeEntry reports whether m defines a @compute entry point named name (or any compute entry point when name is empty).
func (m *ShaderModule) HasComputeEntry(name string) bool {
	if m == nil || m.ir == nil || m.ir.ComputeFunc.Block == nil {
		return false
	}
	if name == "" {
		return true
	}
	return slices.Contains(m.computeEntries, name) || m.ir.ComputeEntry == name
}

// WorkgroupSize returns the @workgroup_size(X, Y, Z) of m's first compute
// entry point, or [0, 0, 0] if m has no compute entry point.
func (m *ShaderModule) WorkgroupSize() [3]uint32 {
	if m == nil || m.ir == nil {
		return [3]uint32{}
	}
	return m.ir.ComputeFunc.WorkgroupSize
}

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
