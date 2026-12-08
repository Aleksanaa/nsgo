package driver

import (
	"bytes"
	"fmt"
	"math"
	"runtime"
	"sync"
	"testing"
	"time"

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

func TestGPUSoftwareAggregateLocals(t *testing.T) {
	const src = `
struct Cell { value: f32 }
alias Cells = array<Cell, 2>;
struct Values { cells: Cells }
struct Result { data: Values }
struct Stage {
	@builtin(position) pos: vec4<f32>,
	@location(0) previous: f32,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> Stage {
	var v: Values;
	var out: Stage;
	out.pos = vec4<f32>(pos, 0.0, 1.0);
	out.previous = v.cells[0].value;
	v.cells[0].value = 1.0;
	return out;
}

fn makeResult(x: f32, fill: bool) -> Result {
	var v: Values;
	if fill {
		v.cells[0].value = x;
	}
	return Result(v);
}

fn difference(a: Result, b: Result) -> f32 {
	return a.data.cells[0].value - b.data.cells[0].value;
}

@fragment
fn fs_main(in: Stage) -> @location(0) vec4<f32> {
	var v: Values;
	let previous = v.cells[0].value;
	v.cells[0].value = 0.5;
	let copied = v;
	v.cells[0].value = 0.75;

	var carry = 0.0;
	for (var i = 0; i < 2; i = i + 1) {
		var block: Values;
		carry = carry + block.cells[0].value;
		block.cells[0] = v.cells[0];
	}

	// Both makeResult calls use the same frame. The second must start at zero
	// and must not change the aggregate captured by the first argument.
	let blue = difference(makeResult(1.0, true), makeResult(0.0, false));
	return vec4<f32>(previous + in.previous + carry, copied.cells[0].value, blue, 1.0);
}
`
	p, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatal(err)
	}
	for _, workers := range []int{1, 2} {
		t.Run(fmt.Sprintf("workers=%d", workers), func(t *testing.T) {
			dev := NewGPUSoftwareDevice(8, 8, GPUViewConfig{ColorFormat: GPUFormatRGBA8Unorm})
			defer dev.Close()
			dev.rasterWorkers = workers
			vertices := packF32s(-1, -1, 3, -1, -1, 3)
			_, err := dev.Submit(GPUFrame{
				Ops: []GPUResourceOp{
					{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(len(vertices)), Usage: GPUBufferVertex, Data: vertices}},
					{Kind: GPUOpCreatePipeline, ID: 2, Pipeline: &GPUPipelineDesc{
						Vertex:   GPUShaderStage{IR: p.IR, EntryPoint: "vs_main"},
						Fragment: GPUShaderStage{IR: p.IR, EntryPoint: "fs_main"},
						VertexBuffers: []GPUVertexBufferLayout{{
							Stride: 8, Attributes: []GPUVertexAttribute{{Format: GPUVertexFloat32x2, Location: 0}},
						}},
						Targets: []GPUColorTargetState{{Format: GPUFormatRGBA8Unorm, WriteMask: GPUColorWriteAll}},
					}},
				},
				Passes: []GPUPass{{
					ColorAttachments: []GPUColorAttachment{{LoadOp: GPULoadClear, StoreOp: GPUStoreStore}},
					Commands: []GPUCommand{
						{Kind: GPUCmdSetPipeline, ID: 2},
						{Kind: GPUCmdSetVertexBuffer, ID: 1},
						{Kind: GPUCmdDraw, U0: 3},
					},
				}},
			})
			if err != nil {
				t.Fatal(err)
			}
			want := []byte{0, 128, 255, 255}
			pixels := dev.SurfaceImage().Pix
			for i := 0; i < len(pixels); i += 4 {
				if got := pixels[i : i+4]; !bytes.Equal(got, want) {
					t.Fatalf("pixel %d = %v, want %v", i/4, got, want)
				}
			}
		})
	}
}

// BenchmarkGPUSoftwareAggregateLocals isolates stage and loop-local
// initialization from rasterization and from aggregate copies on assignment.
func BenchmarkGPUSoftwareAggregateLocals(b *testing.B) {
	const src = `
struct Cell { data: vec4<f32> }
struct Values { cells: array<Cell, 8> }
@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	var root: Values;
	for (var i = 0; i < 4; i = i + 1) {
		var scope: Values;
		root.cells[0].data = root.cells[0].data + scope.cells[i].data;
		scope.cells[3].data = pos;
	}
	return root.cells[0].data;
}
`
	p, err := wgsl.CompilePipeline(src)
	if err != nil {
		b.Fatal(err)
	}
	prog := p.IR
	block := prog.FragmentFunc.Block
	ctx := softDrawCtx{
		prog:       prog,
		sp:         newSoftProgram(prog),
		fragLocals: make([]irVal, block.LocalVarIndexOffset+len(block.LocalVars)),
	}
	pos := [4]float32{1, 1, 0, 1}
	ctx.runFragment(pos, nil, true)
	b.ReportAllocs()
	for b.Loop() {
		ctx.runFragment(pos, nil, true)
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

// buildRasterPoolProgram returns a shaderir.Program with two attributes, one varying, one uniform binding, and a helper function call, exercising rasterBatch, bindingCache, fragLocals, interpVaryings, and callStack without struct-local allocations.
func buildRasterPoolProgram() *shaderir.Program {
	vec4T := shaderir.Type{Main: shaderir.Vec4}
	return &shaderir.Program{
		VertexEntry:   "vs_main",
		FragmentEntry: "fs_main",
		Attributes:    []shaderir.Type{vec4T, vec4T},
		AttributeMeta: []shaderir.StageIO{
			{Name: "pos", Location: 0},
			{Name: "color", Location: 1},
		},
		Varyings:    []shaderir.Type{vec4T},
		VaryingMeta: []shaderir.StageIO{{Name: "color", Location: 0, Interpolation: shaderir.InterpPerspective}},
		Bindings: []shaderir.Binding{{
			Name:    "tint",
			Group:   0,
			Binding: 0,
			Kind:    shaderir.BindingUniformBuffer,
			Type:    vec4T,
		}},
		Funcs: []shaderir.Func{{
			Index:    0,
			InParams: []shaderir.Type{vec4T, vec4T},
			Return:   vec4T,
			Block: &shaderir.Block{
				LocalVarIndexOffset: 2,
				Stmts: []shaderir.Stmt{{
					Type: shaderir.Return,
					Exprs: []shaderir.Expr{{
						Type: shaderir.Binary,
						Op:   shaderir.ComponentWiseMul,
						Exprs: []shaderir.Expr{
							{Type: shaderir.LocalVariable, Index: 0},
							{Type: shaderir.LocalVariable, Index: 1},
						},
					}},
				}},
			},
		}},
		VertexFunc: shaderir.VertexFunc{
			Block: &shaderir.Block{
				LocalVarIndexOffset: 4,
				Stmts: []shaderir.Stmt{
					{Type: shaderir.Assign, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 2}, {Type: shaderir.LocalVariable, Index: 0}}},
					{Type: shaderir.Assign, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 3}, {Type: shaderir.LocalVariable, Index: 1}}},
					{Type: shaderir.Return},
				},
			},
		},
		FragmentFunc: shaderir.FragmentFunc{
			Block: &shaderir.Block{
				LocalVarIndexOffset: 2,
				Stmts: []shaderir.Stmt{{
					Type: shaderir.Return,
					Exprs: []shaderir.Expr{{
						Type: shaderir.Call,
						Exprs: []shaderir.Expr{
							{Type: shaderir.FunctionExpr, Index: 0},
							{Type: shaderir.LocalVariable, Index: 1},
							{Type: shaderir.BindingVariable, Index: 0},
						},
					}},
				}},
			},
		},
	}
}

// setupRasterTiledDraws creates a w x h device with draws separate tiled meshes (each a 2x2 grid of 8 triangles covering a portion of the target) for steady-state allocation and small-frame scaling tests.
func setupRasterTiledDraws(tb testing.TB, w, h, workers, draws int, ir *shaderir.Program, uniforms []byte, stride uint64, layout []GPUVertexBufferLayout, emitVert func(out []float32, x, y, z float32) []float32) (*GPUSoftwareDevice, GPUFrame) {
	tb.Helper()
	dev := NewGPUSoftwareDevice(w, h, GPUViewConfig{ColorFormat: GPUFormatRGBA8Unorm, DepthFormat: GPUFormatDepth24Plus})
	dev.rasterWorkers = workers

	cols := 6
	rows := (draws + cols - 1) / cols
	cellW := 2.0 / float32(cols)
	cellH := 2.0 / float32(rows)

	var ops []GPUResourceOp
	ops = append(ops,
		GPUResourceOp{Kind: GPUOpCreateBuffer, ID: 1, Buffer: &GPUBufferDesc{Size: uint64(len(uniforms)), Usage: GPUBufferUniform, Data: uniforms}},
		GPUResourceOp{Kind: GPUOpCreateBindGroupLayout, ID: 2, BindGroupLayout: &GPUBindGroupLayoutDesc{
			Entries: []GPUBindGroupLayoutEntry{{Binding: 0, Visibility: GPUStageFragment, Type: GPUBindingUniform}},
		}},
		GPUResourceOp{Kind: GPUOpCreateBindGroup, ID: 3, BindGroup: &GPUBindGroupDesc{
			Layout:  2,
			Entries: []GPUBindGroupEntry{{Binding: 0, Buffer: 1, Size: uint64(len(uniforms))}},
		}},
		GPUResourceOp{Kind: GPUOpCreatePipeline, ID: 4, Pipeline: &GPUPipelineDesc{
			Vertex:        GPUShaderStage{IR: ir, EntryPoint: "vs_main"},
			Fragment:      GPUShaderStage{IR: ir, EntryPoint: "fs_main"},
			Layouts:       []GPUID{2},
			VertexBuffers: layout,
			DepthStencil:  &GPUDepthStencilState{Format: GPUFormatDepth24Plus, DepthWrite: true, DepthCompare: GPUCompareLess},
			Targets:       []GPUColorTargetState{{Format: GPUFormatRGBA8Unorm, WriteMask: GPUColorWriteAll}},
		}},
	)
	cmds := []GPUCommand{
		{Kind: GPUCmdSetBindGroup, Slot: 0, ID: 3},
		{Kind: GPUCmdSetPipeline, ID: 4},
	}
	const sub = 2
	for d := range draws {
		c := d % cols
		r := d / cols
		xBase := -1 + float32(c)*cellW
		yBase := -1 + float32(r)*cellH
		stepX := cellW / sub
		stepY := cellH / sub
		var verts []float32
		for sy := range sub {
			for sx := range sub {
				x0, y0 := xBase+float32(sx)*stepX, yBase+float32(sy)*stepY
				x1, y1 := x0+stepX, y0+stepY
				z := float32(0.4) + 0.01*float32(d%5)
				verts = emitVert(verts, x0, y0, z)
				verts = emitVert(verts, x1, y0, z)
				verts = emitVert(verts, x1, y1, z)
				verts = emitVert(verts, x0, y0, z)
				verts = emitVert(verts, x1, y1, z)
				verts = emitVert(verts, x0, y1, z)
			}
		}
		vbData := packF32s(verts...)
		vbID := GPUID(10 + d)
		ops = append(ops, GPUResourceOp{
			Kind:   GPUOpCreateBuffer,
			ID:     vbID,
			Buffer: &GPUBufferDesc{Size: uint64(len(vbData)), Usage: GPUBufferVertex, Data: vbData},
		})
		cmds = append(cmds,
			GPUCommand{Kind: GPUCmdSetVertexBuffer, Slot: 0, ID: vbID},
			GPUCommand{Kind: GPUCmdDraw, U0: uint32(len(vbData) / int(stride))},
		)
	}
	if _, err := dev.Submit(GPUFrame{Ops: ops}); err != nil {
		tb.Fatal(err)
	}
	frame := GPUFrame{
		Passes: []GPUPass{{
			ColorAttachments: []GPUColorAttachment{{LoadOp: GPULoadClear, StoreOp: GPUStoreStore, ClearColor: RGB(0x10141c)}},
			DepthStencil:     &GPUDepthStencilAttachment{DepthLoadOp: GPULoadClear, DepthStoreOp: GPUStoreStore, ClearDepth: 1},
			Commands:         cmds,
		}},
	}
	return dev, frame
}

func TestGPUSoftwareRasterPoolReuseAndWorkerChanges(t *testing.T) {
	ir := buildRasterPoolProgram()
	uniforms := packF32s(0.9, 0.8, 0.7, 0.6)
	layout := []GPUVertexBufferLayout{{Stride: 32, Attributes: []GPUVertexAttribute{
		{Format: GPUVertexFloat32x4, Offset: 0, Location: 0},
		{Format: GPUVertexFloat32x4, Offset: 16, Location: 1},
	}}}
	// Build a 20x20 grid (800 triangles > rasterBatchTris=512, forcing multiple batch flushes) plus a 12-triangle alpha-blended fan.
	gridVerts, fanVerts := rasterLitScene(20)
	packPosColor := func(src []float32) []byte {
		out := make([]float32, 0, len(src)/6*8)
		for i := 0; i+5 < len(src); i += 6 {
			out = append(out,
				src[i], src[i+1], src[i+2], 1,
				src[i+3]*0.5+0.5, src[i+4]*0.5+0.5, 0.4, 1,
			)
		}
		return packF32s(out...)
	}
	gridData, fanData := packPosColor(gridVerts), packPosColor(fanVerts)
	alpha := &GPUBlendState{
		Color: GPUBlendComponent{SrcFactor: GPUBlendSrcAlpha, DstFactor: GPUBlendOneMinusSrcAlpha, Operation: GPUBlendAdd},
		Alpha: GPUBlendComponent{SrcFactor: GPUBlendOne, DstFactor: GPUBlendOneMinusSrcAlpha, Operation: GPUBlendAdd},
	}
	setup := func(workers int) (*GPUSoftwareDevice, GPUFrame) {
		dev := NewGPUSoftwareDevice(160, 120, GPUViewConfig{ColorFormat: GPUFormatRGBA8Unorm, DepthFormat: GPUFormatDepth24Plus})
		dev.rasterWorkers = workers
		// Vertex shading shares the pool; shading serially keeps its size down to the raster workers this test counts.
		dev.vertexWorkers = 1
		_, err := dev.Submit(GPUFrame{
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
		})
		if err != nil {
			t.Fatal(err)
		}
		frame := GPUFrame{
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
					{Kind: GPUCmdDraw, U0: 0}, // empty draw exercises zero-triangle fast path
					{Kind: GPUCmdDraw, U0: uint32(len(fanVerts) / 6)},
				},
			}},
		}
		return dev, frame
	}

	serialDev, serialFrame := setup(1)
	defer serialDev.Close()
	if _, err := serialDev.Submit(serialFrame); err != nil {
		t.Fatal(err)
	}
	want := serialDev.SurfaceImage().Pix

	dev, frame := setup(2)
	defer dev.Close()
	var pool *rasterPool
	var batchTrisCap, batchVaryingsCap int
	for _, workers := range []int{2, 8, 3, 1, 4, 8} {
		dev.rasterWorkers = workers
		if _, err := dev.Submit(frame); err != nil {
			t.Fatalf("workers=%d: %v", workers, err)
		}
		if got := dev.SurfaceImage().Pix; !bytes.Equal(got, want) {
			t.Fatalf("workers=%d: output differs from serial render", workers)
		}
		if workers > 1 {
			if dev.rasterPool == nil {
				t.Fatalf("workers=%d: expected persistent rasterPool", workers)
			}
			if pool == nil {
				pool = dev.rasterPool
				batchTrisCap = cap(pool.batch.tris)
				batchVaryingsCap = cap(pool.batch.varyings)
			} else if dev.rasterPool != pool {
				t.Fatalf("workers=%d: rasterPool was recreated instead of reused", workers)
			} else if cap(pool.batch.tris) != batchTrisCap || cap(pool.batch.varyings) != batchVaryingsCap {
				t.Fatalf("workers=%d: batch buffers reallocated (tris cap %d->%d, varyings cap %d->%d)",
					workers, batchTrisCap, cap(pool.batch.tris), batchVaryingsCap, cap(pool.batch.varyings))
			}
		}
	}
	if len(pool.workers) != 8 {
		t.Fatalf("pool grew to %d workers, want 8", len(pool.workers))
	}

	// Verify pipelined execution reuses the pool cleanly and shuts down on Close.
	dev.SetPipelined(true)
	if _, err := dev.Submit(frame); err != nil {
		t.Fatalf("pipelined submit: %v", err)
	}
	dev.WaitIdle()
	if got := dev.SurfaceImage().Pix; !bytes.Equal(got, want) {
		t.Fatal("pipelined parallel render differs from serial render")
	}
	if dev.rasterPool != pool {
		t.Fatal("pipelined submit did not reuse existing rasterPool")
	}
	dev.Close()
	if !pool.stopped.Load() {
		t.Fatal("expected rasterPool to stop on Close after pipelined execution")
	}
}

func TestGPUSoftwareRasterPoolSteadyStateAllocs(t *testing.T) {
	ir := buildRasterPoolProgram()
	uniforms := packF32s(0.9, 0.8, 0.7, 1.0)
	layout := []GPUVertexBufferLayout{{Stride: 32, Attributes: []GPUVertexAttribute{
		{Format: GPUVertexFloat32x4, Offset: 0, Location: 0},
		{Format: GPUVertexFloat32x4, Offset: 16, Location: 1},
	}}}
	emit := func(out []float32, x, y, z float32) []float32 {
		return append(out, x, y, z, 1, x*0.5+0.5, y*0.5+0.5, 0.4, 1)
	}
	serialDev, serialFrame := setupRasterTiledDraws(t, 240, 135, 1, 33, ir, uniforms, 32, layout, emit)
	defer serialDev.Close()
	if _, err := serialDev.Submit(serialFrame); err != nil {
		t.Fatal(err)
	}

	dev, frame := setupRasterTiledDraws(t, 240, 135, 4, 33, ir, uniforms, 32, layout, emit)
	defer dev.Close()
	// Warm up the persistent worker pool, batch slices, and pass scratch buffers.
	for range 2 {
		if _, err := dev.Submit(frame); err != nil {
			t.Fatal(err)
		}
	}
	if !bytes.Equal(dev.SurfaceImage().Pix, serialDev.SurfaceImage().Pix) {
		t.Fatal("parallel 33-draw tiled render differs from serial render")
	}
	allocs := testing.AllocsPerRun(5, func() {
		if _, err := dev.Submit(frame); err != nil {
			t.Fatal(err)
		}
	})
	if allocs != 0 {
		t.Fatalf("steady-state 33-draw parallel frame allocated %.1f times, want 0", allocs)
	}
}

func TestGPUSoftwareRasterPoolCloseAndCleanup(t *testing.T) {
	ir := buildRasterPoolProgram()
	uniforms := packF32s(0.9, 0.8, 0.7, 1.0)
	layout := []GPUVertexBufferLayout{{Stride: 32, Attributes: []GPUVertexAttribute{
		{Format: GPUVertexFloat32x4, Offset: 0, Location: 0},
		{Format: GPUVertexFloat32x4, Offset: 16, Location: 1},
	}}}
	emit := func(out []float32, x, y, z float32) []float32 {
		return append(out, x, y, z, 1, x*0.5+0.5, y*0.5+0.5, 0.4, 1)
	}

	t.Run("CloseAndReuseAfterClose", func(t *testing.T) {
		dev, frame := setupRasterTiledDraws(t, 160, 120, 4, 4, ir, uniforms, 32, layout, emit)
		if _, err := dev.Submit(frame); err != nil {
			t.Fatal(err)
		}
		first := dev.SurfaceImage().Pix
		pool := dev.rasterPool
		if pool == nil || len(pool.workers) != 4 {
			t.Fatalf("expected 4-worker rasterPool after parallel draw, got %v", pool)
		}
		dev.Close()
		dev.Close() // idempotent
		if dev.rasterPool != nil {
			t.Fatal("expected rasterPool to be cleared on Close")
		}
		if !pool.stopped.Load() {
			t.Fatal("expected rasterPool workers to stop on Close")
		}
		// Submitting after Close lazily creates a fresh pool and renders identical pixels.
		if _, err := dev.Submit(frame); err != nil {
			t.Fatal(err)
		}
		if got := dev.SurfaceImage().Pix; !bytes.Equal(got, first) {
			t.Fatal("render after Close differs from initial render")
		}
		pool2 := dev.rasterPool
		if pool2 == nil || pool2 == pool {
			t.Fatal("expected a new rasterPool after Submit following Close")
		}
		dev.Close()
		if !pool2.stopped.Load() {
			t.Fatal("expected recreated rasterPool to stop on Close")
		}
	})

	t.Run("GCCleanupWithoutClose", func(t *testing.T) {
		var pool *rasterPool
		func() {
			dev, frame := setupRasterTiledDraws(t, 160, 120, 4, 4, ir, uniforms, 32, layout, emit)
			if _, err := dev.Submit(frame); err != nil {
				t.Fatal(err)
			}
			pool = dev.rasterPool
			if pool == nil {
				t.Fatal("expected rasterPool to be created")
			}
		}()
		deadline := time.Now().Add(3 * time.Second)
		for !pool.stopped.Load() && time.Now().Before(deadline) {
			runtime.GC()
			time.Sleep(10 * time.Millisecond)
		}
		if !pool.stopped.Load() {
			t.Fatal("rasterPool was not stopped by runtime.AddCleanup after GPUSoftwareDevice became unreachable")
		}
	})
}

func BenchmarkGPUSoftwareSmallFrameManyDraws(b *testing.B) {
	ir := buildRasterPoolProgram()
	uniforms := packF32s(0.9, 0.8, 0.7, 1.0)
	layout := []GPUVertexBufferLayout{{Stride: 32, Attributes: []GPUVertexAttribute{
		{Format: GPUVertexFloat32x4, Offset: 0, Location: 0},
		{Format: GPUVertexFloat32x4, Offset: 16, Location: 1},
	}}}
	emit := func(out []float32, x, y, z float32) []float32 {
		return append(out, x, y, z, 1, x*0.5+0.5, y*0.5+0.5, 0.4, 1)
	}
	for _, workers := range []int{1, 0} {
		name := "serial"
		if workers == 0 {
			name = "parallel"
		}
		b.Run(fmt.Sprintf("%s/240x135/33draws", name), func(b *testing.B) {
			dev, frame := setupRasterTiledDraws(b, 240, 135, workers, 33, ir, uniforms, 32, layout, emit)
			defer dev.Close()
			if _, err := dev.Submit(frame); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				if _, err := dev.Submit(frame); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
