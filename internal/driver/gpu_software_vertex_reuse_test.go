package driver

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
)

// torusMesh returns a closed torus of rings*sides vertices (position, normal, padding to a 32-byte stride), its triangle list's indices, and an indexed triangle strip over every ring joined by degenerate triangles. Every vertex is shared by six triangles of the list.
func torusMesh(rings, sides int) (verts []float32, list, strip []uint32) {
	for r := range rings {
		u := 2 * math.Pi * float64(r) / float64(rings)
		for s := range sides {
			v := 2 * math.Pi * float64(s) / float64(sides)
			ring := 0.6 + 0.25*math.Cos(v)
			verts = append(verts,
				float32(ring*math.Cos(u)), float32(ring*math.Sin(u)), float32(0.25*math.Sin(v)),
				float32(math.Cos(v)*math.Cos(u)), float32(math.Cos(v)*math.Sin(u)), float32(math.Sin(v)),
				0, 0)
		}
	}
	idx := func(r, s int) uint32 { return uint32(r%rings*sides + s%sides) }
	for r := range rings {
		for s := range sides {
			a, b, c, d := idx(r, s), idx(r+1, s), idx(r+1, s+1), idx(r, s+1)
			list = append(list, a, b, c, a, c, d)
		}
	}
	for r := range rings {
		if r > 0 {
			strip = append(strip, idx(r, 0))
		}
		for s := 0; s <= sides; s++ {
			strip = append(strip, idx(r, s), idx(r+1, s))
		}
		if r+1 < rings {
			strip = append(strip, idx(r+1, sides))
		}
	}
	return verts, list, strip
}

// renderTorus draws a rings*sides torus at w x h three times with the vertex scene's shader: an indexed list of two instances, one of them crossing the near plane, and an indexed strip. It returns the swapchain's pixels and how many times the vertex shader ran.
func renderTorus(tb testing.TB, w, h, vertexWorkers int, everyCorner bool, rings, sides int) ([]byte, uint64) {
	tb.Helper()
	ir, err := cachedVertexSceneProg()
	if err != nil {
		tb.Fatal(err)
	}
	dev := NewGPUSoftwareDevice(w, h, GPUViewConfig{ColorFormat: GPUFormatRGBA8Unorm, DepthFormat: GPUFormatDepth24Plus})
	defer dev.Close()
	dev.vertexWorkers = vertexWorkers
	dev.shadeEveryCorner = everyCorner
	verts, list, strip := torusMesh(rings, sides)
	indexData := func(idx []uint32) []byte {
		b := make([]byte, 4*len(idx))
		for i, k := range idx {
			binary.LittleEndian.PutUint32(b[4*i:], k)
		}
		return b
	}
	listData, stripData := indexData(list), indexData(strip)
	offsets := packF32s(-0.5, 0, 0.6, 0.2)
	camera := perspectiveMat4(0.9, float32(w)/float32(h), 0.5, 40)
	cameraData := packF32s(append(camera[:], 0.4, 0.7, 0.6, 0)...)
	// The instanced torus stands close enough that its near side crosses the near plane, so clipping runs on reused vertices too.
	near := modelMat4(0, 0, -1.1, 1, 0.6)
	far := modelMat4(0.3, -0.2, -2.6, 0.8, -0.4)
	nearData := packF32s(append(near[:], 0.9, 0.6, 0.4, 1)...)
	farData := packF32s(append(far[:], 0.4, 0.8, 0.9, 1)...)
	uniformLayout := func(stage GPUShaderStageFlags) *GPUBindGroupLayoutDesc {
		return &GPUBindGroupLayoutDesc{Entries: []GPUBindGroupLayoutEntry{{Binding: 0, Visibility: stage, Type: GPUBindingUniform}}}
	}
	pipeline := func(topology GPUPrimitiveTopology) *GPUPipelineDesc {
		return &GPUPipelineDesc{
			Vertex:   GPUShaderStage{IR: ir, EntryPoint: "vs_main"},
			Fragment: GPUShaderStage{IR: ir, EntryPoint: "fs_main"},
			Layouts:  []GPUID{7, 8},
			VertexBuffers: []GPUVertexBufferLayout{
				{Stride: 32, Attributes: []GPUVertexAttribute{
					{Format: GPUVertexFloat32x3, Offset: 0, Location: 0},
					{Format: GPUVertexFloat32x3, Offset: 12, Location: 1},
				}},
				{Stride: 8, StepMode: GPUStepInstance, Attributes: []GPUVertexAttribute{{Format: GPUVertexFloat32x2, Offset: 0, Location: 2}}},
			},
			Primitive:    GPUPrimitiveState{Topology: topology, CullMode: GPUCullBack},
			DepthStencil: &GPUDepthStencilState{Format: GPUFormatDepth24Plus, DepthWrite: true, DepthCompare: GPUCompareLess},
			Targets:      []GPUColorTargetState{{Format: GPUFormatRGBA8Unorm, WriteMask: GPUColorWriteAll}},
		}
	}
	buffer := func(id GPUID, usage GPUBufferUsage, data []byte) GPUResourceOp {
		return GPUResourceOp{Kind: GPUOpCreateBuffer, ID: id, Buffer: &GPUBufferDesc{Size: uint64(len(data)), Usage: usage, Data: data}}
	}
	group := func(id, layout, buf GPUID, size int) GPUResourceOp {
		return GPUResourceOp{Kind: GPUOpCreateBindGroup, ID: id, BindGroup: &GPUBindGroupDesc{Layout: layout, Entries: []GPUBindGroupEntry{{Binding: 0, Buffer: buf, Size: uint64(size)}}}}
	}
	_, err = dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			buffer(1, GPUBufferVertex, packF32s(verts...)),
			buffer(2, GPUBufferIndex, listData),
			buffer(3, GPUBufferIndex, stripData),
			buffer(4, GPUBufferVertex, offsets),
			buffer(5, GPUBufferUniform, cameraData),
			buffer(6, GPUBufferUniform, nearData),
			{Kind: GPUOpCreateBindGroupLayout, ID: 7, BindGroupLayout: uniformLayout(GPUStageVertex | GPUStageFragment)},
			{Kind: GPUOpCreateBindGroupLayout, ID: 8, BindGroupLayout: uniformLayout(GPUStageVertex)},
			group(9, 7, 5, len(cameraData)),
			group(10, 8, 6, len(nearData)),
			buffer(11, GPUBufferUniform, farData),
			group(12, 8, 11, len(farData)),
			{Kind: GPUOpCreatePipeline, ID: 13, Pipeline: pipeline(GPUTopologyTriangleList)},
			{Kind: GPUOpCreatePipeline, ID: 14, Pipeline: pipeline(GPUTopologyTriangleStrip)},
		},
		Passes: []GPUPass{{
			ColorAttachments: []GPUColorAttachment{{LoadOp: GPULoadClear, StoreOp: GPUStoreStore, ClearColor: RGB(0x10141c)}},
			DepthStencil:     &GPUDepthStencilAttachment{DepthLoadOp: GPULoadClear, DepthStoreOp: GPUStoreStore, ClearDepth: 1},
			Commands: []GPUCommand{
				{Kind: GPUCmdSetBindGroup, Slot: 0, ID: 9},
				{Kind: GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
				{Kind: GPUCmdSetVertexBuffer, Slot: 1, ID: 4},
				{Kind: GPUCmdSetBindGroup, Slot: 1, ID: 10},
				{Kind: GPUCmdSetPipeline, ID: 13},
				{Kind: GPUCmdSetIndexBuffer, ID: 2, IndexFormat: GPUIndexUint32},
				{Kind: GPUCmdDrawIndexedInstanced, U0: uint32(len(list)), U1: 2},
				{Kind: GPUCmdSetBindGroup, Slot: 1, ID: 12},
				{Kind: GPUCmdSetPipeline, ID: 14},
				{Kind: GPUCmdSetIndexBuffer, ID: 3, IndexFormat: GPUIndexUint32},
				{Kind: GPUCmdDrawIndexed, U0: uint32(len(strip))},
			},
		}},
	})
	if err != nil {
		tb.Fatal(err)
	}
	return dev.SurfaceImage().Pix, dev.vertexInvocations
}

// TestGPUSoftwareVertexReuse checks that an indexed draw of a closed mesh runs the vertex shader once per distinct index and instance, across chunk boundaries, for lists and strips, serially and in parallel, and draws the pixels of a render that shades every corner.
func TestGPUSoftwareVertexReuse(t *testing.T) {
	const rings, sides, w, h = 48, 24, 96, 64
	verts, list, strip := torusMesh(rings, sides)
	// More vertices than a chunk shades, so triangles reuse vertices that earlier chunks shaded, and no more than a draw keeps, so every one is reused.
	if n := len(verts) / 8; n <= 3*vertexChunkTris || n > vertexReuseWindow {
		t.Fatalf("the torus has %d vertices; want more than %d and at most %d", n, 3*vertexChunkTris, vertexReuseWindow)
	}
	everyCorner, shaded := renderTorus(t, w, h, 1, true, rings, sides)
	if want := uint64(2*len(list) + 3*(len(strip)-2)); shaded != want {
		t.Fatalf("shading every corner ran the vertex shader %d times, want %d", shaded, want)
	}
	lit := 0
	for i := 0; i+3 < len(everyCorner); i += 4 {
		if everyCorner[i] != 0x10 || everyCorner[i+1] != 0x14 || everyCorner[i+2] != 0x1c {
			lit++
		}
	}
	if lit < w*h/4 {
		t.Fatalf("only %d of %d pixels drawn; the tori do not cover the target", lit, w*h)
	}
	// Two instances of the list and one strip, each running every distinct index once.
	want := uint64(3 * len(verts) / 8)
	for _, vw := range []int{1, 2, 8} {
		t.Run(fmt.Sprintf("vertex=%d", vw), func(t *testing.T) {
			got, shaded := renderTorus(t, w, h, vw, false, rings, sides)
			if shaded != want {
				t.Errorf("the vertex shader ran %d times, want %d: once per distinct index and instance", shaded, want)
			}
			if !bytes.Equal(got, everyCorner) {
				t.Error("pixels with vertex reuse differ from the render that shades every corner")
			}
		})
	}
}

// storageWriteSrc counts the fragments it shades in a storage buffer, so the order of its invocations is observable and its draws must not reuse vertices.
const storageWriteSrc = `
@group(0) @binding(0) var<storage, read_write> hits: array<u32>;

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 0.5, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	hits[0] = hits[0] + 1u;
	return vec4<f32>(1.0, 1.0, 1.0, 1.0);
}
`

// TestGPUSoftwareVertexReuseSkipsStorageWrites checks that a draw whose shaders write storage still runs the vertex shader for every triangle corner.
func TestGPUSoftwareVertexReuseSkipsStorageWrites(t *testing.T) {
	prog, err := wgsl.CompilePipeline(storageWriteSrc)
	if err != nil {
		t.Fatal(err)
	}
	dev := NewGPUSoftwareDevice(16, 16, GPUViewConfig{ColorFormat: GPUFormatRGBA8Unorm})
	defer dev.Close()
	// A 4x4 grid of quads over the target, each sharing its corners with its neighbours.
	const grid = 4
	var verts []float32
	for j := range grid + 1 {
		for i := range grid + 1 {
			verts = append(verts, float32(i)/grid*2-1, float32(j)/grid*2-1)
		}
	}
	var idx []byte
	for j := range grid {
		for i := range grid {
			a, b, c, d := j*(grid+1)+i, j*(grid+1)+i+1, (j+1)*(grid+1)+i+1, (j+1)*(grid+1)+i
			for _, k := range []int{a, b, c, a, c, d} {
				idx = binary.LittleEndian.AppendUint16(idx, uint16(k))
			}
		}
	}
	_, err = dev.Submit(GPUFrame{
		Ops: []GPUResourceOp{
			{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(4 * len(verts)), Usage: GPUBufferVertex, Data: packF32s(verts...)}},
			{Kind: GPUOpCreateBuffer, ID: 2, Buffer: &GPUBufferDesc{Size: uint64(len(idx)), Usage: GPUBufferIndex, Data: idx}},
			{Kind: GPUOpCreateBuffer, ID: 3, Buffer: &GPUBufferDesc{Size: 4, Usage: GPUBufferStorage}},
			{Kind: GPUOpCreateBindGroupLayout, ID: 4, BindGroupLayout: &GPUBindGroupLayoutDesc{Entries: []GPUBindGroupLayoutEntry{{Binding: 0, Visibility: GPUStageFragment, Type: GPUBindingStorage}}}},
			{Kind: GPUOpCreateBindGroup, ID: 5, BindGroup: &GPUBindGroupDesc{Layout: 4, Entries: []GPUBindGroupEntry{{Binding: 0, Buffer: 3, Size: 4}}}},
			{Kind: GPUOpCreatePipeline, ID: 6, Pipeline: &GPUPipelineDesc{
				Vertex:        GPUShaderStage{IR: prog.IR, EntryPoint: "vs_main"},
				Fragment:      GPUShaderStage{IR: prog.IR, EntryPoint: "fs_main"},
				Layouts:       []GPUID{4},
				VertexBuffers: []GPUVertexBufferLayout{{Stride: 8, Attributes: []GPUVertexAttribute{{Format: GPUVertexFloat32x2, Offset: 0, Location: 0}}}},
				Targets:       []GPUColorTargetState{{Format: GPUFormatRGBA8Unorm, WriteMask: GPUColorWriteAll}},
			}},
		},
		Passes: []GPUPass{{
			ColorAttachments: []GPUColorAttachment{{LoadOp: GPULoadClear, StoreOp: GPUStoreStore}},
			Commands: []GPUCommand{
				{Kind: GPUCmdSetBindGroup, Slot: 0, ID: 5},
				{Kind: GPUCmdSetPipeline, ID: 6},
				{Kind: GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
				{Kind: GPUCmdSetIndexBuffer, ID: 2, IndexFormat: GPUIndexUint16},
				{Kind: GPUCmdDrawIndexed, U0: uint32(len(idx) / 2)},
			},
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := uint64(len(idx) / 2); dev.vertexInvocations != want {
		t.Errorf("the vertex shader ran %d times, want %d: once per corner, as the fragment shader writes storage", dev.vertexInvocations, want)
	}
}

// BenchmarkGPUSoftwareVertexReuse renders a small frame of three tori of 128x64 vertices each, where shading vertices is most of the work, shading every corner or reusing shaded vertices, serially and on every core.
func BenchmarkGPUSoftwareVertexReuse(b *testing.B) {
	for _, everyCorner := range []bool{true, false} {
		for _, vw := range []int{1, 0} {
			b.Run(fmt.Sprintf("everyCorner=%t/vertex=%d", everyCorner, vw), func(b *testing.B) {
				var shaded uint64
				for b.Loop() {
					_, shaded = renderTorus(b, 64, 64, vw, everyCorner, 128, 64)
				}
				b.ReportMetric(float64(shaded), "vertex-shades/op")
			})
		}
	}
}
