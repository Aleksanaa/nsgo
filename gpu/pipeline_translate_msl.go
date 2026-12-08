//go:build !nsgo_noshader && (darwin || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
)

const pipelineMSLEnabled = true

func translatePipelineMSL(prog *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.MSLError = runPipelineBackend("MSL", func() error {
		mslSrc, err := msl.CompilePipeline(prog)
		if err != nil {
			return err
		}
		if mslSrc.Source == "" {
			return fmt.Errorf("empty shader output")
		}
		ps.MSL = mslSrc.Source
		art.MSLSource = mslSrc.Source
		art.MSLVertexEntry = mslSrc.VertexEntry
		art.MSLFragmentEntry = mslSrc.FragmentEntry
		if len(mslSrc.Slots) > 0 {
			art.MSLSlots = make([]driver.GPUPipelineBindingSlot, len(mslSrc.Slots))
			for i, s := range mslSrc.Slots {
				art.MSLSlots[i] = driver.GPUPipelineBindingSlot{
					Group:   s.Group,
					Binding: s.Binding,
					Kind:    uint8(s.Kind),
					Slot:    s.Slot,
				}
			}
		}
		return nil
	})
}
