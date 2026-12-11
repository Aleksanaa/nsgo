//go:build !nsgo_noshader && ((js && wasm && !nsgominiprogram && !nsgoharmony) || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/wgsl"
)

const pipelineWGSLEnabled = true

func translatePipelineWGSL(vs, fs *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.WGSLError = runPipelineBackend("WGSL", func() error {
		if fs == nil || vs == nil || vs == fs {
			prog := vs
			if prog == nil {
				prog = fs
			}
			wgslSrc, err := wgsl.CompilePipeline(prog)
			if err != nil {
				return err
			}
			if wgslSrc == "" {
				return fmt.Errorf("empty shader output")
			}
			ps.WGSL = wgslSrc
			art.WGSLSource = wgslSrc
			return nil
		}
		vsSrc, err := wgsl.CompilePipeline(vs)
		if err != nil {
			return fmt.Errorf("vertex: %w", err)
		}
		fsSrc, err := wgsl.CompilePipeline(fs)
		if err != nil {
			return fmt.Errorf("fragment: %w", err)
		}
		if vsSrc == "" || fsSrc == "" {
			return fmt.Errorf("empty shader output")
		}
		ps.WGSL = vsSrc
		art.WGSLSource = vsSrc
		art.WGSLFragmentSource = fsSrc
		return nil
	})
}
