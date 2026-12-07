package driver

import (
	"bytes"
	"fmt"
	"math"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// rasterLitSrc is a small lit shader of the shape 3D renderers use: a loop over lights in a uniform array, a helper function per light, and float constants throughout.
const rasterLitSrc = `
struct Light { dir: vec4<f32>, color: vec4<f32> }
struct Uniforms { lights: array<Light, 8>, ambient: vec4<f32> }
@group(0) @binding(0) var<uniform> u: Uniforms;

struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) normal: vec3<f32>,
	@location(1) tint: vec3<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec3<f32>, @location(1) normal: vec3<f32>) -> VOut {
	var o: VOut;
	o.pos = vec4<f32>(pos.xy, pos.z, 1.0);
	o.normal = normal;
	o.tint = vec3<f32>(pos.x * 0.5 + 0.5, pos.y * 0.5 + 0.5, 0.25);
	return o;
}

fn shade(n: vec3<f32>, l: Light) -> vec3<f32> {
	let d = max(dot(n, normalize(l.dir.xyz)), 0.0);
	let spec = pow(d, 16.0) * 0.25;
	return l.color.rgb * (d * 0.8 + spec);
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	let n = normalize(in.normal);
	var c = u.ambient.rgb * in.tint;
	for (var i = 0; i < 8; i = i + 1) {
		c = c + shade(n, u.lights[i]) * in.tint;
	}
	return vec4<f32>(c / (c + vec3<f32>(1.0, 1.0, 1.0)), 0.6);
}
`

// rasterLitScene returns two draws' vertices (position, normal): a wavy grid of grid*grid cells, depth-tested and depth-written, then a fan of large overlapping triangles drawn blended over it, whose result depends on the order triangles reach each pixel.
func rasterLitScene(grid int) (gridVerts, fanVerts []float32) {
	vert := func(out []float32, x, y float32) []float32 {
		z := 0.5 + 0.25*float32(math.Sin(float64(3*x))*math.Cos(float64(2*y)))
		nx := float32(-0.75 * math.Cos(float64(3*x)) * math.Cos(float64(2*y)))
		ny := float32(0.5 * math.Sin(float64(3*x)) * math.Sin(float64(2*y)))
		return append(out, x, y, z, nx, ny, 1)
	}
	step := 2 / float32(grid)
	for j := range grid {
		for i := range grid {
			x0, y0 := -1+float32(i)*step, -1+float32(j)*step
			x1, y1 := x0+step, y0+step
			gridVerts = vert(gridVerts, x0, y0)
			gridVerts = vert(gridVerts, x1, y0)
			gridVerts = vert(gridVerts, x1, y1)
			gridVerts = vert(gridVerts, x0, y0)
			gridVerts = vert(gridVerts, x1, y1)
			gridVerts = vert(gridVerts, x0, y1)
		}
	}
	for k := range 12 {
		a0 := float64(k) * math.Pi / 6
		a1 := a0 + 2.2
		fanVerts = append(fanVerts,
			0.1*float32(k%3), -0.05*float32(k%4), 0.3, 0.2, 0.3, 1,
			1.4*float32(math.Cos(a0)), 1.4*float32(math.Sin(a0)), 0.3, -0.4, 0.1, 1,
			1.4*float32(math.Cos(a1)), 1.4*float32(math.Sin(a1)), 0.3, 0.1, -0.6, 1,
		)
	}
	return gridVerts, fanVerts
}

func rasterLitUniforms() []byte {
	var vals []float32
	for k := range 8 {
		a := float64(k) * math.Pi / 4
		vals = append(vals,
			float32(math.Cos(a)), float32(math.Sin(a)), 0.7, 0,
			0.3+0.1*float32(k%3), 0.25, 0.4-0.05*float32(k%2), 1,
		)
	}
	vals = append(vals, 0.15, 0.12, 0.1, 1)
	return packF32s(vals...)
}

var cachedRasterLitProg = sync.OnceValues(func() (*shaderir.Program, error) {
	prog, err := wgsl.CompilePipeline(rasterLitSrc)
	if err != nil {
		return nil, err
	}
	return prog.IR, nil
})

// renderRasterLit draws the lit scene at w x h with the given number of raster workers and returns the swapchain's pixels.
func renderRasterLit(tb testing.TB, w, h, workers, grid int) []byte {
	tb.Helper()
	ir, err := cachedRasterLitProg()
	if err != nil {
		tb.Fatal(err)
	}
	dev := NewGPUSoftwareDevice(w, h, GPUViewConfig{ColorFormat: GPUFormatRGBA8Unorm, DepthFormat: GPUFormatDepth24Plus})
	defer dev.Close()
	dev.rasterWorkers = workers
	gridVerts, fanVerts := rasterLitScene(grid)
	gridData, fanData := packF32s(gridVerts...), packF32s(fanVerts...)
	uniforms := rasterLitUniforms()
	layout := []GPUVertexBufferLayout{{Stride: 24, Attributes: []GPUVertexAttribute{
		{Format: GPUVertexFloat32x3, Offset: 0, Location: 0},
		{Format: GPUVertexFloat32x3, Offset: 12, Location: 1},
	}}}
	alpha := &GPUBlendState{
		Color: GPUBlendComponent{SrcFactor: GPUBlendSrcAlpha, DstFactor: GPUBlendOneMinusSrcAlpha, Operation: GPUBlendAdd},
		Alpha: GPUBlendComponent{SrcFactor: GPUBlendOne, DstFactor: GPUBlendOneMinusSrcAlpha, Operation: GPUBlendAdd},
	}
	_, err = dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(len(gridData)), Usage: GPUBufferVertex, Data: gridData}},
			{Kind: GPUOpCreateBuffer, ID: 2, Buffer: &GPUBufferDesc{Size: uint64(len(fanData)), Usage: GPUBufferVertex, Data: fanData}},
			{Kind: GPUOpCreateBuffer, ID: 3, Buffer: &GPUBufferDesc{Size: uint64(len(uniforms)), Usage: GPUBufferUniform, Data: uniforms}},
			{Kind: GPUOpCreateBindGroupLayout, ID: 4, BindGroupLayout: &GPUBindGroupLayoutDesc{
				Entries: []GPUBindGroupLayoutEntry{{Binding: 0, Visibility: GPUStageFragment, Type: GPUBindingUniform}},
			}},
			{Kind: GPUOpCreateBindGroup, ID: 5, BindGroup: &GPUBindGroupDesc{
				Layout:  4,
				Entries: []GPUBindGroupEntry{{Binding: 0, Buffer: 3, Size: uint64(len(uniforms))}},
			}},
			{Kind: GPUOpCreatePipeline, ID: 6, Pipeline: &GPUPipelineDesc{
				Vertex:        GPUShaderStage{IR: ir, EntryPoint: "vs_main"},
				Fragment:      GPUShaderStage{IR: ir, EntryPoint: "fs_main"},
				Layouts:       []GPUID{4},
				VertexBuffers: layout,
				DepthStencil:  &GPUDepthStencilState{Format: GPUFormatDepth24Plus, DepthWrite: true, DepthCompare: GPUCompareLess},
				Targets:       []GPUColorTargetState{{Format: GPUFormatRGBA8Unorm, WriteMask: GPUColorWriteAll}},
			}},
			{Kind: GPUOpCreatePipeline, ID: 7, Pipeline: &GPUPipelineDesc{
				Vertex:        GPUShaderStage{IR: ir, EntryPoint: "vs_main"},
				Fragment:      GPUShaderStage{IR: ir, EntryPoint: "fs_main"},
				Layouts:       []GPUID{4},
				VertexBuffers: layout,
				DepthStencil:  &GPUDepthStencilState{Format: GPUFormatDepth24Plus, DepthCompare: GPUCompareLessEqual},
				Targets:       []GPUColorTargetState{{Format: GPUFormatRGBA8Unorm, Blend: alpha, WriteMask: GPUColorWriteAll}},
			}},
		},
		Passes: []GPUPass{{
			ColorAttachments: []GPUColorAttachment{{LoadOp: GPULoadClear, StoreOp: GPUStoreStore, ClearColor: RGB(0x10141c)}},
			DepthStencil:     &GPUDepthStencilAttachment{DepthLoadOp: GPULoadClear, DepthStoreOp: GPUStoreStore, ClearDepth: 1},
			Commands: []GPUCommand{
				{Kind: GPUCmdSetBindGroup, Slot: 0, ID: 5},
				{Kind: GPUCmdSetPipeline, ID: 6},
				{Kind: GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
				{Kind: GPUCmdDraw, U0: uint32(len(gridVerts) / 6)},
				{Kind: GPUCmdSetPipeline, ID: 7},
				{Kind: GPUCmdSetVertexBuffer, Slot: 0, ID: 2},
				{Kind: GPUCmdDraw, U0: uint32(len(fanVerts) / 6)},
			},
		}},
	})
	if err != nil {
		tb.Fatal(err)
	}
	return dev.SurfaceImage().Pix
}

func TestGPUSoftwareRasterWorkersMatchSerial(t *testing.T) {
	for _, size := range [][2]int{{64, 48}, {97, 53}, {160, 120}} {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			serial := renderRasterLit(t, w, h, 1, 24)
			lit := 0
			for i := 0; i+3 < len(serial); i += 4 {
				if serial[i] != 0x10 || serial[i+1] != 0x14 || serial[i+2] != 0x1c {
					lit++
				}
			}
			if lit < w*h/2 {
				t.Fatalf("%dx%d: only %d of %d pixels drawn; the scene does not cover the target", w, h, lit, w*h)
			}
			for _, workers := range []int{2, 3, 8} {
				t.Run(fmt.Sprintf("workers=%d", workers), func(t *testing.T) {
					if got := renderRasterLit(t, w, h, workers, 24); !bytes.Equal(got, serial) {
						t.Errorf("%dx%d with %d workers differs from the serial render", w, h, workers)
					}
				})
			}
		})
	}
}

func BenchmarkGPUSoftwareLitScene(b *testing.B) {
	for _, workers := range []int{1, 0} {
		name := "serial"
		if workers == 0 {
			name = "parallel"
		}
		b.Run(fmt.Sprintf("%s/320x240", name), func(b *testing.B) {
			for b.Loop() {
				renderRasterLit(b, 320, 240, workers, 24)
			}
		})
	}
}
