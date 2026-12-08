package driver

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// vertexSceneSrc transforms each vertex by a per-draw model matrix and a shared view-projection matrix, as a 3D renderer does, and tints it by its vertex and instance index through a helper function, so a vertex shaded with the wrong index, instance or uniforms changes the image.
const vertexSceneSrc = `
struct Draw { model: mat4x4<f32>, color: vec4<f32> }
struct Camera { viewProj: mat4x4<f32>, light: vec4<f32> }
@group(0) @binding(0) var<uniform> cam: Camera;
@group(1) @binding(0) var<uniform> obj: Draw;

struct VOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) normal: vec3<f32>,
	@location(1) tint: vec3<f32>,
	@location(2) @interpolate(flat) band: f32,
}

fn indexTint(v: u32, i: u32) -> vec3<f32> {
	let a = f32(v % 7u) / 7.0;
	let b = f32(i % 3u) / 3.0;
	return vec3<f32>(0.6 + 0.4 * a, 0.7 + 0.3 * b, 0.8 - 0.3 * a * b);
}

@vertex
fn vs_main(@location(0) pos: vec3<f32>, @location(1) normal: vec3<f32>, @location(2) offset: vec2<f32>, @builtin(vertex_index) vi: u32, @builtin(instance_index) ii: u32) -> VOut {
	var o: VOut;
	let world = obj.model * vec4<f32>(pos + vec3<f32>(offset, 0.0), 1.0);
	o.pos = cam.viewProj * world;
	o.normal = normalize((obj.model * vec4<f32>(normal, 0.0)).xyz);
	o.tint = obj.color.rgb * indexTint(vi, ii);
	o.band = f32(vi % 5u) * 0.05;
	return o;
}

@fragment
fn fs_main(in: VOut) -> @location(0) vec4<f32> {
	let d = max(dot(normalize(in.normal), normalize(cam.light.xyz)), 0.0);
	return vec4<f32>(in.tint * (0.25 + 0.75 * d) + vec3<f32>(in.band, in.band, in.band), 1.0);
}
`

var cachedVertexSceneProg = sync.OnceValues(func() (*shaderir.Program, error) {
	prog, err := wgsl.CompilePipeline(vertexSceneSrc)
	if err != nil {
		return nil, err
	}
	return prog.IR, nil
})

// mat4 is a column-major 4x4 matrix, as WGSL lays out mat4x4<f32>.
type mat4 [16]float32

func (a mat4) mul(b mat4) mat4 {
	var m mat4
	for c := range 4 {
		for r := range 4 {
			var s float32
			for k := range 4 {
				s += a[k*4+r] * b[c*4+k]
			}
			m[c*4+r] = s
		}
	}
	return m
}

func perspectiveMat4(fovY, aspect, near, far float32) mat4 {
	f := 1 / float32(math.Tan(float64(fovY)/2))
	return mat4{
		f / aspect, 0, 0, 0,
		0, f, 0, 0,
		0, 0, far / (near - far), -1,
		0, 0, far * near / (near - far), 0,
	}
}

func modelMat4(tx, ty, tz, scale, angle float32) mat4 {
	c, s := float32(math.Cos(float64(angle))), float32(math.Sin(float64(angle)))
	return mat4{
		scale * c, 0, -scale * s, 0,
		0, scale, 0, 0,
		scale * s, 0, scale * c, 0,
		tx, ty, tz, 1,
	}
}

// vertexSceneMesh returns a bumpy dome of grid*grid cells: its (grid+1)^2 vertices (position, normal, padding to a 32-byte stride), the triangle list's indices, the same list expanded to unindexed vertices, and a single triangle strip over every row joined by degenerate triangles.
func vertexSceneMesh(grid int) (verts []float32, indices []uint16, list, strip []float32) {
	n := grid + 1
	for j := range n {
		for i := range n {
			u := float64(i)/float64(grid)*2 - 1
			v := float64(j)/float64(grid)*2 - 1
			z := 0.4*math.Cos(u*1.4)*math.Cos(v*1.4) + 0.05*math.Sin(7*u)*math.Cos(5*v)
			nx := 0.56 * math.Sin(u*1.4) * math.Cos(v*1.4)
			ny := 0.56 * math.Cos(u*1.4) * math.Sin(v*1.4)
			verts = append(verts, float32(u), float32(v), float32(z), float32(nx), float32(ny), 1, 0, 0)
		}
	}
	vert := func(out []float32, k int) []float32 { return append(out, verts[k*8:k*8+8]...) }
	for j := range grid {
		for i := range grid {
			a, b, c, d := j*n+i, j*n+i+1, (j+1)*n+i+1, (j+1)*n+i
			for _, k := range []int{a, b, c, a, c, d} {
				indices = append(indices, uint16(k))
				list = vert(list, k)
			}
		}
	}
	for j := range grid {
		if j > 0 {
			strip = vert(strip, j*n)
		}
		for i := range n {
			strip = vert(strip, j*n+i)
			strip = vert(strip, (j+1)*n+i)
		}
		if j+1 < grid {
			strip = vert(strip, (j+1)*n+grid)
		}
	}
	return verts, indices, list, strip
}

// vertexSceneDraws is how many objects the vertex scene draws, about the count of a small agent-authored 3D scene.
const vertexSceneDraws = 33

// renderVertexScene draws vertexSceneDraws bumpy domes of grid*grid cells at w x h, cycling through indexed, instanced and strip draws, with the given numbers of vertex and raster workers (zero means GOMAXPROCS), reusing shaded vertices unless everyCorner is set, and returns the swapchain's pixels.
func renderVertexScene(tb testing.TB, w, h, vertexWorkers, rasterWorkers int, everyCorner bool, grid int) []byte {
	tb.Helper()
	ir, err := cachedVertexSceneProg()
	if err != nil {
		tb.Fatal(err)
	}
	dev := NewGPUSoftwareDevice(w, h, GPUViewConfig{ColorFormat: GPUFormatRGBA8Unorm, DepthFormat: GPUFormatDepth24Plus})
	defer dev.Close()
	dev.vertexWorkers = vertexWorkers
	dev.rasterWorkers = rasterWorkers
	dev.shadeEveryCorner = everyCorner
	verts, indices, list, strip := vertexSceneMesh(grid)
	idxData := make([]byte, 2*len(indices))
	for i, k := range indices {
		binary.LittleEndian.PutUint16(idxData[2*i:], k)
	}
	offsets := packF32s(0, 0, 0.35, 0.1)
	camera := perspectiveMat4(0.9, float32(w)/float32(h), 0.5, 40)
	cameraData := packF32s(append(camera[:], 0.4, 0.7, 0.6, 0)...)

	const (
		idVerts = iota + 1
		idIndices
		idList
		idStrip
		idOffsets
		idCamera
		idCameraLayout
		idObjLayout
		idCameraGroup
		idListPipe
		idStripPipe
		idFirstObj
	)
	layoutDesc := []GPUVertexBufferLayout{
		{Stride: 32, Attributes: []GPUVertexAttribute{
			{Format: GPUVertexFloat32x3, Offset: 0, Location: 0},
			{Format: GPUVertexFloat32x3, Offset: 12, Location: 1},
		}},
		{Stride: 8, StepMode: GPUStepInstance, Attributes: []GPUVertexAttribute{{Format: GPUVertexFloat32x2, Offset: 0, Location: 2}}},
	}
	pipeline := func(topology GPUPrimitiveTopology) *GPUPipelineDesc {
		return &GPUPipelineDesc{
			Vertex:        GPUShaderStage{IR: ir, EntryPoint: "vs_main"},
			Fragment:      GPUShaderStage{IR: ir, EntryPoint: "fs_main"},
			Layouts:       []GPUID{idCameraLayout, idObjLayout},
			VertexBuffers: layoutDesc,
			Primitive:     GPUPrimitiveState{Topology: topology},
			DepthStencil:  &GPUDepthStencilState{Format: GPUFormatDepth24Plus, DepthWrite: true, DepthCompare: GPUCompareLess},
			Targets:       []GPUColorTargetState{{Format: GPUFormatRGBA8Unorm, WriteMask: GPUColorWriteAll}},
		}
	}
	uniformLayout := func(stage GPUShaderStageFlags) *GPUBindGroupLayoutDesc {
		return &GPUBindGroupLayoutDesc{Entries: []GPUBindGroupLayoutEntry{{Binding: 0, Visibility: stage, Type: GPUBindingUniform}}}
	}
	ops := []GPUResourceOp{
		{Kind: GPUOpCreateBuffer, ID: idVerts, Buffer: &GPUBufferDesc{Size: uint64(len(verts) * 4), Usage: GPUBufferVertex, Data: packF32s(verts...)}},
		{Kind: GPUOpCreateBuffer, ID: idIndices, Buffer: &GPUBufferDesc{Size: uint64(len(idxData)), Usage: GPUBufferIndex, Data: idxData}},
		{Kind: GPUOpCreateBuffer, ID: idList, Buffer: &GPUBufferDesc{Size: uint64(len(list) * 4), Usage: GPUBufferVertex, Data: packF32s(list...)}},
		{Kind: GPUOpCreateBuffer, ID: idStrip, Buffer: &GPUBufferDesc{Size: uint64(len(strip) * 4), Usage: GPUBufferVertex, Data: packF32s(strip...)}},
		{Kind: GPUOpCreateBuffer, ID: idOffsets, Buffer: &GPUBufferDesc{Size: uint64(len(offsets)), Usage: GPUBufferVertex, Data: offsets}},
		{Kind: GPUOpCreateBuffer, ID: idCamera, Buffer: &GPUBufferDesc{Size: uint64(len(cameraData)), Usage: GPUBufferUniform, Data: cameraData}},
		{Kind: GPUOpCreateBindGroupLayout, ID: idCameraLayout, BindGroupLayout: uniformLayout(GPUStageVertex | GPUStageFragment)},
		{Kind: GPUOpCreateBindGroupLayout, ID: idObjLayout, BindGroupLayout: uniformLayout(GPUStageVertex)},
		{Kind: GPUOpCreateBindGroup, ID: idCameraGroup, BindGroup: &GPUBindGroupDesc{Layout: idCameraLayout, Entries: []GPUBindGroupEntry{{Binding: 0, Buffer: idCamera, Size: uint64(len(cameraData))}}}},
		{Kind: GPUOpCreatePipeline, ID: idListPipe, Pipeline: pipeline(GPUTopologyTriangleList)},
		{Kind: GPUOpCreatePipeline, ID: idStripPipe, Pipeline: pipeline(GPUTopologyTriangleStrip)},
	}
	cmds := []GPUCommand{
		{Kind: GPUCmdSetBindGroup, Slot: 0, ID: idCameraGroup},
		{Kind: GPUCmdSetVertexBuffer, Slot: 1, ID: idOffsets},
	}
	for k := range vertexSceneDraws {
		// Objects stand on a 11x3 grid receding from the camera, the nearest row crossing the near plane so clipping runs too.
		col, row := k%11, k/11
		model := modelMat4(float32(col-5)*1.1, float32(row)*0.9-1.2, -1.2-float32(row)*2.2, 0.7, float32(k)*0.37)
		color := []float32{0.5 + 0.5*float32(k%3)/2, 0.5 + 0.5*float32(k%5)/4, 0.5 + 0.5*float32(k%7)/6, 1}
		objData := packF32s(append(model[:], color...)...)
		buf, group := GPUID(idFirstObj+2*k), GPUID(idFirstObj+2*k+1)
		ops = append(ops,
			GPUResourceOp{Kind: GPUOpCreateBuffer, ID: buf, Buffer: &GPUBufferDesc{Size: uint64(len(objData)), Usage: GPUBufferUniform, Data: objData}},
			GPUResourceOp{Kind: GPUOpCreateBindGroup, ID: group, BindGroup: &GPUBindGroupDesc{Layout: idObjLayout, Entries: []GPUBindGroupEntry{{Binding: 0, Buffer: buf, Size: uint64(len(objData))}}}},
		)
		cmds = append(cmds, GPUCommand{Kind: GPUCmdSetBindGroup, Slot: 1, ID: group})
		switch k % 3 {
		case 0:
			cmds = append(cmds,
				GPUCommand{Kind: GPUCmdSetPipeline, ID: idListPipe},
				GPUCommand{Kind: GPUCmdSetVertexBuffer, Slot: 0, ID: idVerts},
				GPUCommand{Kind: GPUCmdSetIndexBuffer, ID: idIndices, IndexFormat: GPUIndexUint16},
				GPUCommand{Kind: GPUCmdDrawIndexed, U0: uint32(len(indices))},
			)
		case 1:
			cmds = append(cmds,
				GPUCommand{Kind: GPUCmdSetPipeline, ID: idListPipe},
				GPUCommand{Kind: GPUCmdSetVertexBuffer, Slot: 0, ID: idList},
				GPUCommand{Kind: GPUCmdDrawInstanced, U0: uint32(len(list) / 8), U1: 2},
			)
		default:
			cmds = append(cmds,
				GPUCommand{Kind: GPUCmdSetPipeline, ID: idStripPipe},
				GPUCommand{Kind: GPUCmdSetVertexBuffer, Slot: 0, ID: idStrip},
				GPUCommand{Kind: GPUCmdDraw, U0: uint32(len(strip) / 8)},
			)
		}
	}
	_, err = dev.Submit(GPUFrame{
		Ops: ops,
		Passes: []GPUPass{{
			ColorAttachments: []GPUColorAttachment{{LoadOp: GPULoadClear, StoreOp: GPUStoreStore, ClearColor: RGB(0x10141c)}},
			DepthStencil:     &GPUDepthStencilAttachment{DepthLoadOp: GPULoadClear, DepthStoreOp: GPUStoreStore, ClearDepth: 1},
			Commands:         cmds,
		}},
	})
	if err != nil {
		tb.Fatal(err)
	}
	return dev.SurfaceImage().Pix
}

// TestGPUSoftwareVertexWorkersMatchSerial checks that shading vertices in parallel, reusing them or both gives the pixels of a serial render that shades every triangle corner.
func TestGPUSoftwareVertexWorkersMatchSerial(t *testing.T) {
	for _, size := range [][2]int{{64, 36}, {240, 135}} {
		w, h := size[0], size[1]
		t.Run(fmt.Sprintf("%dx%d", w, h), func(t *testing.T) {
			serial := renderVertexScene(t, w, h, 1, 1, true, 12)
			lit := 0
			for i := 0; i+3 < len(serial); i += 4 {
				if serial[i] != 0x10 || serial[i+1] != 0x14 || serial[i+2] != 0x1c {
					lit++
				}
			}
			if lit < w*h/4 {
				t.Fatalf("only %d of %d pixels drawn; the scene does not cover the target", lit, w*h)
			}
			for _, everyCorner := range []bool{false, true} {
				for _, vw := range []int{1, 2, 3, 8} {
					for _, rw := range []int{1, 0} {
						if everyCorner && vw == 1 && rw == 1 {
							continue
						}
						t.Run(fmt.Sprintf("everyCorner=%t/vertex=%d/raster=%d", everyCorner, vw, rw), func(t *testing.T) {
							if got := renderVertexScene(t, w, h, vw, rw, everyCorner, 12); !bytes.Equal(got, serial) {
								t.Errorf("%dx%d with %d vertex workers, %d raster workers and everyCorner %t differs from the serial render that shades every corner", w, h, vw, rw, everyCorner)
							}
						})
					}
				}
			}
		})
	}
}

// TestGPUSoftwareVertexWorkersStopAtBadIndex checks that a draw whose index buffer runs out partway reports the error and still draws the triangles before it, as a serial draw that shades every corner does, when its vertices are shaded in parallel or reused.
func TestGPUSoftwareVertexWorkersStopAtBadIndex(t *testing.T) {
	render := func(vertexWorkers int, everyCorner bool) ([]byte, error) {
		dev := NewGPUSoftwareDevice(32, 32, GPUViewConfig{ColorFormat: GPUFormatRGBA8Unorm})
		defer dev.Close()
		dev.vertexWorkers = vertexWorkers
		dev.shadeEveryCorner = everyCorner
		ir, err := cachedVertexSceneProg()
		if err != nil {
			t.Fatal(err)
		}
		// 800 thin horizontal triangles stacked down the target, each its own three vertices; the index buffer holds the first 700 of them.
		const tris, indexed = 800, 700
		var verts []float32
		for k := range tris {
			y := 1 - 2*float32(k)/tris
			verts = append(verts, -1, y, 0.5, 0, 0, 1, 0, 0, 1, y, 0.5, 0, 0, 1, 0, 0, -1, y-0.02, 0.5, 0, 0, 1, 0, 0)
		}
		idx := make([]byte, 4*3*indexed)
		for i := range 3 * indexed {
			binary.LittleEndian.PutUint32(idx[4*i:], uint32(i))
		}
		identity := mat4{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
		camera := packF32s(append(identity[:], 0, 0, 1, 0)...)
		obj := packF32s(append(identity[:], 1, 1, 1, 1)...)
		offsets := packF32s(0, 0)
		layout := func(stage GPUShaderStageFlags) *GPUBindGroupLayoutDesc {
			return &GPUBindGroupLayoutDesc{Entries: []GPUBindGroupLayoutEntry{{Binding: 0, Visibility: stage, Type: GPUBindingUniform}}}
		}
		frame := GPUFrame{
			Ops: []GPUResourceOp{
				{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(len(verts) * 4), Usage: GPUBufferVertex, Data: packF32s(verts...)}},
				{Kind: GPUOpCreateBuffer, ID: 2, Buffer: &GPUBufferDesc{Size: uint64(len(idx)), Usage: GPUBufferIndex, Data: idx}},
				{Kind: GPUOpCreateBuffer, ID: 3, Buffer: &GPUBufferDesc{Size: uint64(len(offsets)), Usage: GPUBufferVertex, Data: offsets}},
				{Kind: GPUOpCreateBuffer, ID: 4, Buffer: &GPUBufferDesc{Size: uint64(len(camera)), Usage: GPUBufferUniform, Data: camera}},
				{Kind: GPUOpCreateBuffer, ID: 5, Buffer: &GPUBufferDesc{Size: uint64(len(obj)), Usage: GPUBufferUniform, Data: obj}},
				{Kind: GPUOpCreateBindGroupLayout, ID: 6, BindGroupLayout: layout(GPUStageVertex | GPUStageFragment)},
				{Kind: GPUOpCreateBindGroupLayout, ID: 7, BindGroupLayout: layout(GPUStageVertex)},
				{Kind: GPUOpCreateBindGroup, ID: 8, BindGroup: &GPUBindGroupDesc{Layout: 6, Entries: []GPUBindGroupEntry{{Binding: 0, Buffer: 4, Size: uint64(len(camera))}}}},
				{Kind: GPUOpCreateBindGroup, ID: 9, BindGroup: &GPUBindGroupDesc{Layout: 7, Entries: []GPUBindGroupEntry{{Binding: 0, Buffer: 5, Size: uint64(len(obj))}}}},
				{Kind: GPUOpCreatePipeline, ID: 10, Pipeline: &GPUPipelineDesc{
					Vertex:   GPUShaderStage{IR: ir, EntryPoint: "vs_main"},
					Fragment: GPUShaderStage{IR: ir, EntryPoint: "fs_main"},
					Layouts:  []GPUID{6, 7},
					VertexBuffers: []GPUVertexBufferLayout{
						{Stride: 32, Attributes: []GPUVertexAttribute{
							{Format: GPUVertexFloat32x3, Offset: 0, Location: 0},
							{Format: GPUVertexFloat32x3, Offset: 12, Location: 1},
						}},
						{Stride: 8, StepMode: GPUStepInstance, Attributes: []GPUVertexAttribute{{Format: GPUVertexFloat32x2, Offset: 0, Location: 2}}},
					},
					Targets: []GPUColorTargetState{{Format: GPUFormatRGBA8Unorm, WriteMask: GPUColorWriteAll}},
				}},
			},
			Passes: []GPUPass{{
				ColorAttachments: []GPUColorAttachment{{LoadOp: GPULoadClear, StoreOp: GPUStoreStore, ClearColor: RGB(0x000000)}},
				Commands: []GPUCommand{
					{Kind: GPUCmdSetBindGroup, Slot: 0, ID: 8},
					{Kind: GPUCmdSetBindGroup, Slot: 1, ID: 9},
					{Kind: GPUCmdSetPipeline, ID: 10},
					{Kind: GPUCmdSetVertexBuffer, Slot: 0, ID: 1},
					{Kind: GPUCmdSetVertexBuffer, Slot: 1, ID: 3},
					{Kind: GPUCmdSetIndexBuffer, ID: 2, IndexFormat: GPUIndexUint32},
					{Kind: GPUCmdDrawIndexed, U0: 3 * tris},
				},
			}},
		}
		_, drawErr := dev.Submit(frame)
		// The failed pass stops before it presents, so a second pass that loads the swapchain presents what the first drew.
		if _, err := dev.Submit(GPUFrame{Passes: []GPUPass{{ColorAttachments: []GPUColorAttachment{{LoadOp: GPULoadLoad, StoreOp: GPUStoreStore}}}}}); err != nil {
			t.Fatal(err)
		}
		return dev.SurfaceImage().Pix, drawErr
	}
	serial, serialErr := render(1, true)
	if serialErr == nil {
		t.Fatal("the serial draw read past its index buffer without an error")
	}
	lit := 0
	for i := 0; i < len(serial); i += 4 {
		if serial[i] != 0 {
			lit++
		}
	}
	if lit == 0 || lit == 32*32 {
		t.Fatalf("serial draw lit %d of %d pixels; want the triangles before the bad index and not the rest", lit, 32*32)
	}
	for _, c := range []struct {
		workers     int
		everyCorner bool
	}{{8, true}, {1, false}, {8, false}} {
		got, err := render(c.workers, c.everyCorner)
		if err == nil || err.Error() != serialErr.Error() {
			t.Errorf("error with %d vertex workers and everyCorner %t = %v, want %v", c.workers, c.everyCorner, err, serialErr)
		}
		if !bytes.Equal(got, serial) {
			t.Errorf("pixels with %d vertex workers and everyCorner %t differ from the serial draw", c.workers, c.everyCorner)
		}
	}
}

// TestGPUSoftwareVertexWorkersExit checks that the pool workers that shade vertices have all returned once their device is closed.
func TestGPUSoftwareVertexWorkersExit(t *testing.T) {
	renderVertexScene(t, 64, 36, 4, 1, false, 12)
	before := runtime.NumGoroutine()
	for range 3 {
		renderVertexScene(t, 64, 36, 4, 1, false, 12)
	}
	deadline := time.Now().Add(2 * time.Second)
	for runtime.NumGoroutine() > before && time.Now().Before(deadline) {
		runtime.Gosched()
	}
	if n := runtime.NumGoroutine(); n > before {
		t.Errorf("%d goroutines after three frames, %d before: vertex workers outlived their devices", n, before)
	}
}

// BenchmarkGPUSoftwareManyDraws renders a small frame of many 3D draws, where shading vertices is a large share of the work; run it with -cpu 1,N to see how it scales across cores.
func BenchmarkGPUSoftwareManyDraws(b *testing.B) {
	for b.Loop() {
		renderVertexScene(b, 240, 135, 0, 0, false, 20)
	}
}
