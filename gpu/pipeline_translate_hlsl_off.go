//go:build !nsgo_noshader && !windows && !nsgotest && !nsgocheck && !nsgo_allshaders

package gpu

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

const pipelineHLSLEnabled = false

func translatePipelineHLSL(*shaderir.Program, *shaderir.Program, *driver.GPUPipelineArtifacts, *PipelineSources) {
}
