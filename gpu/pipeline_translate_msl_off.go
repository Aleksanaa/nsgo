//go:build !nsgo_noshader && !darwin && !nsgotest && !nsgocheck && !nsgo_allshaders

package gpu

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

const pipelineMSLEnabled = false

func translatePipelineMSL(*shaderir.Program, *shaderir.Program, *driver.GPUPipelineArtifacts, *PipelineSources) {
}
