//go:build !nsgo_noshader && (nsgotest || nsgocheck || nsgo_allshaders)

package gpu

import "testing"

func TestAllPipelineTranslatorsEnabled(t *testing.T) {
	if !pipelineMSLEnabled || !pipelineHLSLEnabled || !pipelineGLSLEnabled || !pipelineGLESEnabled || !pipelineWGSLEnabled {
		t.Fatalf("expected all pipeline translators enabled in test/all-shaders build: msl=%t hlsl=%t glsl=%t gles=%t wgsl=%t",
			pipelineMSLEnabled, pipelineHLSLEnabled, pipelineGLSLEnabled, pipelineGLESEnabled, pipelineWGSLEnabled)
	}
}
