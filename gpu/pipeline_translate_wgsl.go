//go:build !nsgo_noshader && ((js && wasm && !nsgominiprogram && !nsgoharmony) || nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/wgsl"
)

const pipelineWGSLEnabled = true

func translatePipelineWGSL(prog *shaderir.Program, art *driver.GPUPipelineArtifacts, ps *PipelineSources) {
	ps.WGSLError = runPipelineBackend("WGSL", func() error {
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
	})
}
