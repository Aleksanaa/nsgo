// Command softgpucache creates a storage-buffer pipeline on the software GPU with a PipelineCache attached and exits non-zero if that fails: linked_test.go runs it without nsgotest's tags, so it links only the shader translators of the host's app builds (#3686).
package main

import (
	"fmt"
	"os"

	"github.com/nsgo-dev/nsgo/gpu"
)

const storageWGSL = `
@group(0) @binding(0) var<storage, read> colors: array<vec4<f32>>;

@vertex
fn vs_main(@location(0) pos: vec3<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return colors[0];
}
`

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	sr := gpu.NewSoftwareRenderer(16, 16, gpu.FormatDepth24Plus)
	defer sr.Close()
	dev := sr.Device()
	dev.SetPipelineCache(gpu.NewMemoryPipelineCache())
	mod, err := gpu.CompileWGSL(storageWGSL)
	if err != nil {
		return fmt.Errorf("compile WGSL: %w", err)
	}
	layout, err := dev.CreateBindGroupLayout(nil, []gpu.BindGroupLayoutEntry{{Binding: 0, Visibility: gpu.StageFragment, Type: gpu.BindingStorageRead}})
	if err != nil {
		return fmt.Errorf("create bind group layout: %w", err)
	}
	if _, err := dev.CreatePipeline(nil, gpu.PipelineDesc{
		Vertex:   gpu.ShaderStage{Module: mod, EntryPoint: "vs_main"},
		Fragment: gpu.ShaderStage{Module: mod, EntryPoint: "fs_main"},
		Layouts:  []*gpu.BindGroupLayout{layout},
		VertexBuffers: []gpu.VertexBufferLayout{{
			Stride:     12,
			Attributes: []gpu.VertexAttribute{{Format: gpu.VertexFloat32x3, Location: 0}},
		}},
		Targets: []gpu.ColorTargetState{{Format: dev.SurfaceFormat()}},
	}); err != nil {
		return fmt.Errorf("create pipeline: %w", err)
	}
	return nil
}
