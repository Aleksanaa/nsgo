//go:build !nsgo_noshader && (windows || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
)

const pipelineHLSLEnabled = true

func translatePipelineHLSL(prog *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.HLSLError = runPipelineBackend("HLSL", func() error {
		hlslSrc, err := hlsl.CompilePipeline(prog)
		if err != nil {
			return err
		}
		if hlslSrc.VertexSource == "" && hlslSrc.PixelSource == "" && hlslSrc.ComputeSource == "" {
			return fmt.Errorf("empty shader output")
		}
		ps.HLSLVertex = hlslSrc.VertexSource
		ps.HLSLPixel = hlslSrc.PixelSource
		ps.HLSLCompute = hlslSrc.ComputeSource
		art.HLSLVertexSource = hlslSrc.VertexSource
		art.HLSLPixelSource = hlslSrc.PixelSource
		art.HLSLVertexEntry = hlslSrc.VertexEntry
		art.HLSLPixelEntry = hlslSrc.PixelEntry
		if len(hlslSrc.Registers) > 0 {
			art.HLSLRegisters = make([]driver.GPUPipelineBindingSlot, len(hlslSrc.Registers))
			for i, r := range hlslSrc.Registers {
				art.HLSLRegisters[i] = driver.GPUPipelineBindingSlot{
					Group:   r.Group,
					Binding: r.Binding,
					Kind:    uint8(r.Kind),
					Slot:    r.Register,
				}
			}
		}
		return nil
	})
}
