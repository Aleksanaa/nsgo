//go:build !nsgo_noshader && !linux && !(js && wasm) && !nsgotest && !nsgocheck && !nsgo_allshaders

package gpu

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

const pipelineGLESEnabled = false

func translatePipelineGLES(*shaderir.Program, *shaderir.Program, *driver.GPUPipelineArtifacts, *PipelineSources) {
}
