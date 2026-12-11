package hlsl_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
)

func TestCompilePipelineHLSLSM50Constructs(t *testing.T) {
	const litWGSL = `
struct Uniforms {
	mvp: mat4x4<f32>,
	lightDir: vec4<f32>,
}

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(0) @binding(1) var tex: texture_2d<f32>;
@group(0) @binding(2) var samp: sampler;

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
	@location(2) uv: vec2<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) normal: vec3<f32>,
	@location(1) uv: vec2<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = u.mvp * vec4<f32>(in.pos, 1.0);
	out.normal = in.normal;
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let n = normalize(in.normal);
	let l = normalize(u.lightDir.xyz);
	let ndl = max(dot(n, l), 0.0);
	let albedo = textureSample(tex, samp, in.uv);
	let shade = vec3<f32>(0.2) + vec3<f32>(0.8) * ndl;
	return vec4<f32>(albedo.rgb * shade, albedo.a);
}
`
	prog, err := wgsl.CompilePipeline(litWGSL)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	if out.VertexEntry != "vs_main" || out.PixelEntry != "fs_main" {
		t.Fatalf("entries = (%q, %q), want (vs_main, fs_main)", out.VertexEntry, out.PixelEntry)
	}
	if len(out.Registers) != 3 {
		t.Fatalf("registers = %d, want 3: %+v", len(out.Registers), out.Registers)
	}
	if out.Registers[0] != (hlsl.RegisterBinding{Group: 0, Binding: 0, Kind: shaderir.BindingUniformBuffer, Register: 0}) ||
		out.Registers[1] != (hlsl.RegisterBinding{Group: 0, Binding: 1, Kind: shaderir.BindingTexture, Register: 0}) ||
		out.Registers[2] != (hlsl.RegisterBinding{Group: 0, Binding: 2, Kind: shaderir.BindingSampler, Register: 0}) {
		t.Fatalf("unexpected register bindings: %+v", out.Registers)
	}

	// Vector splats must never emit invalid single-arg float3(0.2) which fxc rejects.
	if strings.Contains(out.PixelSource, "float3(0.2)") || strings.Contains(out.PixelSource, "float3(0.8)") {
		t.Errorf("HLSL PS emitted invalid single-arg float3(...) constructor:\n%s", out.PixelSource)
	}
	if !strings.Contains(out.PixelSource, "float3(0.2, 0.2, 0.2)") {
		t.Errorf("HLSL PS missing expanded float3(0.2, 0.2, 0.2):\n%s", out.PixelSource)
	}
	for _, want := range []string{"cbuffer CB0 : register(b0)", "Texture2D B1 : register(t0)", "SamplerState B2 : register(s0)", "mul("} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL VS missing %q:\n%s", want, out.VertexSource)
		}
	}
}

func TestCompilePipelineHLSLStructConstructorAndDiscard(t *testing.T) {
	st := shaderir.Type{
		Main: shaderir.Struct,
		Sub:  []shaderir.Type{{Main: shaderir.Vec3}, {Main: shaderir.Float}},
	}
	p := &shaderir.Program{
		VertexEntry:   "vs_main",
		FragmentEntry: "fs_main",
		VertexFunc: shaderir.VertexFunc{
			Block: &shaderir.Block{
				Stmts: []shaderir.Stmt{{Type: shaderir.Return}},
			},
		},
		FragmentFunc: shaderir.FragmentFunc{
			Block: &shaderir.Block{
				LocalVars: []shaderir.Type{st},
				Stmts: []shaderir.Stmt{
					{
						Type: shaderir.Assign,
						Exprs: []shaderir.Expr{
							{Type: shaderir.LocalVariable, Index: 1},
							{
								Type:       shaderir.StructConstruct,
								StructType: &st,
								Exprs: []shaderir.Expr{
									{Type: shaderir.Call, Exprs: []shaderir.Expr{
										{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec3F},
										{Type: shaderir.LocalVariable, Index: 2},
									}},
									{Type: shaderir.LocalVariable, Index: 2},
								},
							},
						},
					},
					{Type: shaderir.Discard},
				},
			},
		},
	}
	out, err := hlsl.CompilePipeline(p)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	if strings.Contains(out.PixelSource, "(S0){") {
		t.Errorf("HLSL PS emitted invalid C99 compound literal (S0){...}:\n%s", out.PixelSource)
	}
	if !strings.Contains(out.PixelSource, "S0 __make_S0(") || !strings.Contains(out.PixelSource, "__make_S0(") {
		t.Errorf("HLSL PS missing __make_S0 helper constructor:\n%s", out.PixelSource)
	}
	if !strings.Contains(out.PixelSource, "(float3)(l2)") {
		t.Errorf("HLSL PS missing single-arg vector cast (float3)(l2):\n%s", out.PixelSource)
	}
	if !strings.Contains(out.PixelSource, "discard;\n\treturn (float4)0;") {
		t.Errorf("HLSL PS discard missing trailing return:\n%s", out.PixelSource)
	}
}

func TestCompilePipelineHLSLInterpolationAndMatrixConstructor(t *testing.T) {
	p := &shaderir.Program{
		VertexEntry:   "vs_main",
		FragmentEntry: "fs_main",
		Varyings:      []shaderir.Type{{Main: shaderir.Uint}, {Main: shaderir.Vec2}},
		VaryingMeta: []shaderir.StageIO{
			{Location: 0, Interpolation: shaderir.InterpFlat},
			{Location: 1, Interpolation: shaderir.InterpLinear},
		},
		VertexFunc: shaderir.VertexFunc{
			Block: &shaderir.Block{
				Stmts: []shaderir.Stmt{
					{
						Type: shaderir.Assign,
						Exprs: []shaderir.Expr{
							{Type: shaderir.LocalVariable, Index: 0},
							{
								Type: shaderir.Binary,
								Op:   shaderir.MatrixMul,
								Exprs: []shaderir.Expr{
									{
										Type: shaderir.Call,
										Exprs: []shaderir.Expr{
											{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Mat2F},
											{Type: shaderir.LocalVariable, Index: 2},
											{Type: shaderir.LocalVariable, Index: 2},
										},
									},
									{Type: shaderir.LocalVariable, Index: 2},
								},
							},
						},
					},
					{Type: shaderir.Return},
				},
			},
		},
		FragmentFunc: shaderir.FragmentFunc{
			Block: &shaderir.Block{
				Stmts: []shaderir.Stmt{{Type: shaderir.Return, Exprs: []shaderir.Expr{{Type: shaderir.LocalVariable, Index: 0}}}},
			},
		},
	}
	out, err := hlsl.CompilePipeline(p)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	for _, want := range []string{"nointerpolation uint v0 : TEXCOORD0;", "noperspective float2 v1 : TEXCOORD1;", "mul(transpose(float2x2("} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL VS missing %q:\n%s", want, out.VertexSource)
		}
	}
}

func TestCompilePipelineHLSLBufferStructsKeepWGSLOffsets(t *testing.T) {
	const src = `
struct P { s: f32, d: vec3<f32> }
@group(0) @binding(0) var<uniform> u: P;
@group(0) @binding(1) var<storage, read> b: array<P>;
@vertex fn vs_main() -> @builtin(position) vec4<f32> { return vec4<f32>(u.d + b[1].d, u.s + b[1].s); }
@fragment fn fs_main() -> @location(0) vec4<f32> { return vec4<f32>(u.d, u.s); }
@compute @workgroup_size(1) fn cs_main() {}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"struct S0 {\n\tfloat M0;\n\tuint __pad0;\n\tuint __pad1;\n\tuint __pad2;\n\tfloat3 M1;",
		"cbuffer CB0 : register(b0)",
		"ByteAddressBuffer B1 : register(t0)",
		"asfloat(B1.Load(32u))",
		"asfloat(B1.Load3(48u))",
	} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL missing %q:\n%s", want, out.VertexSource)
		}
	}
}

func TestCompilePipelineHLSLRawStorageTypes(t *testing.T) {
	const src = `
struct Inner {
	signed: i32,
	basis: mat2x3f,
	coords: array<vec2u, 2>,
}
struct Data {
	prefix: u32,
	inner: Inner,
	tail: array<vec3f>,
}
@group(0) @binding(0) var<storage, read> data: Data;
@group(0) @binding(1) var<storage, read> words: array<i32>;
@group(0) @binding(2) var<storage, read> grid: array<array<vec2i, 2>, 2>;
@group(0) @binding(3) var<storage, read> strength: f32;

fn color(part: Inner) -> vec3f {
	return part.basis * vec2f(f32(part.signed), f32(part.coords[1].x));
}
@vertex fn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {
	let n = arrayLength(&data.tail) + arrayLength(&words);
	let v = data.tail[i] + data.inner.basis[1] + color(data.inner);
	let s = f32(words[i] + grid[1][i].x) + strength;
	return vec4f(v, f32(n) + s);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatal(err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"ByteAddressBuffer B0 : register(t0);",
		"ByteAddressBuffer B1 : register(t1);",
		"ByteAddressBuffer B2 : register(t2);",
		"ByteAddressBuffer B3 : register(t3);",
		"B0.GetDimensions(size); return (max(size, base) - base) / stride;",
		"__len_B0(80u, 16u)",
		"__len_B1(0u, 4u)",
		"asfloat(B0.Load3((uint(__in.__vertex_id) * 16u + 80u)))",
		"asfloat(B0.Load3(48u))",
		"asint(B0.Load(at))",
		"transpose(float2x3(asfloat(B0.Load3(at)), asfloat(B0.Load3((at + 16u)))))",
		"B0.Load2(at + i * 8u)",
		"asint(B1.Load(uint(__in.__vertex_id) * 4u))",
		"asint(B2.Load2((uint(min(__in.__vertex_id, 1u)) * 8u + 16u)))",
		"asfloat(B3.Load(0u))",
	} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL missing %q:\n%s", want, out.VertexSource)
		}
	}
	if strings.Contains(out.VertexSource, "StructuredBuffer") || strings.Contains(out.VertexSource, "[0];") {
		t.Errorf("HLSL materialized a typed resource or a runtime-sized array:\n%s", out.VertexSource)
	}
	binding := strings.Index(out.VertexSource, "ByteAddressBuffer B0")
	helper := strings.Index(out.VertexSource, "__load_B0_")
	entry := strings.Index(out.VertexSource, " vs_main(")
	if binding < 0 || helper <= binding || entry <= helper {
		t.Errorf("HLSL must declare the raw resource before its load helpers and entry point:\n%s", out.VertexSource)
	}
}

func TestHLSLDiscardReturnsMatchPixelSignature(t *testing.T) {
	const voidSrc = `
@fragment
fn fs_void() {
	discard;
}
`
	vp, err := wgsl.CompilePipeline(voidSrc)
	if err != nil {
		t.Fatal(err)
	}
	vOut, err := hlsl.CompilePipeline(vp.IR)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(vOut.PixelSource, "void fs_void(") || !strings.Contains(vOut.PixelSource, "discard;\n\treturn;") {
		t.Errorf("void HLSL pixel shader discard mismatch:\n%s", vOut.PixelSource)
	}

	const mrtSrc = `
struct Out {
	@location(0) a: vec4<f32>,
	@location(1) b: vec4<f32>,
}
@fragment
fn fs_mrt() -> Out {
	discard;
	var o: Out;
	o.a = vec4<f32>(1.0);
	o.b = vec4<f32>(0.0);
	return o;
}
`
	mp, err := wgsl.CompilePipeline(mrtSrc)
	if err != nil {
		t.Fatal(err)
	}
	mOut, err := hlsl.CompilePipeline(mp.IR)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(mOut.PixelSource, "discard;\n\treturn (FragOut)0;") {
		t.Errorf("MRT HLSL pixel shader discard mismatch:\n%s", mOut.PixelSource)
	}
}

func TestHLSLUniformMat3TrailingPadAndDynamicColumnWrite(t *testing.T) {
	const src = `
struct U {
	m33: mat3x3<f32>,
	s: f32,
	m43: mat4x3<f32>,
	t: f32,
}
@group(0) @binding(0) var<uniform> u: U;
@vertex fn vs_main(@builtin(vertex_index) idx: u32) -> @builtin(position) vec4<f32> {
	var m = u.m43;
	m[idx] = vec3<f32>(u.s, u.t, 1.0);
	let v = u.m33 * m[0];
	return vec4<f32>(v, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"float3x3 M0;\n\tuint __pad0;\n\tfloat M1;",
		"float3x4 M2;\n\tuint __pad4;\n\tfloat M3;",
		"uint __ci = uint(",
		"(l1)[0][__ci] = __col.x;",
		"(l1)[1][__ci] = __col.y;",
		"(l1)[2][__ci] = __col.z;",
		"transpose(l1)[0]",
	} {
		if !strings.Contains(out.VertexSource, want) {
			t.Errorf("HLSL VS missing %q:\n%s", want, out.VertexSource)
		}
	}
}

func TestCompilePipelineHLSLComputeArrayLengthAndRawStorage(t *testing.T) {
	t.Run("compute_struct_embedded_runtime_arrays_read_write_and_atomics", func(t *testing.T) {
		const src = `
struct InBuf {
	tag: u32,
	dirs: array<vec3<f32>>,
}

struct OutBuf {
	count: atomic<u32>,
	minSigned: atomic<i32>,
	lastCount: u32,
	items: array<vec3<f32>>,
}

@group(0) @binding(0) var<storage, read> flat: array<u32>;
@group(0) @binding(1) var<storage, read> srcBuf: InBuf;
@group(0) @binding(2) var<storage, read_write> dstBuf: OutBuf;

@compute @workgroup_size(8)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let nFlat = arrayLength(&flat);
	let nSrc = arrayLength(&srcBuf.dirs);
	let nDst = arrayLength(&dstBuf.items);
	if (gid.x < nDst && gid.x < nSrc) {
		dstBuf.items[gid.x] = srcBuf.dirs[gid.x] + vec3<f32>(f32(nFlat), f32(srcBuf.tag), f32(nDst));
		dstBuf.items[gid.x].y = 2.5;
	}
	if (gid.x == 0u) {
		dstBuf.lastCount = atomicAdd(&dstBuf.count, 1u);
		let _ = atomicMin(&dstBuf.minSigned, -5i);
	}
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"StructuredBuffer<uint> B0 : register(t0);",
			"ByteAddressBuffer B1 : register(t1);",
			"RWByteAddressBuffer B2 : register(u0);",
			"uint __len_B0() { uint __n = 0u, __s = 0u; B0.GetDimensions(__n, __s); return __n; }",
			"uint __len_B1(uint base, uint stride) { uint size; B1.GetDimensions(size); return (max(size, base) - base) / stride; }",
			"uint __len_B2(uint base, uint stride) { uint size; B2.GetDimensions(size); return (max(size, base) - base) / stride; }",
			"__len_B0()",
			"__len_B1(16u, 16u)",
			"__len_B2(16u, 16u)",
			"asfloat(B1.Load3((uint((__global_invocation_id).x) * 16u + 16u)))",
			"B2.Store3((uint((__global_invocation_id).x) * 16u + 16u), asuint(",
			"B2.Store((uint((__global_invocation_id).x) * 16u + 20u), asuint(2.5))",
			"B2.InterlockedAdd(0u, 1u, l3);",
			"B2.Store(8u, l3);",
			"B2.InterlockedCompareExchange(__addr, __cur, asuint(__next), __prev);",
		} {
			if !strings.Contains(out.ComputeSource, want) {
				t.Errorf("HLSL CS missing %q:\n%s", want, out.ComputeSource)
			}
		}
		if strings.Contains(out.ComputeSource, "[0];") {
			t.Errorf("HLSL CS materialized an invalid zero-length array typedef:\n%s", out.ComputeSource)
		}
		if strings.Contains(out.ComputeSource, "l1 = 0u;") || strings.Contains(out.ComputeSource, "l2 = 0u;") {
			t.Errorf("HLSL CS lowered struct-embedded arrayLength to 0u:\n%s", out.ComputeSource)
		}
	})

	t.Run("compute_struct_embedded_struct_array_store_and_load_helpers", func(t *testing.T) {
		const src = `
struct Particle {
	pos: vec3<f32>,
	mass: f32,
}

struct ParticleBuffer {
	count: u32,
	items: array<Particle>,
}

@group(0) @binding(0) var<storage, read> inBuf: ParticleBuffer;
@group(0) @binding(1) var<storage, read_write> outBuf: ParticleBuffer;

@compute @workgroup_size(4)
fn step(@builtin(global_invocation_id) gid: vec3<u32>) {
	let n = arrayLength(&inBuf.items);
	let m = arrayLength(&outBuf.items);
	if (gid.x < n && gid.x < m) {
		let p = inBuf.items[gid.x];
		outBuf.items[gid.x] = p;
	}
	if (gid.x == 0u) {
		outBuf.count = m;
	}
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := hlsl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("hlsl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"ByteAddressBuffer B0 : register(t0);",
			"RWByteAddressBuffer B1 : register(u0);",
			"__len_B0(16u, 16u)",
			"__len_B1(16u, 16u)",
			"__load_B0_",
			"__store_B1_",
			"B1.Store(0u, l1);",
		} {
			if !strings.Contains(out.ComputeSource, want) {
				t.Errorf("HLSL CS missing %q:\n%s", want, out.ComputeSource)
			}
		}
		if strings.Contains(out.ComputeSource, "StructuredBuffer") || strings.Contains(out.ComputeSource, "[0];") {
			t.Errorf("HLSL CS materialized StructuredBuffer or zero-length array:\n%s", out.ComputeSource)
		}
	})
}
