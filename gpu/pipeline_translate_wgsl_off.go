//go:build !nsgo_noshader && !(js && wasm && !nsgominiprogram && !nsgoharmony) && !nsgotest && !nsgocheck && !nsgo_allshaders

package gpu

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

const pipelineWGSLEnabled = false

func translatePipelineWGSL(*shaderir.Program, *shaderir.Program, *driver.GPUPipelineArtifacts, *PipelineSources) {
}
