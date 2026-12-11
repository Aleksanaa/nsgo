//go:build !nsgo_noshader && (windows || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
)

const pipelineHLSLEnabled = true

func translatePipelineHLSL(vs, fs *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.HLSLError = runPipelineBackend("HLSL", func() error {
		if fs == nil || vs == nil || vs == fs {
			prog := vs
			if prog == nil {
				prog = fs
			}
			hlslSrc, err := hlsl.CompilePipeline(prog)
			if err != nil {
				return err
			}
			if hlslSrc.VertexSource == "" && hlslSrc.PixelSource == "" && hlslSrc.ComputeSource == "" {
				return fmt.Errorf("empty shader output")
			}
			ps.HLSLVertex = hlslSrc.VertexSource
			ps.HLSLCompute = hlslSrc.ComputeSource
			art.HLSLVertexSource = hlslSrc.VertexSource
			art.HLSLVertexEntry = hlslSrc.VertexEntry
			if fs != nil {
				ps.HLSLPixel = hlslSrc.PixelSource
				art.HLSLPixelSource = hlslSrc.PixelSource
				art.HLSLPixelEntry = hlslSrc.PixelEntry
			}
			art.HLSLRegisters = convertHLSLRegisters(hlslSrc.Registers)
			return nil
		}
		vsSrc, err := hlsl.CompilePipeline(vs)
		if err != nil {
			return fmt.Errorf("vertex: %w", err)
		}
		fsSrc, err := hlsl.CompilePipeline(fs)
		if err != nil {
			return fmt.Errorf("fragment: %w", err)
		}
		if vsSrc.VertexSource == "" && fsSrc.PixelSource == "" {
			return fmt.Errorf("empty shader output")
		}
		ps.HLSLVertex = vsSrc.VertexSource
		ps.HLSLPixel = fsSrc.PixelSource
		art.HLSLVertexSource = vsSrc.VertexSource
		art.HLSLPixelSource = fsSrc.PixelSource
		art.HLSLVertexEntry = vsSrc.VertexEntry
		art.HLSLPixelEntry = fsSrc.PixelEntry
		art.HLSLRegisters = convertHLSLRegisters(vsSrc.Registers)
		art.HLSLPixelRegisters = convertHLSLRegisters(fsSrc.Registers)
		return nil
	})
}

func convertHLSLRegisters(in []hlsl.RegisterBinding) []driver.GPUPipelineBindingSlot {
	if len(in) == 0 {
		return nil
	}
	out := make([]driver.GPUPipelineBindingSlot, len(in))
	for i, r := range in {
		out[i] = driver.GPUPipelineBindingSlot{
			Group:   r.Group,
			Binding: r.Binding,
			Kind:    uint8(r.Kind),
			Slot:    r.Register,
		}
	}
	return out
}
