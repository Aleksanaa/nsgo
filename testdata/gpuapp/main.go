// Command gpuapp mounts a gpu.View with a PipelineCache and compiles a WGSL pipeline:
// linked_test.go checks that each target links only the shader translators its platform can run.
package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/gpu"
)

const triangleWGSL = `
@vertex
fn vs_main(@location(0) pos: vec3<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(1.0, 0.0, 0.0, 1.0);
}
`

func main() {
	mod := gpu.MustCompileWGSL(triangleWGSL)
	cache := gpu.NewMemoryPipelineCache()
	nsgo.Run(func(cx *core.Scope) core.Node {
		return gpu.View(cx, gpu.ViewProps{
			PipelineCache: cache,
			OnReady: func(dev *gpu.Device) {
				_, _ = dev.CreatePipeline(cx, gpu.PipelineDesc{
					Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
					Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
					Targets:  []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
				})
			},
		})
	})
}
