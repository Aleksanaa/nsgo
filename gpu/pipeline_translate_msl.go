//go:build !nsgo_noshader && (darwin || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
)

const pipelineMSLEnabled = true

func translatePipelineMSL(vs, fs *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.MSLError = runPipelineBackend("MSL", func() error {
		if fs == nil || vs == nil || vs == fs {
			prog := vs
			if prog == nil {
				prog = fs
			}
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
			if fs != nil {
				art.MSLFragmentEntry = mslSrc.FragmentEntry
			}
			art.MSLSlots = convertMSLSlots(mslSrc.Slots)
			art.MSLBufferSizesSlot = mslSrc.BufferSizesSlot
			art.MSLBufferSizeBindings = convertMSLSlots(mslSrc.BufferSizeBindings)
			return nil
		}
		vsSrc, err := msl.CompilePipeline(vs)
		if err != nil {
			return fmt.Errorf("vertex: %w", err)
		}
		fsSrc, err := msl.CompilePipeline(fs)
		if err != nil {
			return fmt.Errorf("fragment: %w", err)
		}
		if vsSrc.Source == "" || fsSrc.Source == "" {
			return fmt.Errorf("empty shader output")
		}
		ps.MSL = vsSrc.Source
		art.MSLSource = vsSrc.Source
		art.MSLFragmentSource = fsSrc.Source
		art.MSLVertexEntry = vsSrc.VertexEntry
		art.MSLFragmentEntry = fsSrc.FragmentEntry
		art.MSLSlots = convertMSLSlots(vsSrc.Slots)
		art.MSLFragmentSlots = convertMSLSlots(fsSrc.Slots)
		art.MSLBufferSizesSlot = vsSrc.BufferSizesSlot
		art.MSLBufferSizeBindings = convertMSLSlots(vsSrc.BufferSizeBindings)
		art.MSLFragmentBufferSizesSlot = fsSrc.BufferSizesSlot
		art.MSLFragmentBufferSizeBindings = convertMSLSlots(fsSrc.BufferSizeBindings)
		return nil
	})
}

func convertMSLSlots(in []msl.BindingSlot) []driver.GPUPipelineBindingSlot {
	if len(in) == 0 {
		return nil
	}
	out := make([]driver.GPUPipelineBindingSlot, len(in))
	for i, s := range in {
		out[i] = driver.GPUPipelineBindingSlot{
			Group:   s.Group,
			Binding: s.Binding,
			Kind:    uint8(s.Kind),
			Slot:    s.Slot,
		}
	}
	return out
}
