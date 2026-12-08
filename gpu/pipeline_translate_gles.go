//go:build !nsgo_noshader && (linux || (js && wasm) || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

const pipelineGLESEnabled = true

func translatePipelineGLES(prog *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.GLESError = runPipelineBackend("GLES", func() error {
		glesSrc, err := glsl.CompilePipeline(prog, glsl.GLSLVersionES300)
		if err != nil {
			return err
		}
		if glesSrc.VertexSource == "" && glesSrc.FragmentSource == "" && glesSrc.ComputeSource == "" {
			return fmt.Errorf("empty shader output")
		}
		ps.GLESVertex = glesSrc.VertexSource
		ps.GLESFragment = glesSrc.FragmentSource
		ps.GLESCompute = glesSrc.ComputeSource
		art.GLESVertexSource = glesSrc.VertexSource
		art.GLESFragmentSource = glesSrc.FragmentSource
		art.GLESUniformBlocks = convertGLSLUniformBlocks(glesSrc.UniformBlocks)
		art.GLESSamplerPairs = convertGLSLSamplerPairs(glesSrc.SamplerPairs)
		return nil
	})
}

func convertGLSLUniformBlocks(in []glsl.UniformBlockSlot) []driver.GPUPipelineUniformBlock {
	if len(in) == 0 {
		return nil
	}
	out := make([]driver.GPUPipelineUniformBlock, len(in))
	for i, u := range in {
		out[i] = driver.GPUPipelineUniformBlock{
			Group:     u.Group,
			Binding:   u.Binding,
			BlockName: u.BlockName,
			Slot:      u.Slot,
		}
	}
	return out
}

func convertGLSLSamplerPairs(in []glsl.SamplerPair) []driver.GPUPipelineSamplerPair {
	if len(in) == 0 {
		return nil
	}
	out := make([]driver.GPUPipelineSamplerPair, len(in))
	for i, sp := range in {
		out[i] = driver.GPUPipelineSamplerPair{
			Name:           sp.Name,
			Unit:           sp.Unit,
			TextureGroup:   sp.TextureGroup,
			TextureBinding: sp.TextureBinding,
			SamplerGroup:   sp.SamplerGroup,
			SamplerBinding: sp.SamplerBinding,
		}
	}
	return out
}
