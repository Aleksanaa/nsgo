//go:build !nsgo_noshader && (linux || (js && wasm) || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
)

const pipelineGLESEnabled = true

func translatePipelineGLES(vs, fs *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.GLESError = runPipelineBackend("GLES", func() error {
		glesSrc, err := compileGLSLStages(vs, fs, glsl.GLSLVersionES300)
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

func compileGLSLStages(vs, fs *shaderir.Program, version glsl.GLSLVersion) (glsl.PipelineSource, error) {
	if fs == nil || vs == nil || vs == fs {
		prog := vs
		if prog == nil {
			prog = fs
		}
		src, err := glsl.CompilePipeline(prog, version)
		if err != nil {
			return glsl.PipelineSource{}, err
		}
		if fs == nil {
			src.FragmentSource = ""
		}
		return src, nil
	}
	vSrc, err := glsl.CompilePipeline(vs, version)
	if err != nil {
		return glsl.PipelineSource{}, fmt.Errorf("vertex: %w", err)
	}
	fSrc, err := glsl.CompilePipeline(fs, version)
	if err != nil {
		return glsl.PipelineSource{}, fmt.Errorf("fragment: %w", err)
	}
	out := glsl.PipelineSource{
		VertexSource:   vSrc.VertexSource,
		FragmentSource: fSrc.FragmentSource,
	}
	seenUB := map[string]bool{}
	var nextSlot uint32
	for _, ub := range append(slices.Clone(vSrc.UniformBlocks), fSrc.UniformBlocks...) {
		key := fmt.Sprintf("%d:%d:%s", ub.Group, ub.Binding, ub.BlockName)
		if seenUB[key] {
			continue
		}
		seenUB[key] = true
		ub.Slot = nextSlot
		nextSlot++
		out.UniformBlocks = append(out.UniformBlocks, ub)
	}
	seenSP := map[string]bool{}
	var nextUnit uint32
	for _, sp := range append(slices.Clone(vSrc.SamplerPairs), fSrc.SamplerPairs...) {
		if seenSP[sp.Name] {
			continue
		}
		seenSP[sp.Name] = true
		sp.Unit = nextUnit
		nextUnit++
		out.SamplerPairs = append(out.SamplerPairs, sp)
	}
	return out, nil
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
			HasSampler:     sp.HasSampler,
			TextureType:    int(sp.TextureType),
			Comparison:     sp.Comparison,
		}
	}
	return out
}
