//go:build !nsgo_noshader

package gpu

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// TranslateShaderModule translates m's default entry points for the shader
// backends linked into this build without opening a GPU device: the target
// platform's native backends in app builds (MSL on Apple, HLSL on Windows,
// GLSL 3.30 and GLSL ES 3.00 on Linux, GLSL ES 3.00 on Android and mini games,
// and GLSL ES 3.00 and WGSL on the web), or all backends under nsgotest,
// nsgocheck (nsgo test), or nsgo_allshaders. Any translator error or recovered
// panic is recorded on the returned PipelineSources and included in the
// returned error with the backend name.
func TranslateShaderModule(m *ShaderModule) (PipelineSources, error) {
	if m == nil || m.ir == nil {
		return PipelineSources{}, Error{Code: ErrShaderCompile, Message: "missing shader IR for pipeline translation"}
	}
	_, ps := translatePipelineIR(m.ir)
	if err := ps.Err(); err != nil {
		return ps, err
	}
	if !hasPipelineSource(ps) {
		return ps, Error{Code: ErrUnsupported, Message: "no shader backend translator is linked in this build"}
	}
	return ps, nil
}

func compilePipelineArtifacts(dd driver.GPUPipelineDesc) (*driver.GPUPipelineArtifacts, error) {
	if dd.Vertex.IR == nil && dd.Fragment.IR == nil {
		return nil, Error{Code: ErrShaderCompile, Message: "missing shader IR for pipeline compilation"}
	}
	art, ps := translatePipelineStages(dd.Vertex.IR, dd.Fragment.IR)
	if !hasPipelineSource(ps) {
		if err := ps.Err(); err != nil {
			return nil, Error{Code: ErrShaderCompile, Message: err.Error(), Cause: err}
		}
		return nil, Error{Code: ErrShaderCompile, Message: "shader pipeline produced no backend output"}
	}
	return art, nil
}

func hasPipelineSource(ps PipelineSources) bool {
	return ps.MSL != "" || ps.HLSLVertex != "" || ps.HLSLPixel != "" || ps.HLSLCompute != "" ||
		ps.GLSLVertex != "" || ps.GLSLFragment != "" || ps.GLSLCompute != "" ||
		ps.GLESVertex != "" || ps.GLESFragment != "" || ps.GLESCompute != "" || ps.WGSL != ""
}

func translatePipelineIR(prog *shaderir.Program) (*driver.GPUPipelineArtifacts, PipelineSources) {
	return translatePipelineStages(prog, prog)
}

func programHasEntry(p *shaderir.Program) bool {
	return p != nil && (p.VertexFunc.Block != nil || p.FragmentFunc.Block != nil || p.ComputeFunc.Block != nil)
}

func translatePipelineStages(vs, fs *shaderir.Program) (*driver.GPUPipelineArtifacts, PipelineSources) {
	art := &driver.GPUPipelineArtifacts{}
	var ps PipelineSources
	if !programHasEntry(vs) && !programHasEntry(fs) {
		for _, entry := range []struct {
			enabled bool
			name    string
			dst     *error
		}{
			{pipelineMSLEnabled, "MSL", &ps.MSLError},
			{pipelineHLSLEnabled, "HLSL", &ps.HLSLError},
			{pipelineGLSLEnabled, "GLSL", &ps.GLSLError},
			{pipelineGLESEnabled, "GLES", &ps.GLESError},
			{pipelineWGSLEnabled, "WGSL", &ps.WGSLError},
		} {
			if entry.enabled {
				*entry.dst = fmt.Errorf("gpu: %s: missing shader entry point", entry.name)
			}
		}
		return art, ps
	}

	translatePipelineMSL(vs, fs, art, &ps)
	translatePipelineHLSL(vs, fs, art, &ps)
	translatePipelineGLSL(vs, fs, art, &ps)
	translatePipelineGLES(vs, fs, art, &ps)
	translatePipelineWGSL(vs, fs, art, &ps)

	return art, ps
}

func runPipelineBackend(backend string, fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("gpu: %s: panic: %v", backend, r)
		}
	}()
	if err = fn(); err != nil {
		return fmt.Errorf("gpu: %s: %w", backend, err)
	}
	return nil
}
