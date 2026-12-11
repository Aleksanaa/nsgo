package msl_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
	"github.com/nsgo-dev/nsgo/internal/shaderir/glsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/hlsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir/msl"
	irwgsl "github.com/nsgo-dev/nsgo/internal/shaderir/wgsl"
)

func TestCompilePipelineVec3HostShareableLayouts(t *testing.T) {
	t.Run("vec3_followed_by_scalar_in_uniform_and_storage", func(t *testing.T) {
		const src = `
struct Packet {
	d: vec3<f32>,
	s: f32,
}

@group(0) @binding(0) var<uniform> u: Packet;
@group(0) @binding(1) var<storage, read> arr: array<Packet>;

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	let p = arr[1u];
	return vec4<f32>(u.d + p.d, u.s + p.s);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct alignas(16) S0 {",
			"\tpacked_float3 M0;",
			"\tfloat M1;",
			"float3((B0).M0)",
			"float3((l1).M0)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
		if strings.Contains(out.Source, "__pad") {
			t.Errorf("MSL emitted unexpected padding in tightly packed {vec3, f32}:\n%s", out.Source)
		}
	})

	t.Run("leading_and_trailing_padding_for_vec3_and_ivec3_uvec3", func(t *testing.T) {
		const src = `
struct Mixed {
	lead: f32,
	fv: vec3<f32>,
	afterF: f32,
	iv: vec3<i32>,
	afterI: i32,
	uv: vec3<u32>,
	tail: vec3<f32>,
}

@group(0) @binding(0) var<uniform> m: Mixed;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let fsum = m.fv + m.tail + vec3<f32>(m.lead + m.afterF);
	let isum = f32(m.iv.x + m.afterI);
	let usum = f32(m.uv.z);
	return vec4<f32>(fsum.x + isum, fsum.y + usum, fsum.z, 1.0);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		st := prog.IR.Bindings[0].Type
		if st.StorageStructFieldOffset(0) != 0 || st.StorageStructFieldOffset(1) != 16 || st.StorageStructFieldOffset(2) != 28 ||
			st.StorageStructFieldOffset(3) != 32 || st.StorageStructFieldOffset(4) != 44 || st.StorageStructFieldOffset(5) != 48 ||
			st.StorageStructFieldOffset(6) != 64 || st.StorageSizeBytes() != 80 {
			t.Fatalf("unexpected WGSL layout: size=%d offsets=[%d %d %d %d %d %d %d]",
				st.StorageSizeBytes(),
				st.StorageStructFieldOffset(0), st.StorageStructFieldOffset(1), st.StorageStructFieldOffset(2),
				st.StorageStructFieldOffset(3), st.StorageStructFieldOffset(4), st.StorageStructFieldOffset(5), st.StorageStructFieldOffset(6))
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct alignas(16) S0 {",
			"\tfloat M0;\n\tuchar __pad0[12];\n\tpacked_float3 M1;\n\tfloat M2;\n\tpacked_int3 M3;\n\tint M4;\n\tpacked_uint3 M5;\n\tuchar __pad1[4];\n\tpacked_float3 M6;\n\tuchar __pad2[4];",
			"float3((B0).M1)",
			"int3((B0).M3)",
			"uint3((B0).M5)",
			"float3((B0).M6)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
	})

	t.Run("vec3_followed_by_vec2_and_nested_structs", func(t *testing.T) {
		const src = `
struct Inner {
	v: vec3<f32>,
}

struct Outer {
	tag: f32,
	inner: Inner,
	pair: vec2<f32>,
	v3: vec3<f32>,
	v2: vec2<f32>,
}

@group(0) @binding(0) var<uniform> o: Outer;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(o.inner.v + o.v3, o.tag + o.pair.x + o.v2.y);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct alignas(16) S0 {\n\tpacked_float3 M0;\n\tuchar __pad0[4];\n};",
			"struct S1 {\n\tfloat M0;\n\tS0 M1;\n\tfloat2 M2;\n\tuchar __pad0[8];\n\tpacked_float3 M3;\n\tfloat2 M4;\n};",
			"float3(((B0).M1).M0)",
			"float3((B0).M3)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
	})

	t.Run("arrays_of_vec3_keep_unpacked_float3_stride_16", func(t *testing.T) {
		const src = `
struct Uniforms {
	pts: array<vec3<f32>, 3>,
	scale: f32,
}

struct RuntimeBuf {
	count: u32,
	dirs: array<vec3<f32>>,
}

@group(0) @binding(0) var<uniform> u: Uniforms;
@group(0) @binding(1) var<storage, read> rb: RuntimeBuf;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(u.pts[2] + rb.dirs[1], u.scale + f32(rb.count));
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct S0 {\n\tarray<float3, 3> M0;\n\tfloat M1;\n};",
			"struct S1 {\n\tuint M0;\n\tfloat3 M1[1];\n};",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
		if strings.Contains(out.Source, "packed_float3") {
			t.Errorf("array<vec3<f32>> must keep unpacked float3 (stride 16), got:\n%s", out.Source)
		}
	})

	t.Run("matrices_mat2x3_mat3x3_mat4x3_followed_by_scalar", func(t *testing.T) {
		const src = `
struct Mats {
	m23: mat2x3<f32>,
	s0: f32,
	m33: mat3x3<f32>,
	s1: f32,
	m43: mat4x3<f32>,
	s2: f32,
}

@group(0) @binding(0) var<uniform> u: Mats;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let a = u.m23 * vec2<f32>(1.0, 2.0);
	let b = u.m33 * a;
	let c = u.m43 * vec4<f32>(b, u.s0 + u.s1 + u.s2);
	return vec4<f32>(c, 1.0);
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct S0 {\n\tfloat2x3 M0;\n\tfloat M1;\n\tfloat3x3 M2;\n\tfloat M3;\n\tfloat4x3 M4;\n\tfloat M5;\n};",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
	})

	t.Run("local_only_structs_keep_float3_while_shared_structs_convert_cleanly", func(t *testing.T) {
		const src = `
struct Shared {
	lead: f32,
	v: vec3<f32>,
	s: f32,
}

struct LocalOnly {
	v: vec3<f32>,
	s: f32,
}

@group(0) @binding(0) var<storage, read> src: array<Shared>;
@group(0) @binding(1) var<storage, read_write> dst: array<Shared>;

fn bump(p: Shared) -> Shared {
	var localOnly = LocalOnly(p.v, p.s);
	return Shared(p.lead, localOnly.v + vec3<f32>(1.0, 2.0, 3.0), localOnly.s + 0.5);
}

@compute @workgroup_size(1)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let i = gid.x;
	var cur = bump(src[i]);
	cur.v.x += 2.0;
	cur.v = cur.v * 2.0;
	dst[i] = cur;
	dst[i].v = vec3<f32>(4.0, 5.0, 6.0);
	dst[i].v.y += 1.0;
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		for _, want := range []string{
			"struct alignas(16) S0 {\n\tfloat M0;\n\tuchar __pad0[12];\n\tpacked_float3 M1;\n\tfloat M2;\n};",
			"S0 __make_S0(float a0, float3 a1, float a2) {",
			"r.M1 = packed_float3(a1);",
			"struct S1 {\n\tfloat3 M0;\n\tfloat M1;\n};",
			"S1{float3((l0).M1), (l0).M2}",
			"__make_S0((l0).M0, ((l1).M0 + float3(1.0f, 2.0f, 3.0f)), ((l1).M1 + 0.5f))",
			"((l1).M1).x = ((float3((l1).M1)).x + 2.0f);",
			"(l1).M1 = packed_float3((float3((l1).M1) * 2.0f));",
			"((B1)[l0]).M1 = packed_float3(float3(4.0f, 5.0f, 6.0f));",
			"(((B1)[l0]).M1).y = ((float3(((B1)[l0]).M1)).y + 1.0f);",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
	})
}

func TestCompilePipelineUniformNaturalSize(t *testing.T) {
	const src = `
struct ScalarQuad { r: f32, g: f32, b: f32, a: f32 }
struct Uniforms { colors: array<ScalarQuad, 2>, tail: f32 }
@group(0) @binding(0) var<uniform> u: Uniforms;
@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(u.colors[1].g, u.tail, u.colors[0].b, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatal(err)
	}
	st := prog.IR.Bindings[0].Type
	if off, size, align := st.StorageStructFieldOffset(1), st.StorageSizeBytes(), st.StorageAlignBytes(); off != 32 || size != 36 || align != 4 {
		t.Fatalf("WGSL tail offset, size, alignment = %d, %d, %d; want 32, 36, 4", off, size, align)
	}
	out, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatal(err)
	}
	// No extra alignment or padding: in Metal, S0 is 16 bytes aligned
	// to 4, so S1 has a 32-byte array, then a float, and is 36 bytes.
	for _, want := range []string{
		"struct S0 {\n\tfloat M0;\n\tfloat M1;\n\tfloat M2;\n\tfloat M3;\n};",
		"struct S1 {\n\tarray<S0, 2> M0;\n\tfloat M1;\n};",
	} {
		if !strings.Contains(out.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, out.Source)
		}
	}
}

// TestStructOffsetsMatchWGSLInIRAndMSL checks the IR's WGSL offsets and the MSL struct that pads to them; the GLSL, HLSL and WGSL writers are only checked to accept the struct. HLSL lays it out by cbuffer and StructuredBuffer packing, a gap the roadmap records.
func TestStructOffsetsMatchWGSLInIRAndMSL(t *testing.T) {
	const src = `
struct Packet {
	d: vec3<f32>,
	s: f32,
	lead: f32,
	tail: vec3<f32>,
}

@group(0) @binding(0) var<uniform> u: Packet;
@group(0) @binding(1) var<storage, read> buf: array<Packet>;

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let p = buf[0];
	return vec4<f32>(u.d + p.tail, u.s + p.lead);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	st := prog.IR.Bindings[0].Type
	if got := [4]int{st.StorageStructFieldOffset(0), st.StorageStructFieldOffset(1), st.StorageStructFieldOffset(2), st.StorageStructFieldOffset(3)}; got != [4]int{0, 12, 16, 32} {
		t.Fatalf("WGSL offsets = %v, want [0 12 16 32]", got)
	}
	if st.StorageSizeBytes() != 48 || st.StorageStride() != 48 {
		t.Fatalf("struct size = %d, array stride = %d, want 48 each", st.StorageSizeBytes(), st.StorageStride())
	}

	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	if !strings.Contains(mslOut.Source, "struct alignas(16) S0 {\n\tpacked_float3 M0;\n\tfloat M1;\n\tfloat M2;\n\tuchar __pad0[12];\n\tpacked_float3 M3;\n\tuchar __pad1[4];\n};") {
		t.Errorf("unexpected MSL struct layout:\n%s", mslOut.Source)
	}
	if _, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430); err != nil {
		t.Errorf("glsl.CompilePipeline: %v", err)
	}
	if _, err := hlsl.CompilePipeline(prog.IR); err != nil {
		t.Errorf("hlsl.CompilePipeline: %v", err)
	}
	wgslSrc, err := irwgsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Errorf("irwgsl.CompilePipeline: %v", err)
	}
	if _, err := wgsl.CompilePipeline(wgslSrc); err != nil {
		t.Errorf("WGSL round-trip: %v", err)
	}
}

// TestCompilePipelineHelperPackedVec3 checks a helper that reads a buffer struct copied into its own local.
func TestCompilePipelineHelperPackedVec3(t *testing.T) {
	st := shaderir.Type{
		Main: shaderir.Struct,
		Sub:  []shaderir.Type{{Main: shaderir.Vec3}, {Main: shaderir.Float}},
	}
	p := &shaderir.Program{
		Bindings: []shaderir.Binding{
			{Group: 0, Binding: 0, Kind: shaderir.BindingUniformBuffer, Type: st},
		},
		Funcs: []shaderir.Func{
			{
				Index:  0,
				Return: shaderir.Type{Main: shaderir.Vec4},
				Block: &shaderir.Block{
					LocalVars:           []shaderir.Type{st},
					LocalVarIndexOffset: 0,
					Stmts: []shaderir.Stmt{
						{
							Type: shaderir.Assign,
							Exprs: []shaderir.Expr{
								{Type: shaderir.LocalVariable, Index: 0},
								{Type: shaderir.BindingVariable, Index: 0},
							},
						},
						{
							Type: shaderir.Return,
							Exprs: []shaderir.Expr{
								{
									Type: shaderir.Call,
									Exprs: []shaderir.Expr{
										{Type: shaderir.BuiltinFuncExpr, BuiltinFunc: shaderir.Vec4F},
										{
											Type: shaderir.FieldSelector,
											Exprs: []shaderir.Expr{
												{Type: shaderir.LocalVariable, Index: 0},
												{Type: shaderir.StructMember, Index: 0},
											},
										},
										{
											Type: shaderir.FieldSelector,
											Exprs: []shaderir.Expr{
												{Type: shaderir.LocalVariable, Index: 0},
												{Type: shaderir.StructMember, Index: 1},
											},
										},
									},
								},
							},
						},
					},
				},
			},
		},
		FragmentFunc: shaderir.FragmentFunc{
			Block: &shaderir.Block{
				Stmts: []shaderir.Stmt{
					{
						Type: shaderir.Return,
						Exprs: []shaderir.Expr{
							{Type: shaderir.Call, Exprs: []shaderir.Expr{{Type: shaderir.FunctionExpr, Index: 0}}},
						},
					},
				},
			},
		},
	}
	out, err := msl.CompilePipeline(p)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	if !strings.Contains(out.Source, "float4(float3((l0).M0), (l0).M1)") {
		t.Errorf("expected helper packed_float3 read to unwrap to float3:\n%s", out.Source)
	}
}

// TestCompilePipelineNestedBlockPackedVec3 checks that a buffer struct local declared in a function's outer block keeps its packed vec3 reads and writes inside if and for bodies, in a helper and in an entry point.
func TestCompilePipelineNestedBlockPackedVec3(t *testing.T) {
	const src = `
struct Packet {
	d: vec3<f32>,
	s: f32,
}

@group(0) @binding(0) var<uniform> u: Packet;

fn shade(k: f32) -> vec4<f32> {
	var p = u;
	if (k > 0.5) {
		p.d = p.d * k;
	}
	for (var i = 0; i < 2; i++) {
		p.s = p.s + p.d.x;
	}
	return vec4<f32>(p.d, p.s);
}

@fragment
fn fs_main(@builtin(position) pos: vec4<f32>) -> @location(0) vec4<f32> {
	var q = u;
	if (pos.x > 1.0) {
		q.d = vec3<f32>(pos.y);
	}
	for (var i = 0; i < 2; i++) {
		q.s = q.s + q.d.z;
	}
	return shade(q.s) + vec4<f32>(q.d, 0.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	out, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		" = packed_float3((float3((l1).M0) * ",
		"(float3((l1).M0)).x",
		" = packed_float3(float3(",
		"(float3((l1).M0)).z",
		"float4(float3((l1).M0), (l1).M1)",
	} {
		if !strings.Contains(out.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, out.Source)
		}
	}
}

func TestCompilePipelineSeparateModulesAndPrivates(t *testing.T) {
	const vsWGSL = `
struct Uniforms {
	offset: vec2<f32>,
}
@group(0) @binding(0) var<uniform> u: Uniforms;
var<private> p_vs: f32 = 0.25;

fn f_vs(p: vec2<f32>) -> vec2<f32> {
	p_vs = p_vs + 0.0;
	return p + u.offset;
}

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
	@location(1) scale: f32,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>, @location(1) uv: vec2<f32>) -> VSOut {
	var out: VSOut;
	out.pos = vec4<f32>(f_vs(pos), 0.0, 1.0);
	out.uv = uv;
	out.scale = p_vs;
	return out;
}
`
	const fsWGSL = `
@group(0) @binding(1) var tex: texture_2d<f32>;
@group(0) @binding(2) var samp: sampler;
var<private> p_fs: f32 = 0.5;

fn f_fs(uv: vec2<f32>) -> vec4<f32> {
	let c = textureSample(tex, samp, uv);
	return vec4<f32>(c.rgb * p_fs, c.a);
}

struct FSIn {
	@location(0) uv: vec2<f32>,
	@location(1) scale: f32,
}

@fragment
fn fs_main(in: FSIn) -> @location(0) vec4<f32> {
	let c = f_fs(in.uv);
	return vec4<f32>(c.rgb + vec3<f32>(in.scale), c.a);
}
`
	vsProg, err := wgsl.CompilePipeline(vsWGSL)
	if err != nil {
		t.Fatalf("compile vs: %v", err)
	}
	fsProg, err := wgsl.CompilePipeline(fsWGSL)
	if err != nil {
		t.Fatalf("compile fs: %v", err)
	}

	// Independent stage compilation across MSL, HLSL, GLSL, GLES, and WGSL.
	vsMSL, err := msl.CompilePipeline(vsProg.IR)
	if err != nil {
		t.Fatalf("msl vs: %v", err)
	}
	fsMSL, err := msl.CompilePipeline(fsProg.IR)
	if err != nil {
		t.Fatalf("msl fs: %v", err)
	}
	for _, want := range []string{
		"struct Privates {\n\tfloat P0;\n};",
		"thread Privates& privates",
		"Privates privates = {};",
		"privates.P0",
		"constant S0& B0 [[buffer(8)]]",
		"vertex StageOut vs_main(",
	} {
		if !strings.Contains(vsMSL.Source, want) {
			t.Errorf("VS MSL missing %q:\n%s", want, vsMSL.Source)
		}
	}
	for _, want := range []string{
		"struct Privates {\n\tfloat P0;\n};",
		"thread Privates& privates",
		"Privates privates = {};",
		"privates.P0",
		"texture2d<float> B0 [[texture(0)]]",
		"sampler B1 [[sampler(0)]]",
		"B0.sample(B1,",
		"fragment float4 fs_main(",
	} {
		if !strings.Contains(fsMSL.Source, want) {
			t.Errorf("FS MSL missing %q:\n%s", want, fsMSL.Source)
		}
	}
	if len(vsMSL.Slots) != 1 || vsMSL.Slots[0] != (msl.BindingSlot{Group: 0, Binding: 0, Kind: shaderir.BindingUniformBuffer, Slot: 8}) {
		t.Errorf("VS MSL slots = %+v", vsMSL.Slots)
	}
	if len(fsMSL.Slots) != 2 ||
		fsMSL.Slots[0] != (msl.BindingSlot{Group: 0, Binding: 1, Kind: shaderir.BindingTexture, Slot: 0}) ||
		fsMSL.Slots[1] != (msl.BindingSlot{Group: 0, Binding: 2, Kind: shaderir.BindingSampler, Slot: 0}) {
		t.Errorf("FS MSL slots = %+v", fsMSL.Slots)
	}

	// HLSL, GLSL, and WGSL emit var<private> cleanly per stage.
	fsHLSL, err := hlsl.CompilePipeline(fsProg.IR)
	if err != nil {
		t.Fatalf("hlsl fs: %v", err)
	}
	if !strings.Contains(fsHLSL.PixelSource, "static float P0;") {
		t.Errorf("FS HLSL missing static float P0:\n%s", fsHLSL.PixelSource)
	}
	fsGLSL, err := glsl.CompilePipeline(fsProg.IR, glsl.GLSLVersionDefault)
	if err != nil {
		t.Fatalf("glsl fs: %v", err)
	}
	if !strings.Contains(fsGLSL.FragmentSource, "float P0;") {
		t.Errorf("FS GLSL missing float P0:\n%s", fsGLSL.FragmentSource)
	}
	fsOutWGSL, err := irwgsl.CompilePipeline(fsProg.IR)
	if err != nil {
		t.Fatalf("wgsl fs: %v", err)
	}
	if !strings.Contains(fsOutWGSL, "var<private> P0: f32;") {
		t.Errorf("FS WGSL missing var<private> P0:\n%s", fsOutWGSL)
	}

	// Merged IR also compiles cleanly to MSL with all 3 bindings, both privates, and remapped helpers.
	merged := shaderir.MergeStages(vsProg.IR, fsProg.IR)
	mergedMSL, err := msl.CompilePipeline(merged)
	if err != nil {
		t.Fatalf("msl merged: %v", err)
	}
	for _, want := range []string{
		"struct Privates {\n\tfloat P0;\n\tfloat P1;\n};",
		"constant S0& B0 [[buffer(8)]]",
		"texture2d<float> B1 [[texture(0)]]",
		"sampler B2 [[sampler(0)]]",
		"B1.sample(B2,",
		"privates.P0",
		"privates.P1",
	} {
		if !strings.Contains(mergedMSL.Source, want) {
			t.Errorf("merged MSL missing %q:\n%s", want, mergedMSL.Source)
		}
	}
}

func TestCompilePipelineArrayLength(t *testing.T) {
	t.Run("compute_top_level_and_struct_embedded_and_helper", func(t *testing.T) {
		const src = `
struct OutBuf {
	count: u32,
	items: array<vec3<f32>>,
}

@group(0) @binding(0) var<storage, read> src: array<f32>;
@group(0) @binding(1) var<storage, read_write> dst: OutBuf;
@group(0) @binding(2) var<storage, read> unused_len: array<u32>;

fn helper_len() -> u32 {
	return arrayLength(&src) + arrayLength(&dst.items);
}

@compute @workgroup_size(8)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	let n_src = arrayLength(&src);
	let n_items = arrayLength(&dst.items);
	if (gid.x < n_items && gid.x < n_src) {
		dst.items[gid.x] = vec3<f32>(src[gid.x], f32(unused_len[0]), f32(helper_len()));
	}
	if (gid.x == 0u) {
		dst.count = n_items;
	}
}
`
		prog, err := wgsl.CompilePipeline(src)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		if out.BufferSizesSlot != 3 {
			t.Fatalf("BufferSizesSlot = %d, want 3", out.BufferSizesSlot)
		}
		if len(out.BufferSizeBindings) != 2 {
			t.Fatalf("BufferSizeBindings = %+v, want 2 entries", out.BufferSizeBindings)
		}
		if out.BufferSizeBindings[0] != (msl.BindingSlot{Group: 0, Binding: 0, Kind: shaderir.BindingStorageBufferRead, Slot: 0}) ||
			out.BufferSizeBindings[1] != (msl.BindingSlot{Group: 0, Binding: 1, Kind: shaderir.BindingStorageBufferReadWrite, Slot: 1}) {
			t.Fatalf("unexpected BufferSizeBindings: %+v", out.BufferSizeBindings)
		}
		for _, want := range []string{
			"constant uint* __nsgo_buffer_sizes [[buffer(3)]]",
			"constant uint* __nsgo_buffer_sizes)",
			"(__nsgo_buffer_sizes[0] / 4u)",
			"((max(__nsgo_buffer_sizes[1], 16u) - 16u) / 16u)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}
		if strings.Contains(out.Source, "sizeof(") {
			t.Errorf("MSL still contains sizeof() for arrayLength:\n%s", out.Source)
		}
	})

	t.Run("render_stages_reserve_slot_after_bindings_and_omit_when_unused", func(t *testing.T) {
		const withLen = `
struct Packet {
	tag: f32,
	vals: array<vec4<f32>>,
}

@group(0) @binding(0) var<storage, read> flat: array<u32>;
@group(0) @binding(1) var<storage, read> pkt: Packet;

@vertex
fn vs_main(@builtin(vertex_index) vid: u32) -> @builtin(position) vec4<f32> {
	let n = arrayLength(&flat);
	return vec4<f32>(f32(vid), f32(n), 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let m = arrayLength(&pkt.vals);
	return vec4<f32>(f32(m), pkt.tag, 0.0, 1.0);
}
`
		prog, err := wgsl.CompilePipeline(withLen)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline: %v", err)
		}
		out, err := msl.CompilePipeline(prog.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline: %v", err)
		}
		// Render pipelines reserve buffer slots 0..7 for vertex buffers, 8..9 for storage buffers -> 10 for sizes.
		if out.BufferSizesSlot != 10 {
			t.Fatalf("BufferSizesSlot = %d, want 10", out.BufferSizesSlot)
		}
		if len(out.BufferSizeBindings) != 2 {
			t.Fatalf("BufferSizeBindings = %+v, want 2 entries", out.BufferSizeBindings)
		}
		for _, want := range []string{
			"vertex StageOut vs_main(",
			"fragment float4 fs_main(",
			"constant uint* __nsgo_buffer_sizes [[buffer(10)]]",
			"(__nsgo_buffer_sizes[0] / 4u)",
			"((max(__nsgo_buffer_sizes[1], 16u) - 16u) / 16u)",
		} {
			if !strings.Contains(out.Source, want) {
				t.Errorf("MSL missing %q:\n%s", want, out.Source)
			}
		}

		const withoutLen = `
@group(0) @binding(0) var<storage, read> flat: array<u32>;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(f32(flat[0]), 0.0, 0.0, 1.0);
}
`
		noLenProg, err := wgsl.CompilePipeline(withoutLen)
		if err != nil {
			t.Fatalf("wgsl.CompilePipeline withoutLen: %v", err)
		}
		noLenOut, err := msl.CompilePipeline(noLenProg.IR)
		if err != nil {
			t.Fatalf("msl.CompilePipeline withoutLen: %v", err)
		}
		if noLenOut.BufferSizesSlot != 0 || len(noLenOut.BufferSizeBindings) != 0 {
			t.Fatalf("shader without arrayLength reserved buffer sizes: slot=%d bindings=%+v", noLenOut.BufferSizesSlot, noLenOut.BufferSizeBindings)
		}
		if strings.Contains(noLenOut.Source, "__nsgo_buffer_sizes") {
			t.Errorf("shader without arrayLength emitted __nsgo_buffer_sizes:\n%s", noLenOut.Source)
		}
	})
}
