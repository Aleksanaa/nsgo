//go:build !nsgo_noshader && (!linux || android) && !nsgotest && !nsgocheck && !nsgo_allshaders

package gpu

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

const pipelineGLSLEnabled = false

func translatePipelineGLSL(*shaderir.Program, *shaderir.Program, *driver.GPUPipelineArtifacts, *PipelineSources) {
}
