package wgsl_test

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

const litCubeWGSL = `
struct Camera {
	mvp: mat4x4<f32>,
	tint: vec4<f32>,
}

@group(0) @binding(0) var<uniform> cam: Camera;
@group(0) @binding(1) var albedoTex: texture_2d<f32>;
@group(0) @binding(2) var albedoSamp: sampler;

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) color: vec4<f32>,
	@location(2) uv: vec2<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
	@location(1) uv: vec2<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = cam.mvp * vec4<f32>(in.pos, 1.0);
	out.color = in.color * cam.tint;
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let texel = textureSample(albedoTex, albedoSamp, in.uv);
	return in.color * texel;
}
`

func TestCompilePipelineAndEmitters(t *testing.T) {
	prog, err := wgsl.CompilePipeline(litCubeWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	ir := prog.IR
	if len(ir.Attributes) != 3 {
		t.Fatalf("attributes = %d, want 3", len(ir.Attributes))
	}
	if len(ir.Varyings) != 2 {
		t.Fatalf("varyings = %d, want 2", len(ir.Varyings))
	}
	if len(ir.Bindings) != 3 {
		t.Fatalf("bindings = %d, want 3", len(ir.Bindings))
	}
	if ir.Bindings[0].Kind != shaderir.BindingUniformBuffer || ir.Bindings[0].Group != 0 || ir.Bindings[0].Binding != 0 {
		t.Errorf("unexpected binding 0: %+v", ir.Bindings[0])
	}
	if got := ir.Bindings[0].Type.StorageSizeBytes(); got != 80 {
		t.Errorf("Camera struct size = %d, want 80", got)
	}

	// MSL emitter
	mslOut, err := msl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"vertex StageOut vs_main", "fragment float4 fs_main", "[[attribute(0)]]", "[[position]]", "[[buffer(8)]]", "[[texture(0)]]", "[[sampler(0)]]", ".sample("} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, mslOut.Source)
		}
	}

	// HLSL emitter
	hlslOut, err := hlsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"SV_POSITION", "TEXCOORD0", "register(b0)", "register(t0)", "register(s0)", "mul("} {
		if !strings.Contains(hlslOut.VertexSource, want) {
			t.Errorf("HLSL VS missing %q:\n%s", want, hlslOut.VertexSource)
		}
	}
	if !strings.Contains(hlslOut.PixelSource, ".Sample(") {
		t.Errorf("HLSL PS missing .Sample(:\n%s", hlslOut.PixelSource)
	}

	// GLSL ES 3.00 emitter (including WebGPU [0,1] -> OpenGL [-1,1] clip-space Z remap and combined sampler pair table)
	glslOut, err := glsl.CompilePipeline(ir, glsl.GLSLVersionES300)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline: %v", err)
	}
	if !strings.Contains(glslOut.VertexSource, "gl_Position.z = gl_Position.z * 2.0 - gl_Position.w;") {
		t.Errorf("GLSL VS missing depth remap:\n%s", glslOut.VertexSource)
	}
	if !strings.Contains(glslOut.VertexSource, "layout(location = 0) in vec3 a0;") {
		t.Errorf("GLSL VS missing attribute layout:\n%s", glslOut.VertexSource)
	}
	if len(glslOut.SamplerPairs) != 1 || glslOut.SamplerPairs[0].TextureBinding != 1 || glslOut.SamplerPairs[0].SamplerBinding != 2 {
		t.Errorf("GLSL sampler pairs = %+v", glslOut.SamplerPairs)
	}

	// WGSL emitter
	wgslOut, err := irwgsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"@group(0) @binding(0) var<uniform>", "@vertex fn vs_main", "@fragment fn fs_main", "textureSample("} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL missing %q:\n%s", want, wgslOut)
		}
	}
}

func TestUniformLayoutRejectsWGSLInvalidStructAndArrayMembers(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "struct member",
			src: `
struct Inner { x: f32 }
struct U { a: f32, s: Inner }
@group(0) @binding(0) var<uniform> u: U;
@fragment fn fs() -> @location(0) vec4<f32> { return vec4<f32>(u.s.x); }
`,
			want: "member U.s starts at offset 4",
		},
		{
			name: "array member",
			src: `
struct Q { x: f32, y: f32, z: f32, w: f32 }
struct V { a: f32, q: array<Q, 2> }
@group(0) @binding(0) var<uniform> u: V;
@fragment fn fs() -> @location(0) vec4<f32> { return vec4<f32>(u.q[1].x); }
`,
			want: "member V.q starts at offset 4",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(tt.src)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("CompilePipeline error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestUniformLayoutAcceptsExplicitPadding(t *testing.T) {
	const src = `
struct Inner { x: f32 }
struct U { a: vec4<f32>, s: Inner, pad: vec3<f32> }
@group(0) @binding(0) var<uniform> u: U;
@fragment fn fs() -> @location(0) vec4<f32> { return vec4<f32>(u.s.x); }
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	typ := prog.IR.Bindings[0].Type
	for i, want := range []int{0, 16, 32} {
		if got := typ.StorageStructFieldOffset(i); got != want {
			t.Errorf("member %d offset = %d, want %d", i, got, want)
		}
	}
	if got := typ.StorageSizeBytes(); got != 48 {
		t.Errorf("struct size = %d, want 48", got)
	}
}

const shadowReceiverWGSL = `
struct ShadowUniforms {
	mvp: mat4x4<f32>,
	lightVP: mat4x4<f32>,
}

@group(0) @binding(0) var<uniform> u: ShadowUniforms;
@group(0) @binding(1) var shadowMap: texture_depth_2d;
@group(0) @binding(2) var shadowSamp: sampler_comparison;

struct VertexIn {
	@location(0) pos: vec3<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) lightClip: vec4<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = u.mvp * vec4<f32>(in.pos, 1.0);
	out.lightClip = u.lightVP * vec4<f32>(in.pos, 1.0);
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let ndc = in.lightClip.xyz / in.lightClip.w;
	let uv = vec2<f32>(ndc.x * 0.5 + 0.5, 0.5 - ndc.y * 0.5);
	let s0 = textureSampleCompare(shadowMap, shadowSamp, uv, ndc.z);
	let s1 = textureSampleCompareLevel(shadowMap, shadowSamp, uv, ndc.z);
	let vis = (s0 + s1) * 0.5;
	return vec4<f32>(vis, vis, vis, 1.0);
}
`

const depthOnlyShadowWGSL = `
struct LightUniforms {
	lightVP: mat4x4<f32>,
}

@group(0) @binding(0) var<uniform> u: LightUniforms;

struct VertexIn {
	@location(0) pos: vec3<f32>,
}

@vertex
fn vs_shadow(in: VertexIn) -> @builtin(position) vec4<f32> {
	return u.lightVP * vec4<f32>(in.pos, 1.0);
}
`

func TestDepthTextureComparisonSamplersAndEmitters(t *testing.T) {
	prog, err := wgsl.CompilePipeline(shadowReceiverWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline shadowReceiverWGSL: %v", err)
	}
	ir := prog.IR
	if len(ir.Bindings) != 3 {
		t.Fatalf("bindings = %d, want 3", len(ir.Bindings))
	}
	if ir.Bindings[1].Kind != shaderir.BindingTexture || ir.Bindings[1].Type.Main != shaderir.TextureDepth2D {
		t.Fatalf("binding 1 = %+v, want TextureDepth2D", ir.Bindings[1])
	}
	if ir.Bindings[2].Kind != shaderir.BindingSampler || ir.Bindings[2].Type.Main != shaderir.SamplerComparison {
		t.Fatalf("binding 2 = %+v, want SamplerComparison", ir.Bindings[2])
	}

	// MSL emitter: depth2d<float>, sampler, .sample_compare(..., level(0))
	mslOut, err := msl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"depth2d<float>", "sampler B2 [[sampler(0)]]", ".sample_compare(B2,", "level(0)"} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, mslOut.Source)
		}
	}

	// HLSL emitter: Texture2D, SamplerComparisonState, SampleCmp + SampleCmpLevelZero
	hlslOut, err := hlsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"Texture2D B1 : register(t0);", "SamplerComparisonState B2 : register(s0);", ".SampleCmp(B2,", ".SampleCmpLevelZero(B2,"} {
		if !strings.Contains(hlslOut.PixelSource, want) {
			t.Errorf("HLSL PS missing %q:\n%s", want, hlslOut.PixelSource)
		}
	}

	// GLSL ES 3.00 emitter: precision highp sampler2DShadow, uniform sampler2DShadow, texture(s, vec3(uv, ref)), textureGrad(s, vec3(uv, ref), ...)
	glslES, err := glsl.CompilePipeline(ir, glsl.GLSLVersionES300)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline ES300: %v", err)
	}
	for _, want := range []string{
		"precision highp sampler2DShadow;",
		"uniform sampler2DShadow S_t1_s2;",
		"texture(S_t1_s2, vec3(",
		"textureGrad(S_t1_s2, vec3(",
	} {
		if !strings.Contains(glslES.FragmentSource, want) {
			t.Errorf("GLSL ES 3.00 FS missing %q:\n%s", want, glslES.FragmentSource)
		}
	}
	if len(glslES.SamplerPairs) != 1 || !glslES.SamplerPairs[0].Comparison || !glslES.SamplerPairs[0].HasSampler || glslES.SamplerPairs[0].TextureType != shaderir.TextureDepth2D {
		t.Errorf("GLSL ES 3.00 SamplerPairs = %+v, want 1 comparison TextureDepth2D pair", glslES.SamplerPairs)
	}

	// GLSL 3.30 Core emitter
	glsl330, err := glsl.CompilePipeline(ir, glsl.GLSLVersionDefault)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline 330: %v", err)
	}
	for _, want := range []string{
		"#version 330 core",
		"uniform sampler2DShadow S_t1_s2;",
		"texture(S_t1_s2, vec3(",
		"textureGrad(S_t1_s2, vec3(",
	} {
		if !strings.Contains(glsl330.FragmentSource, want) {
			t.Errorf("GLSL 3.30 FS missing %q:\n%s", want, glsl330.FragmentSource)
		}
	}

	// WGSL emitter + round-trip re-compilation
	wgslOut, err := irwgsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"var B1: texture_depth_2d;",
		"var B2: sampler_comparison;",
		"textureSampleCompare(B1, B2,",
		"textureSampleCompareLevel(B1, B2,",
	} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL missing %q:\n%s", want, wgslOut)
		}
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("WGSL round-trip CompilePipeline failed: %v\n%s", err, wgslOut)
	}
}

func TestDepthTextureRawSampleLoadAndOffsets(t *testing.T) {
	const src = `
@group(0) @binding(0) var depthTex: texture_depth_2d;
@group(0) @binding(1) var rawSamp: sampler;
@group(0) @binding(2) var cmpSamp: sampler_comparison;

@fragment
fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	let d0 = textureSample(depthTex, rawSamp, uv);
	let d1 = textureSampleLevel(depthTex, rawSamp, uv, 0);
	let d2 = textureLoad(depthTex, vec2<i32>(1, 2), 0);
	let c0 = textureSampleCompare(depthTex, cmpSamp, uv, d0, vec2<i32>(1, -1));
	let c1 = textureSampleCompareLevel(depthTex, cmpSamp, uv, d1, vec2<i32>(-1, 1));
	return vec4<f32>(d0 + d1 + d2, c0, c1, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("CompilePipeline depth raw/offset: %v", err)
	}

	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"depth2d<float>", ".sample(B1,", ".read(uint2(", ".sample_compare(B2,", "level(0),"} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, mslOut.Source)
		}
	}

	hlslOut, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{".Sample(B1,", ").x", ".SampleLevel(B1,", ".Load(int3(", ".SampleCmp(B2,", ".SampleCmpLevelZero(B2,"} {
		if !strings.Contains(hlslOut.PixelSource, want) {
			t.Errorf("HLSL PS missing %q:\n%s", want, hlslOut.PixelSource)
		}
	}

	glslES, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersionES300)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline ES300: %v", err)
	}
	for _, want := range []string{
		"precision highp sampler2DShadow;",
		"uniform sampler2D S_t0_s1;",
		"uniform sampler2D S_t0_raw;",
		"uniform sampler2DShadow S_t0_s2;",
		"texture(S_t0_s1,",
		").r",
		"textureLod(S_t0_s1,",
		"texelFetch(S_t0_raw,",
		"textureOffset(S_t0_s2, vec3(",
		"textureGradOffset(S_t0_s2, vec3(",
	} {
		if !strings.Contains(glslES.FragmentSource, want) {
			t.Errorf("GLSL ES 3.00 FS missing %q:\n%s", want, glslES.FragmentSource)
		}
	}
	if len(glslES.SamplerPairs) != 3 {
		t.Fatalf("SamplerPairs = %d, want 3: %+v", len(glslES.SamplerPairs), glslES.SamplerPairs)
	}
	if glslES.SamplerPairs[1].HasSampler {
		t.Errorf("expected raw texelFetch pair HasSampler=false, got %+v", glslES.SamplerPairs[1])
	}
	if !glslES.SamplerPairs[2].Comparison || !glslES.SamplerPairs[2].HasSampler {
		t.Errorf("expected comparison pair Comparison=true HasSampler=true, got %+v", glslES.SamplerPairs[2])
	}

	wgslOut, err := irwgsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("WGSL round-trip failed: %v\n%s", err, wgslOut)
	}
}

func TestDepthOnlyVertexPipelineAndComparisonTypeErrors(t *testing.T) {
	prog, err := wgsl.CompilePipeline(depthOnlyShadowWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline depthOnlyShadowWGSL: %v", err)
	}
	if prog.IR.VertexFunc.Block == nil || prog.IR.FragmentFunc.Block != nil {
		t.Fatalf("expected vertex-only IR, got vertex=%v fragment=%v", prog.IR.VertexFunc.Block != nil, prog.IR.FragmentFunc.Block != nil)
	}
	if len(prog.VertexEntries) != 1 || prog.VertexEntries[0] != "vs_shadow" || len(prog.FragmentEntries) != 0 {
		t.Fatalf("entries = vs:%v fs:%v, want [vs_shadow] / []", prog.VertexEntries, prog.FragmentEntries)
	}

	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil || !strings.Contains(mslOut.Source, "vertex StageOut vs_shadow") || strings.Contains(mslOut.Source, "fragment ") {
		t.Errorf("unexpected depth-only MSL (err=%v):\n%s", err, mslOut.Source)
	}
	hlslOut, err := hlsl.CompilePipeline(prog.IR)
	if err != nil || hlslOut.VertexSource == "" || hlslOut.PixelSource != "" {
		t.Errorf("unexpected depth-only HLSL (err=%v): vs=%d ps=%d", err, len(hlslOut.VertexSource), len(hlslOut.PixelSource))
	}
	glslOut, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersionES300)
	if err != nil || glslOut.VertexSource == "" || glslOut.FragmentSource != "" {
		t.Errorf("unexpected depth-only GLSL (err=%v): vs=%d fs=%d", err, len(glslOut.VertexSource), len(glslOut.FragmentSource))
	}
	wgslOut, err := irwgsl.CompilePipeline(prog.IR)
	if err != nil || !strings.Contains(wgslOut, "@vertex fn vs_shadow") || strings.Contains(wgslOut, "@fragment") {
		t.Errorf("unexpected depth-only WGSL (err=%v):\n%s", err, wgslOut)
	}

	// Reject textureSampleCompare when given a non-depth texture or non-comparison sampler.
	badTex := `
@group(0) @binding(0) var tex: texture_2d<f32>;
@group(0) @binding(1) var samp: sampler_comparison;
@fragment fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	let s = textureSampleCompare(tex, samp, uv, 0.5);
	return vec4<f32>(s, s, s, 1.0);
}
`
	if _, err := wgsl.CompilePipeline(badTex); err == nil {
		t.Errorf("expected error for textureSampleCompare with texture_2d<f32>")
	}

	badSamp := `
@group(0) @binding(0) var tex: texture_depth_2d;
@group(0) @binding(1) var samp: sampler;
@fragment fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	let s = textureSampleCompare(tex, samp, uv, 0.5);
	return vec4<f32>(s, s, s, 1.0);
}
`
	if _, err := wgsl.CompilePipeline(badSamp); err == nil {
		t.Errorf("expected error for textureSampleCompare with non-comparison sampler")
	}
}

const instancedWGSL = `
struct VertexIn {
	@location(0) pos: vec2<f32>,
	@location(1) instOffset: vec2<f32>,
	@location(2) instColor: vec4<f32>,
	@builtin(instance_index) instIdx: u32,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
	@location(1) @interpolate(flat) id: u32,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	let boost = f32(in.instIdx % 4u) * 0.01;
	out.pos = vec4<f32>(in.pos + in.instOffset, 0.5, 1.0);
	out.color = in.instColor + vec4<f32>(boost, 0.0, 0.0, 0.0);
	out.id = in.instIdx;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	return in.color;
}
`

const instancedParamWGSL = `
struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

@vertex
fn vs_main(
	@location(0) pos: vec2<f32>,
	@builtin(instance_index) idx: u32,
) -> VertexOut {
	var out: VertexOut;
	out.pos = vec4<f32>(pos, 0.5, 1.0);
	out.color = vec4<f32>(f32(idx) / 100.0, 0.0, 1.0, 1.0);
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	return in.color;
}
`

func TestCompileInstancedPipelineEmitters(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want int
	}{
		{"struct_builtin_instance_index", instancedWGSL, 3},
		{"param_builtin_instance_index", instancedParamWGSL, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prog, err := wgsl.CompilePipeline(tc.src)
			if err != nil {
				t.Fatalf("CompilePipeline: %v", err)
			}
			ir := prog.IR
			if len(ir.Attributes) != tc.want {
				t.Fatalf("attributes = %d, want %d (@builtin(instance_index) must not occupy an attribute slot)", len(ir.Attributes), tc.want)
			}

			mslOut, err := msl.CompilePipeline(ir)
			if err != nil {
				t.Fatalf("msl.CompilePipeline: %v", err)
			}
			for _, want := range []string{"[[instance_id]]", "__instance_id"} {
				if !strings.Contains(mslOut.Source, want) {
					t.Errorf("MSL missing %q:\n%s", want, mslOut.Source)
				}
			}

			hlslOut, err := hlsl.CompilePipeline(ir)
			if err != nil {
				t.Fatalf("hlsl.CompilePipeline: %v", err)
			}
			for _, want := range []string{"SV_InstanceID", "__in.__instance_id"} {
				if !strings.Contains(hlslOut.VertexSource, want) {
					t.Errorf("HLSL VS missing %q:\n%s", want, hlslOut.VertexSource)
				}
			}

			for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300} {
				glslOut, err := glsl.CompilePipeline(ir, ver)
				if err != nil {
					t.Fatalf("glsl.CompilePipeline(%v): %v", ver, err)
				}
				if !strings.Contains(glslOut.VertexSource, "uint(gl_InstanceID)") {
					t.Errorf("GLSL(%v) VS missing uint(gl_InstanceID):\n%s", ver, glslOut.VertexSource)
				}
			}

			wgslOut, err := irwgsl.CompilePipeline(ir)
			if err != nil {
				t.Fatalf("irwgsl.CompilePipeline: %v", err)
			}
			for _, want := range []string{"@builtin(instance_index) nsgo_instance_id: u32", "nsgo_instance_id"} {
				if !strings.Contains(wgslOut, want) {
					t.Errorf("WGSL missing %q:\n%s", want, wgslOut)
				}
			}
		})
	}

	// Reject non-u32 @builtin(instance_index).
	badSrc := `
@vertex
fn vs_main(@builtin(instance_index) idx: f32) -> @builtin(position) vec4<f32> {
	return vec4<f32>(idx, 0.0, 0.0, 1.0);
}
`
	if _, err := wgsl.CompilePipeline(badSrc); err == nil {
		t.Fatalf("expected error for f32 @builtin(instance_index), got nil")
	}
}

const particleComputeWGSL = `
struct SimParams {
	dt: f32,
	scale: f32,
}

struct Particle {
	pos: vec4<f32>,
	vel: vec4<f32>,
}

@group(0) @binding(0) var<uniform> params: SimParams;
@group(0) @binding(1) var<storage, read> src: array<Particle>;
@group(0) @binding(2) var<storage, read_write> dst: array<Particle>;
@group(0) @binding(3) var outImg: texture_storage_2d<rgba8unorm, write>;

@compute @workgroup_size(4, 2, 1)
fn step_particles(
	@builtin(global_invocation_id) gid: vec3<u32>,
	@builtin(local_invocation_id) lid: vec3<u32>,
	@builtin(workgroup_id) wid: vec3<u32>,
	@builtin(num_workgroups) nwg: vec3<u32>,
	@builtin(local_invocation_index) lidx: u32,
) {
	let idx = gid.x + gid.y * (nwg.x * 4u);
	let total = arrayLength(&dst);
	if (idx < total) {
		let p = src[idx];
		var next: Particle;
		next.pos = p.pos + p.vel * params.dt;
		next.vel = p.vel * params.scale;
		dst[idx] = next;
		textureStore(outImg, vec2<i32>(i32(gid.x), i32(gid.y)), vec4<f32>(f32(lid.x), f32(wid.x), f32(lidx), 1.0));
	}
	workgroupBarrier();
	storageBarrier();
}
`

func TestCompileComputeShaderAndEmitters(t *testing.T) {
	prog, err := wgsl.CompilePipeline(particleComputeWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline compute: %v", err)
	}
	ir := prog.IR
	if !ir.IsPipeline() {
		t.Fatalf("expected IsPipeline() == true for compute module")
	}
	if ir.ComputeEntry != "step_particles" {
		t.Errorf("ComputeEntry = %q, want step_particles", ir.ComputeEntry)
	}
	if ir.ComputeFunc.WorkgroupSize != [3]uint32{4, 2, 1} {
		t.Errorf("WorkgroupSize = %v, want [4 2 1]", ir.ComputeFunc.WorkgroupSize)
	}
	if len(ir.Bindings) != 4 {
		t.Fatalf("bindings = %d, want 4", len(ir.Bindings))
	}
	if ir.Bindings[1].Kind != shaderir.BindingStorageBufferRead {
		t.Errorf("binding 1 kind = %v, want BindingStorageBufferRead", ir.Bindings[1].Kind)
	}
	if ir.Bindings[2].Kind != shaderir.BindingStorageBufferReadWrite {
		t.Errorf("binding 2 kind = %v, want BindingStorageBufferReadWrite", ir.Bindings[2].Kind)
	}
	if ir.Bindings[3].Kind != shaderir.BindingStorageTexture {
		t.Errorf("binding 3 kind = %v, want BindingStorageTexture", ir.Bindings[3].Kind)
	}

	// MSL emitter
	mslOut, err := msl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("msl.CompilePipeline compute: %v", err)
	}
	if mslOut.ComputeEntry != "step_particles" || mslOut.WorkgroupSize != [3]uint32{4, 2, 1} {
		t.Errorf("MSL compute meta = (%q, %v)", mslOut.ComputeEntry, mslOut.WorkgroupSize)
	}
	for _, want := range []string{
		"kernel void step_particles",
		"[[thread_position_in_grid]]",
		"[[thread_position_in_threadgroup]]",
		"[[threadgroup_position_in_grid]]",
		"[[threadgroups_per_grid]]",
		"[[thread_index_in_threadgroup]]",
		"device const S1* B1",
		"device S1* B2",
		"texture2d<float, access::write> B3",
		".write(",
		"threadgroup_barrier(mem_flags::mem_threadgroup)",
		"threadgroup_barrier(mem_flags::mem_device)",
	} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL compute missing %q:\n%s", want, mslOut.Source)
		}
	}

	// HLSL emitter
	hlslOut, err := hlsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline compute: %v", err)
	}
	if hlslOut.ComputeEntry != "step_particles" || hlslOut.WorkgroupSize != [3]uint32{4, 2, 1} {
		t.Errorf("HLSL compute meta = (%q, %v)", hlslOut.ComputeEntry, hlslOut.WorkgroupSize)
	}
	for _, want := range []string{
		"[numthreads(4, 2, 1)]",
		"void step_particles(",
		"SV_DispatchThreadID",
		"SV_GroupThreadID",
		"SV_GroupID",
		"SV_GroupIndex",
		"StructuredBuffer<S1> B1 : register(t0);",
		"RWStructuredBuffer<S1> B2 : register(u0);",
		"RWTexture2D<float4> B3 : register(u1);",
		"uint3 __num_workgroups;",
		"B2.GetDimensions(",
		"GroupMemoryBarrierWithGroupSync()",
		"DeviceMemoryBarrierWithGroupSync()",
	} {
		if !strings.Contains(hlslOut.ComputeSource, want) {
			t.Errorf("HLSL compute missing %q:\n%s", want, hlslOut.ComputeSource)
		}
	}

	// GLSL 4.30 Core emitter
	glsl430, err := glsl.CompilePipeline(ir, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline 430: %v", err)
	}
	for _, want := range []string{
		"#version 430 core",
		"layout(local_size_x = 4, local_size_y = 2, local_size_z = 1) in;",
		"layout(std430, binding = 0) readonly buffer SB1",
		"layout(std430, binding = 1) buffer SB2",
		"layout(rgba8, binding = 0) writeonly uniform image2D B3;",
		"gl_GlobalInvocationID",
		"gl_LocalInvocationID",
		"gl_WorkGroupID",
		"gl_NumWorkGroups",
		"gl_LocalInvocationIndex",
		"imageStore(",
		".length()",
		"barrier()",
		"memoryBarrierBuffer()",
	} {
		if !strings.Contains(glsl430.ComputeSource, want) {
			t.Errorf("GLSL 4.30 compute missing %q:\n%s", want, glsl430.ComputeSource)
		}
	}
	if len(glsl430.StorageBuffers) != 2 || !glsl430.StorageBuffers[0].ReadOnly || glsl430.StorageBuffers[1].ReadOnly {
		t.Errorf("GLSL 4.30 StorageBuffers = %+v", glsl430.StorageBuffers)
	}
	if len(glsl430.StorageImages) != 1 {
		t.Errorf("GLSL 4.30 StorageImages = %+v", glsl430.StorageImages)
	}

	// GLSL ES 3.10 emitter
	glslES310, err := glsl.CompilePipeline(ir, glsl.GLSLVersionES310)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline ES 3.10: %v", err)
	}
	for _, want := range []string{
		"#version 310 es",
		"layout(local_size_x = 4, local_size_y = 2, local_size_z = 1) in;",
		"layout(std430, binding = 1) buffer SB2",
	} {
		if !strings.Contains(glslES310.ComputeSource, want) {
			t.Errorf("GLSL ES 3.10 compute missing %q:\n%s", want, glslES310.ComputeSource)
		}
	}

	// GLSL ES 3.00 (WebGL 2 / GLES 3.0) and GLSL 3.30 must reject compute shaders.
	if _, err := glsl.CompilePipeline(ir, glsl.GLSLVersionES300); err == nil {
		t.Errorf("expected glsl.CompilePipeline(ES300) to reject compute shader")
	}
	if _, err := glsl.CompilePipeline(ir, glsl.GLSLVersionDefault); err == nil {
		t.Errorf("expected glsl.CompilePipeline(330) to reject compute shader")
	}

	// WGSL emitter
	wgslOut, err := irwgsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline compute: %v", err)
	}
	for _, want := range []string{
		"@group(0) @binding(1) var<storage, read> B1: array<S1>;",
		"@group(0) @binding(2) var<storage, read_write> B2: array<S1>;",
		"@group(0) @binding(3) var B3: texture_storage_2d<rgba8unorm, write>;",
		"@compute @workgroup_size(4, 2, 1)",
		"fn step_particles(",
		"@builtin(global_invocation_id)",
		"@builtin(local_invocation_id)",
		"@builtin(workgroup_id)",
		"@builtin(num_workgroups)",
		"arrayLength(&B2)",
		"textureStore(",
		"workgroupBarrier()",
		"storageBarrier()",
	} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL compute missing %q:\n%s", want, wgslOut)
		}
	}
}

func TestComputeShaderValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "missing workgroup_size",
			src: `
@group(0) @binding(0) var<storage, read_write> buf: array<f32>;
@compute fn main(@builtin(global_invocation_id) id: vec3<u32>) {
	buf[id.x] = 1.0;
}`,
			want: "@workgroup_size",
		},
		{
			name: "write to read-only storage",
			src: `
@group(0) @binding(0) var<storage, read> buf: array<f32>;
@compute @workgroup_size(1) fn main(@builtin(global_invocation_id) id: vec3<u32>) {
	buf[id.x] = 1.0;
}`,
			want: "cannot be assigned",
		},
		{
			name: "wrong builtin type",
			src: `
@compute @workgroup_size(1) fn main(@builtin(global_invocation_id) id: u32) {}`,
			want: "vec3<u32>",
		},
		{
			name: "compute return value",
			src: `
@compute @workgroup_size(1) fn main() -> f32 { return 1.0; }`,
			want: "must not return",
		},
		{
			name: "discard in compute",
			src: `
@compute @workgroup_size(1) fn main() { discard; }`,
			want: "discard is not allowed",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(tc.src)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %q, want substring %q", err.Error(), tc.want)
			}
		})
	}
}

const mrtWGSL = `
struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) normal: vec3<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) normal: vec3<f32>,
}

struct GBufferOut {
	@location(0) albedo: vec4<f32>,
	@location(1) normal: vec4<f32>,
	@location(2) material: vec4<f32>,
	@location(3) scalar: f32,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = vec4<f32>(in.pos, 1.0);
	out.normal = in.normal;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> GBufferOut {
	var out: GBufferOut;
	out.albedo = vec4<f32>(1.0, 0.25, 0.5, 1.0);
	out.normal = vec4<f32>(in.normal, 1.0);
	out.material = vec4<f32>(0.2, 0.8, 0.0, 1.0);
	out.scalar = 3.5;
	return out;
}
`

func TestCompilePipelineMRTAndEmitters(t *testing.T) {
	prog, err := wgsl.CompilePipeline(mrtWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline MRT: %v", err)
	}
	ir := prog.IR
	if len(ir.FragmentOutputs) != 4 || len(ir.FragmentOutputMeta) != 4 {
		t.Fatalf("FragmentOutputs = %d, meta = %d, want 4", len(ir.FragmentOutputs), len(ir.FragmentOutputMeta))
	}
	for i := range 4 {
		if ir.FragmentOutputMeta[i].Location != uint32(i) {
			t.Errorf("FragmentOutputMeta[%d].Location = %d, want %d", i, ir.FragmentOutputMeta[i].Location, i)
		}
	}
	if ir.FragmentOutputs[3].Main != shaderir.Float {
		t.Errorf("FragmentOutputs[3] = %v, want Float", ir.FragmentOutputs[3])
	}

	mslOut, err := msl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("msl.CompilePipeline MRT: %v", err)
	}
	for _, want := range []string{"struct FragOut", "[[color(0)]]", "[[color(1)]]", "[[color(2)]]", "[[color(3)]]", "fragment FragOut fs_main", "return __fout;"} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL MRT missing %q:\n%s", want, mslOut.Source)
		}
	}

	hlslOut, err := hlsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline MRT: %v", err)
	}
	for _, want := range []string{"struct FragOut", "SV_TARGET0", "SV_TARGET1", "SV_TARGET2", "SV_TARGET3", "FragOut fs_main", "return __fout;"} {
		if !strings.Contains(hlslOut.PixelSource, want) {
			t.Errorf("HLSL MRT missing %q:\n%s", want, hlslOut.PixelSource)
		}
	}

	glslOut, err := glsl.CompilePipeline(ir, glsl.GLSLVersionES300)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline MRT: %v", err)
	}
	for _, want := range []string{
		"layout(location = 0) out vec4 fragColor0;",
		"layout(location = 1) out vec4 fragColor1;",
		"layout(location = 2) out vec4 fragColor2;",
		"layout(location = 3) out float fragColor3;",
	} {
		if !strings.Contains(glslOut.FragmentSource, want) {
			t.Errorf("GLSL MRT missing %q:\n%s", want, glslOut.FragmentSource)
		}
	}

	wgslOut, err := irwgsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline MRT: %v", err)
	}
	for _, want := range []string{"struct FragOut", "@location(0) c0: vec4<f32>", "@location(1) c1: vec4<f32>", "@location(2) c2: vec4<f32>", "@location(3) c3: f32", "-> FragOut", "return nsgo_fout;"} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL MRT missing %q:\n%s", want, wgslOut)
		}
	}

	// Duplicate @location in fragment output struct must fail cleanly.
	dupSrc := strings.Replace(mrtWGSL, "@location(2) material", "@location(1) material", 1)
	if _, err := wgsl.CompilePipeline(dupSrc); err == nil {
		t.Errorf("expected error for duplicate @location(1) in fragment output struct")
	}
}

func TestCompilePipelineScalarFragmentOutput(t *testing.T) {
	const src = `
@vertex
fn vs_main(@location(0) pos: vec3<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 1.0);
}

@fragment
fn fs_main() -> @location(0) f32 {
	return 2.25;
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("CompilePipeline scalar f32: %v", err)
	}
	if len(prog.IR.FragmentOutputs) != 1 || prog.IR.FragmentOutputs[0].Main != shaderir.Float {
		t.Fatalf("FragmentOutputs = %+v, want [Float]", prog.IR.FragmentOutputs)
	}
	if _, err := msl.CompilePipeline(prog.IR); err != nil {
		t.Errorf("msl scalar: %v", err)
	}
	if _, err := hlsl.CompilePipeline(prog.IR); err != nil {
		t.Errorf("hlsl scalar: %v", err)
	}
	if _, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersionDefault); err != nil {
		t.Errorf("glsl scalar: %v", err)
	}
	if _, err := irwgsl.CompilePipeline(prog.IR); err != nil {
		t.Errorf("wgsl scalar: %v", err)
	}
}

const cubemapWGSL = `
struct Params {
	lod: f32,
	mixAmt: f32,
	pad0: f32,
	pad1: f32,
}

@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var envCube: texture_cube<f32>;
@group(0) @binding(2) var envSamp: sampler;

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) dir: vec3<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) dir: vec3<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = vec4<f32>(in.pos, 1.0);
	out.dir = in.dir;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let base = textureSample(envCube, envSamp, in.dir);
	let mip = textureSampleLevel(envCube, envSamp, in.dir, params.lod);
	return mix(base, mip, params.mixAmt);
}
`

func TestCompileCubemapAndEmitters(t *testing.T) {
	prog, err := wgsl.CompilePipeline(cubemapWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline cubemap: %v", err)
	}
	ir := prog.IR
	if len(ir.Bindings) != 3 || ir.Bindings[1].Type.Main != shaderir.TextureCube {
		t.Fatalf("unexpected bindings: %+v", ir.Bindings)
	}

	mslOut, err := msl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"texturecube<float> B1 [[texture(0)]]", "B1.sample(B2,", "level("} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, mslOut.Source)
		}
	}

	hlslOut, err := hlsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"TextureCube B1 : register(t0);", "B1.Sample(B2,", "B1.SampleLevel(B2,"} {
		if !strings.Contains(hlslOut.PixelSource, want) {
			t.Errorf("HLSL PS missing %q:\n%s", want, hlslOut.PixelSource)
		}
	}

	for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300} {
		glslOut, err := glsl.CompilePipeline(ir, ver)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline(%v): %v", ver, err)
		}
		for _, want := range []string{"uniform samplerCube S_t1_s2;", "texture(S_t1_s2,", "textureLod(S_t1_s2,"} {
			if !strings.Contains(glslOut.FragmentSource, want) {
				t.Errorf("GLSL(%v) FS missing %q:\n%s", ver, want, glslOut.FragmentSource)
			}
		}
		if len(glslOut.SamplerPairs) != 1 || glslOut.SamplerPairs[0].TextureType != shaderir.TextureCube {
			t.Errorf("GLSL(%v) SamplerPairs = %+v, want TextureCube", ver, glslOut.SamplerPairs)
		}
	}

	wgslOut, err := irwgsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"texture_cube<f32>", "textureSample(B1, B2,", "textureSampleLevel(B1, B2,"} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL missing %q:\n%s", want, wgslOut)
		}
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("emitted cubemap WGSL did not round-trip: %v\n%s", err, wgslOut)
	}
}

const texArrayMipWGSL = `
struct Params {
	layer: i32,
	lod: f32,
	pad0: f32,
	pad1: f32,
}

@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var arrTex: texture_2d_array<f32>;
@group(0) @binding(2) var arrSamp: sampler;

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) uv: vec2<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = vec4<f32>(in.pos, 1.0);
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let a = textureSample(arrTex, arrSamp, in.uv, params.layer);
	let b = textureSampleLevel(arrTex, arrSamp, in.uv, params.layer, params.lod);
	let c = textureLoad(arrTex, vec2<i32>(0, 0), params.layer, 0);
	let dims = textureDimensions(arrTex, 1);
	let scale = select(0.5, 1.0, dims.x > 0u);
	return (a + b + c) * scale;
}
`

func TestCompileTexture2DArrayAndMipEmitters(t *testing.T) {
	prog, err := wgsl.CompilePipeline(texArrayMipWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline tex2darray: %v", err)
	}
	ir := prog.IR
	if len(ir.Bindings) != 3 || ir.Bindings[1].Type.Main != shaderir.Texture2DArray {
		t.Fatalf("unexpected bindings: %+v", ir.Bindings)
	}

	mslOut, err := msl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"texture2d_array<float> B1 [[texture(0)]]",
		"B1.sample(B2, (l2).M1, uint((B0).M0))",
		"B1.sample(B2, (l2).M1, uint((B0).M0), level((B0).M1))",
		"B1.read(uint2(",
		"B1.get_width(uint(1))",
	} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, mslOut.Source)
		}
	}

	hlslOut, err := hlsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"Texture2DArray B1 : register(t0);",
		"B1.Sample(B2, float3((l2).M1, float((B0).M0)))",
		"B1.SampleLevel(B2, float3((l2).M1, float((B0).M0)), (B0).M1)",
		"B1.Load(int4(",
	} {
		if !strings.Contains(hlslOut.PixelSource, want) {
			t.Errorf("HLSL PS missing %q:\n%s", want, hlslOut.PixelSource)
		}
	}

	for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300} {
		glslOut, err := glsl.CompilePipeline(ir, ver)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline(%v): %v", ver, err)
		}
		wants := []string{
			"uniform sampler2DArray S_t1_s2;",
			"texture(S_t1_s2, vec3((l2).M1, float((B0).M0)))",
			"textureLod(S_t1_s2, vec3((l2).M1, float((B0).M0)), (B0).M1)",
			"texelFetch(S_t1_raw, ivec3(",
			"uvec2(textureSize(S_t1_raw, int(1)).xy)",
		}
		if ver == glsl.GLSLVersionES300 {
			wants = append(wants, "precision highp sampler2DArray;")
		}
		for _, want := range wants {
			if !strings.Contains(glslOut.FragmentSource, want) {
				t.Errorf("GLSL(%v) FS missing %q:\n%s", ver, want, glslOut.FragmentSource)
			}
		}
		if len(glslOut.SamplerPairs) < 1 || glslOut.SamplerPairs[0].TextureType != shaderir.Texture2DArray {
			t.Errorf("GLSL(%v) SamplerPairs = %+v, want Texture2DArray", ver, glslOut.SamplerPairs)
		}
	}

	wgslOut, err := irwgsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"texture_2d_array<f32>",
		"textureSample(B1, B2,",
		"textureSampleLevel(B1, B2,",
		"textureLoad(B1,",
		"textureDimensions(B1, 1i)",
	} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL missing %q:\n%s", want, wgslOut)
		}
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("emitted 2D array WGSL did not round-trip: %v\n%s", err, wgslOut)
	}
}

const tex3DWGSL = `
struct Params {
	lod: f32,
	pad0: f32,
	pad1: f32,
	pad2: f32,
}

@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var volTex: texture_3d<f32>;
@group(0) @binding(2) var volSamp: sampler;

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) uvw: vec3<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uvw: vec3<f32>,
}

@vertex
fn vs_main(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = vec4<f32>(in.pos, 1.0);
	out.uvw = in.uvw;
	return out;
}

@fragment
fn fs_main(in: VertexOut) -> @location(0) vec4<f32> {
	let a = textureSample(volTex, volSamp, in.uvw);
	let b = textureSampleLevel(volTex, volSamp, in.uvw, params.lod);
	let g = textureSampleGrad(volTex, volSamp, in.uvw, vec3<f32>(0.1, 0.0, 0.0), vec3<f32>(0.0, 0.1, 0.0));
	let c = textureLoad(volTex, vec3<i32>(0, 0, 0), 0);
	let dims = textureDimensions(volTex, 0);
	let scale = select(0.5, 1.0, dims.z > 0u);
	return (a + b + g + c) * scale;
}
`

func TestCompileTexture3DEmitters(t *testing.T) {
	prog, err := wgsl.CompilePipeline(tex3DWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline tex3d: %v", err)
	}
	ir := prog.IR
	if len(ir.Bindings) != 3 || ir.Bindings[1].Type.Main != shaderir.Texture3D {
		t.Fatalf("unexpected bindings: %+v", ir.Bindings)
	}

	mslOut, err := msl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"texture3d<float> B1 [[texture(0)]]",
		"B1.sample(B2, (l2).M1)",
		"B1.sample(B2, (l2).M1, level((B0).M0))",
		"B1.sample(B2, (l2).M1, gradient3d(",
		"B1.read(uint3(",
		"uint3(B1.get_width(uint(0)), B1.get_height(uint(0)), B1.get_depth(uint(0)))",
	} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, mslOut.Source)
		}
	}

	hlslOut, err := hlsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"Texture3D B1 : register(t0);",
		"uint3 __dim3(Texture3D t, uint lod)",
		"B1.Sample(B2, (l2).M1)",
		"B1.SampleLevel(B2, (l2).M1, (B0).M0)",
		"B1.SampleGrad(B2, (l2).M1,",
		"B1.Load(int4(",
		"__dim3(B1, uint(0))",
	} {
		if !strings.Contains(hlslOut.PixelSource, want) {
			t.Errorf("HLSL PS missing %q:\n%s", want, hlslOut.PixelSource)
		}
	}

	for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300} {
		glslOut, err := glsl.CompilePipeline(ir, ver)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline(%v): %v", ver, err)
		}
		wants := []string{
			"uniform sampler3D S_t1_s2;",
			"texture(S_t1_s2, (l2).M1)",
			"textureLod(S_t1_s2, (l2).M1, (B0).M0)",
			"textureGrad(S_t1_s2, (l2).M1,",
			"texelFetch(S_t1_raw, ivec3(",
			"uvec3(textureSize(S_t1_raw, int(0)))",
		}
		if ver == glsl.GLSLVersionES300 {
			wants = append(wants, "precision highp sampler3D;")
		}
		for _, want := range wants {
			if !strings.Contains(glslOut.FragmentSource, want) {
				t.Errorf("GLSL(%v) FS missing %q:\n%s", ver, want, glslOut.FragmentSource)
			}
		}
		if len(glslOut.SamplerPairs) < 1 || glslOut.SamplerPairs[0].TextureType != shaderir.Texture3D {
			t.Errorf("GLSL(%v) SamplerPairs = %+v, want Texture3D", ver, glslOut.SamplerPairs)
		}
	}

	wgslOut, err := irwgsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"texture_3d<f32>",
		"textureSample(B1, B2,",
		"textureSampleLevel(B1, B2,",
		"textureSampleGrad(B1, B2,",
		"textureLoad(B1,",
		"textureDimensions(B1, 0i)",
	} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL missing %q:\n%s", want, wgslOut)
		}
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("emitted 3D WGSL did not round-trip: %v\n%s", err, wgslOut)
	}
}

func TestPipelineTextureOverloadErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "cube_with_vec2",
			src: `
@group(0) @binding(0) var c: texture_cube<f32>;
@group(0) @binding(1) var s: sampler;
@fragment fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	return textureSample(c, s, uv);
}`,
		},
		{
			name: "array_missing_layer",
			src: `
@group(0) @binding(0) var a: texture_2d_array<f32>;
@group(0) @binding(1) var s: sampler;
@fragment fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	return textureSample(a, s, uv);
}`,
		},
		{
			name: "array_float_layer",
			src: `
@group(0) @binding(0) var a: texture_2d_array<f32>;
@group(0) @binding(1) var s: sampler;
@fragment fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	return textureSample(a, s, uv, 1.5);
}`,
		},
		{
			name: "array_sample_level_missing_lod",
			src: `
@group(0) @binding(0) var a: texture_2d_array<f32>;
@group(0) @binding(1) var s: sampler;
@fragment fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	return textureSampleLevel(a, s, uv, 1);
}`,
		},
		{
			name: "tex3d_with_vec2",
			src: `
@group(0) @binding(0) var v: texture_3d<f32>;
@group(0) @binding(1) var s: sampler;
@fragment fn fs_main(@location(0) uv: vec2<f32>) -> @location(0) vec4<f32> {
	return textureSample(v, s, uv);
}`,
		},
		{
			name: "tex3d_load_with_vec2",
			src: `
@group(0) @binding(0) var v: texture_3d<f32>;
@fragment fn fs_main() -> @location(0) vec4<f32> {
	return textureLoad(v, vec2<i32>(0, 0), 0);
}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := wgsl.CompilePipeline(tc.src); err == nil {
				t.Fatalf("expected compile error for %s, got nil", tc.name)
			}
		})
	}
}

func TestUniformArrayStride(t *testing.T) {
	const frag = `
@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(0.0);
}
`
	for _, tc := range []struct {
		name, decl string
		want       string
	}{
		{"scalar", "struct U { w: array<f32, 4>, s: f32 }\n@group(0) @binding(0) var<uniform> u: U;", "4 bytes apart"},
		{"vec2", "@group(0) @binding(0) var<uniform> u: array<vec2<f32>, 4>;", "8 bytes apart"},
		{"nested struct", "struct E { a: f32, b: f32 }\nstruct U { e: array<E, 2> }\n@group(0) @binding(0) var<uniform> u: U;", "8 bytes apart"},
		{"vec4", "@group(0) @binding(0) var<uniform> u: array<vec4<f32>, 4>;", ""},
		{"vec3", "struct U { v: array<vec3<f32>, 2>, s: f32 }\n@group(0) @binding(0) var<uniform> u: U;", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(tc.decl + frag)
			if tc.want == "" {
				if err != nil {
					t.Fatalf("CompilePipeline: %v", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("CompilePipeline error = %v, want one containing %q", err, tc.want)
			}
		})
	}
	const storage = "@group(0) @binding(0) var<storage, read> s: array<f32, 4>;"
	if _, err := wgsl.CompilePipeline(storage + frag); err != nil {
		t.Fatalf("storage arrays keep natural strides: %v", err)
	}
}

func TestVoidFragmentDepthOnlyShadowPipeline(t *testing.T) {
	const src = `
struct Params {
	cutoff: f32,
	pad0: f32,
	pad1: f32,
	pad2: f32,
}

@group(0) @binding(0) var<uniform> params: Params;
@group(0) @binding(1) var base_tex: texture_2d<f32>;
@group(0) @binding(2) var base_samp: sampler;

struct VertexIn {
	@location(0) pos: vec3<f32>,
	@location(1) uv: vec2<f32>,
}

struct VertexOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@vertex
fn vs_shadow(in: VertexIn) -> VertexOut {
	var out: VertexOut;
	out.pos = vec4<f32>(in.pos, 1.0);
	out.uv = in.uv;
	return out;
}

@fragment
fn fs_shadow(@location(0) uv: vec2<f32>) {
	let a = textureSample(base_tex, base_samp, uv).a;
	if (a < params.cutoff) {
		discard;
	}
	if (a > 0.99) {
		return;
	}
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("CompilePipeline void fragment: %v", err)
	}
	if !prog.IR.FragmentVoid {
		t.Fatalf("expected FragmentVoid == true")
	}
	if len(prog.IR.FragmentOutputs) != 0 {
		t.Fatalf("expected 0 FragmentOutputs, got %d", len(prog.IR.FragmentOutputs))
	}
	if prog.IR.FragmentEntry != "fs_shadow" {
		t.Fatalf("FragmentEntry = %q, want fs_shadow", prog.IR.FragmentEntry)
	}

	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	if !strings.Contains(mslOut.Source, "fragment void fs_shadow(") || !strings.Contains(mslOut.Source, "discard_fragment();") || strings.Contains(mslOut.Source, "fragment float4") || strings.Contains(mslOut.Source, "[[color(0)]]") {
		t.Errorf("unexpected void-fragment MSL:\n%s", mslOut.Source)
	}

	hlslOut, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	if !strings.Contains(hlslOut.PixelSource, "void fs_shadow(StageOut __in, bool __front_facing : SV_IsFrontFace)") ||
		!strings.Contains(hlslOut.PixelSource, "discard;\n\t\treturn;") ||
		strings.Contains(hlslOut.PixelSource, "SV_TARGET") ||
		strings.Contains(hlslOut.PixelSource, "return (float4)0;") {
		t.Errorf("unexpected void-fragment HLSL:\n%s", hlslOut.PixelSource)
	}

	for _, tc := range []struct {
		name string
		ver  glsl.GLSLVersion
	}{
		{"GLSL330", glsl.GLSLVersionDefault},
		{"GLES300", glsl.GLSLVersionES300},
	} {
		glOut, err := glsl.CompilePipeline(prog.IR, tc.ver)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline(%s): %v", tc.name, err)
		}
		if !strings.Contains(glOut.FragmentSource, "discard;") || strings.Contains(glOut.FragmentSource, "fragColor") {
			t.Errorf("unexpected void-fragment %s:\n%s", tc.name, glOut.FragmentSource)
		}
	}

	wgslOut, err := irwgsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	if !strings.Contains(wgslOut, "@fragment fn fs_shadow(nsgo_in: StageOut, @builtin(front_facing) nsgo_front_facing: bool) {") ||
		!strings.Contains(wgslOut, "discard;") ||
		strings.Contains(wgslOut, "-> @location(0)") {
		t.Errorf("unexpected void-fragment WGSL:\n%s", wgslOut)
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("void-fragment WGSL round-trip failed: %v\n%s", err, wgslOut)
	}

	// Returning a value from a void @fragment must be rejected.
	const badReturn = `
@fragment
fn fs_bad() {
	return vec4<f32>(1.0);
}
`
	if _, err := wgsl.CompilePipeline(badReturn); err == nil {
		t.Errorf("expected error when returning a value from a void @fragment")
	}

	// Selecting between color and void @fragment entries in the same module must keep FragmentVoid isolated per entry.
	const multiEntry = `
@vertex
fn vs_main(@location(0) pos: vec3<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 1.0);
}

@fragment
fn fs_color() -> @location(0) vec4<f32> {
	return vec4<f32>(1.0);
}

@fragment
fn fs_depth() {
	discard;
}
`
	multi, err := wgsl.CompilePipeline(multiEntry)
	if err != nil {
		t.Fatalf("CompilePipeline multiEntry: %v", err)
	}
	if multi.IR.FragmentVoid {
		t.Fatalf("default fs_color entry unexpectedly set FragmentVoid")
	}
	depthIR, err := multi.SelectEntries("vs_main", "fs_depth", "")
	if err != nil {
		t.Fatalf("SelectEntries fs_depth: %v", err)
	}
	if !depthIR.FragmentVoid {
		t.Fatalf("selected fs_depth entry missing FragmentVoid")
	}
}

func TestComputeAtomicsAndEmitters(t *testing.T) {
	// Exact minimal repro from #3389.
	const reproWGSL = `
@group(0) @binding(0) var<storage, read_write> args: array<atomic<u32>>;

@compute @workgroup_size(64)
fn count(@builtin(global_invocation_id) gid: vec3<u32>) {
	let _ = atomicAdd(&args[1], 1u);
}
`
	repro, err := wgsl.CompilePipeline(reproWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline repro: %v", err)
	}
	if len(repro.IR.Bindings) != 1 || repro.IR.Bindings[0].Type.Main != shaderir.Array ||
		repro.IR.Bindings[0].Type.Sub[0].Main != shaderir.AtomicUint {
		t.Fatalf("unexpected repro binding type: %+v", repro.IR.Bindings)
	}

	// Comprehensive compute shader exercising all 11 atomic built-ins on u32 and i32,
	// storage array, struct with atomic member, workgroup atomics, pointer let binding,
	// helper function touching workgroup memory, and phony/standalone statements.
	const allAtomicsWGSL = `
struct IndirectArgs {
	vertexCount: u32,
	instanceCount: atomic<u32>,
	firstVertex: u32,
	firstInstance: u32,
}

@group(0) @binding(0) var<storage, read_write> ubuf: array<atomic<u32>>;
@group(0) @binding(1) var<storage, read_write> ibuf: array<atomic<i32>>;
@group(0) @binding(2) var<storage, read_write> indirect: IndirectArgs;
@group(0) @binding(3) var<storage, read_write> out: array<u32>;

var<workgroup> wgCount: atomic<u32>;
var<workgroup> wgSigned: array<atomic<i32>, 4>;

fn bumpWorkgroup(idx: u32) -> u32 {
	let prev = atomicAdd(&wgCount, 1u);
	let _ = atomicMin(&wgSigned[idx & 3u], -5i);
	return prev;
}

@compute @workgroup_size(4)
fn all_atomics(
	@builtin(global_invocation_id) gid: vec3<u32>,
	@builtin(local_invocation_index) lidx: u32,
) {
	let p = &ubuf[gid.x];
	atomicStore(p, 10u);
	let loaded = atomicLoad(p);
	let a = atomicAdd(&ubuf[0], 1u);
	let b = atomicSub(&ubuf[1], 2u);
	let c = atomicMax(&ubuf[2], 7u);
	let d = atomicMin(&ubuf[3], 3u);
	let e = atomicAnd(&ubuf[4], 15u);
	let f = atomicOr(&ubuf[5], 4u);
	let g = atomicXor(&ubuf[6], 1u);
	let h = atomicExchange(&ubuf[7], 9u);
	let ucas = atomicCompareExchangeWeak(&ubuf[8], 0u, 42u);

	atomicStore(&ibuf[0], -10i);
	let il = atomicLoad(&ibuf[0]);
	let ia = atomicAdd(&ibuf[1], -3i);
	let is = atomicSub(&ibuf[2], 4i);
	let imax = atomicMax(&ibuf[3], -1i);
	let imin = atomicMin(&ibuf[4], -9i);
	let iand = atomicAnd(&ibuf[5], 7i);
	let ior = atomicOr(&ibuf[6], 8i);
	let ixor = atomicXor(&ibuf[7], 3i);
	let ixch = atomicExchange(&ibuf[8], -2i);
	let icas = atomicCompareExchangeWeak(&ibuf[9], -2i, 12i);

	_ = atomicAdd(&indirect.instanceCount, 1u);
	atomicAdd(&indirect.instanceCount, 1u);
	let _ = bumpWorkgroup(lidx);
	let _ = bumpWorkgroup(lidx);
	workgroupBarrier();

	if (ucas.exchanged && icas.exchanged) {
		out[0] = loaded + a + b + c + d + e + f + g + h + ucas.old_value + u32(il + ia + is + imax + imin + iand + ior + ixor + ixch + icas.old_value);
	}
}
`
	prog, err := wgsl.CompilePipeline(allAtomicsWGSL)
	if err != nil {
		t.Fatalf("CompilePipeline allAtomicsWGSL: %v", err)
	}
	ir := prog.IR
	if len(ir.Workgroups) != 2 || ir.Workgroups[0].Main != shaderir.AtomicUint ||
		ir.Workgroups[1].Main != shaderir.Array || ir.Workgroups[1].Sub[0].Main != shaderir.AtomicInt {
		t.Fatalf("unexpected IR Workgroups: %+v", ir.Workgroups)
	}

	// WGSL emitter + round-trip check
	wgslOut, err := irwgsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"var<storage, read_write> B0: array<atomic<u32>>;",
		"var<storage, read_write> B1: array<atomic<i32>>;",
		"var<workgroup> W0: atomic<u32>;",
		"var<workgroup> W1: array<atomic<i32>, 4>;",
		"atomicStore(&(",
		"atomicLoad(&(",
		"atomicAdd(&(",
		"atomicSub(&(",
		"atomicMax(&(",
		"atomicMin(&(",
		"atomicAnd(&(",
		"atomicOr(&(",
		"atomicXor(&(",
		"atomicExchange(&(",
		"let nsgo_cas = atomicCompareExchangeWeak(&(",
		"nsgo_cas.old_value, nsgo_cas.exchanged",
	} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL missing %q:\n%s", want, wgslOut)
		}
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("WGSL round-trip failed: %v\n%s", err, wgslOut)
	}

	// MSL emitter
	mslOut, err := msl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"device atomic_uint* B0",
		"device atomic_int* B1",
		"atomic_uint M1;",
		"threadgroup atomic_uint W0;",
		"threadgroup array<atomic_int, 4> W1;",
		"threadgroup atomic_uint& W0",
		"atomic_store_explicit(&(",
		"atomic_load_explicit(&(",
		"atomic_fetch_add_explicit(&(",
		"atomic_fetch_sub_explicit(&(",
		"atomic_fetch_max_explicit(&(",
		"atomic_fetch_min_explicit(&(",
		"atomic_fetch_and_explicit(&(",
		"atomic_fetch_or_explicit(&(",
		"atomic_fetch_xor_explicit(&(",
		"atomic_exchange_explicit(&(",
		"atomic_compare_exchange_weak_explicit(&(",
		"memory_order_relaxed",
	} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, mslOut.Source)
		}
	}

	// HLSL SM 5.0 emitter
	hlslOut, err := hlsl.CompilePipeline(ir)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"RWStructuredBuffer<uint> B0 : register(u0);",
		"RWStructuredBuffer<int> B1 : register(u1);",
		"groupshared uint W0;",
		"groupshared int W1[4];",
		"InterlockedAdd(",
		"(0u - (2u))",
		"-(4)",
		"InterlockedMax(",
		"InterlockedMin(",
		"InterlockedAnd(",
		"InterlockedOr(",
		"InterlockedXor(",
		"InterlockedExchange(",
		"InterlockedCompareExchange(",
		"__make_",
	} {
		if !strings.Contains(hlslOut.ComputeSource, want) {
			t.Errorf("HLSL missing %q:\n%s", want, hlslOut.ComputeSource)
		}
	}

	// GLSL 4.30 Core & ES 3.10 emitters
	for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersion430, glsl.GLSLVersionES310} {
		glOut, err := glsl.CompilePipeline(ir, ver)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline(%v): %v", ver, err)
		}
		for _, want := range []string{
			"shared uint W0;",
			"shared int W1[4];",
			"atomicOr(",
			"atomicExchange(",
			"atomicAdd(",
			"(0u - (2u))",
			"-(4)",
			"atomicMax(",
			"atomicMin(",
			"atomicAnd(",
			"atomicXor(",
			"atomicCompSwap(",
		} {
			if !strings.Contains(glOut.ComputeSource, want) {
				t.Errorf("GLSL(%v) missing %q:\n%s", ver, want, glOut.ComputeSource)
			}
		}
	}

	// GLSL 3.30 / ES 3.00 must reject compute shaders with atomics / workgroup vars.
	if _, err := glsl.CompilePipeline(ir, glsl.GLSLVersionDefault); err == nil {
		t.Errorf("expected GLSL 3.30 to reject compute atomics")
	}
	if _, err := glsl.CompilePipeline(ir, glsl.GLSLVersionES300); err == nil {
		t.Errorf("expected GLSL ES 3.00 to reject compute atomics")
	}
}

func TestAtomicValidationErrorsAndFragmentRejection(t *testing.T) {
	// Fragment-only non-pipeline shaders (wgsl.Compile / core.CompileShader) must continue to reject atomic and ptr.
	nonPipelineCases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "fragment atomic type",
			src:  `fn shade(uv: vec2f) -> vec4f { var x: atomic<u32>; return vec4f(0.0); }`,
			want: "a shader takes no atomic",
		},
		{
			name: "fragment ptr type",
			src:  `fn shade(uv: vec2f) -> vec4f { var x: ptr<function, u32>; return vec4f(0.0); }`,
			want: "a shader takes no ptr",
		},
		{
			name: "fragment address-of operator",
			src:  `fn shade(uv: vec2f) -> vec4f { var x = 1u; let p = &x; return vec4f(0.0); }`,
			want: "a shader takes no pointers",
		},
		{
			name: "fragment atomicAdd call",
			src:  `fn shade(uv: vec2f) -> vec4f { let x = atomicAdd(0u, 1u); return vec4f(0.0); }`,
			want: "a shader takes no resources",
		},
	}
	for _, tc := range nonPipelineCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := wgsl.Compile(tc.src)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.want)
			}
		})
	}

	pipelineErrCases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "atomic f32 rejected",
			src: `
@group(0) @binding(0) var<storage, read_write> bad: array<atomic<f32>>;
@compute @workgroup_size(1) fn main() {}`,
			want: "i32 or u32",
		},
		{
			name: "atomic in uniform rejected",
			src: `
@group(0) @binding(0) var<uniform> bad: atomic<u32>;
@compute @workgroup_size(1) fn main() {}`,
			want: "uniform buffer bad cannot contain atomic",
		},
		{
			name: "atomic in read-only storage rejected",
			src: `
@group(0) @binding(0) var<storage, read> bad: array<atomic<u32>>;
@compute @workgroup_size(1) fn main() {}`,
			want: "read-only storage buffer bad cannot contain atomic",
		},
		{
			name: "atomic in local var rejected",
			src: `
@compute @workgroup_size(1) fn main() {
	var x: atomic<u32>;
}`,
			want: "cannot contain atomic",
		},
		{
			name: "direct read of atomic rejected",
			src: `
@group(0) @binding(0) var<storage, read_write> a: array<atomic<u32>>;
@compute @workgroup_size(1) fn main() {
	let x = a[0];
}`,
			want: "atomicLoad",
		},
		{
			name: "direct assign to atomic rejected",
			src: `
@group(0) @binding(0) var<storage, read_write> a: array<atomic<u32>>;
@compute @workgroup_size(1) fn main() {
	a[0] = 1u;
}`,
			want: "atomicStore",
		},
		{
			name: "atomicAdd without address-of rejected",
			src: `
@group(0) @binding(0) var<storage, read_write> a: array<atomic<u32>>;
@compute @workgroup_size(1) fn main() {
	let _ = atomicAdd(a[0], 1u);
}`,
			want: "pointer to atomic",
		},
		{
			name: "atomicAdd type mismatch rejected",
			src: `
@group(0) @binding(0) var<storage, read_write> a: array<atomic<u32>>;
@compute @workgroup_size(1) fn main() {
	let _ = atomicAdd(&a[0], 1i);
}`,
			want: "cannot use a i32 as a u32",
		},
		{
			name: "workgroup var with group/binding rejected",
			src: `
@group(0) @binding(0) var<workgroup> w: atomic<u32>;
@compute @workgroup_size(1) fn main() {}`,
			want: "must not have @group or @binding",
		},
		{
			name: "workgroup var with runtime-sized array rejected",
			src: `
var<workgroup> w: array<atomic<u32>>;
@compute @workgroup_size(1) fn main() {}`,
			want: "runtime-sized array",
		},
		{
			name: "workgroup var in fragment rejected",
			src: `
var<workgroup> w: atomic<u32>;
@fragment fn fs_main() -> @location(0) vec4<f32> {
	let x = atomicLoad(&w);
	return vec4<f32>(f32(x));
}`,
			want: "only allowed in @compute",
		},
		{
			name: "workgroup var via helper in vertex rejected",
			src: `
var<workgroup> w: atomic<u32>;
fn helper() -> u32 { return atomicLoad(&w); }
@vertex fn vs_main() -> @builtin(position) vec4<f32> {
	return vec4<f32>(f32(helper()));
}`,
			want: "only allowed in @compute",
		},
		{
			name: "ptr type annotation rejected in pipeline",
			src: `
fn f(p: ptr<storage, atomic<u32>, read_write>) {}
@compute @workgroup_size(1) fn main() {}`,
			want: "a shader takes no ptr",
		},
	}
	for _, tc := range pipelineErrCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(tc.src)
			if err == nil {
				t.Fatalf("expected error containing %q, got nil", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want substring %q", err.Error(), tc.want)
			}
		})
	}
}

func TestWorkgroupHelpersSkippedInNonComputeAndNestedArrays(t *testing.T) {
	const src = `
@group(0) @binding(0) var<storage, read_write> outBuf: array<u32>;
var<workgroup> grid: array<array<atomic<u32>, 4>, 2>;

fn bump(r: u32, c: u32) -> u32 {
	return atomicAdd(&grid[r][c], 1u);
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(pos, 0.0, 1.0);
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(1.0);
}

@compute @workgroup_size(1)
fn cs_main() {
	outBuf[0] = bump(1u, 2u);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("CompilePipeline: %v", err)
	}
	hlslOut, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	if !strings.Contains(hlslOut.ComputeSource, "groupshared uint W0[2][4];") {
		t.Errorf("HLSL ComputeSource missing nested groupshared array:\n%s", hlslOut.ComputeSource)
	}
	if strings.Contains(hlslOut.VertexSource, "W0") || strings.Contains(hlslOut.PixelSource, "W0") {
		t.Errorf("HLSL vertex/pixel source leaked workgroup helper referencing W0:\nVS:\n%s\nPS:\n%s", hlslOut.VertexSource, hlslOut.PixelSource)
	}
	glslOut, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline: %v", err)
	}
	if strings.Contains(glslOut.VertexSource, "W0") || strings.Contains(glslOut.FragmentSource, "W0") {
		t.Errorf("GLSL vertex/fragment source leaked workgroup helper referencing W0:\nVS:\n%s\nFS:\n%s", glslOut.VertexSource, glslOut.FragmentSource)
	}
	raw, err := shaderir.MarshalProgram(prog.IR)
	if err != nil {
		t.Fatalf("MarshalProgram: %v", err)
	}
	decoded, err := shaderir.UnmarshalProgram(raw)
	if err != nil {
		t.Fatalf("UnmarshalProgram: %v", err)
	}
	if len(decoded.Workgroups) != 1 {
		t.Fatalf("decoded Workgroups = %d, want 1", len(decoded.Workgroups))
	}
}

func TestZeroInitializationAcrossBackends(t *testing.T) {
	const src = `
struct S {
	a: f32,
	b: vec2<f32>,
	c: i32,
}

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	var x: f32;
	var s: S;
	var a: array<f32, 3>;
	var total: f32 = x + s.a + s.b.x + f32(s.c) + a[0] + a[2];
	for (var i: i32 = 0; i < 4; i = i + 1) {
		var acc: f32;
		var inner: S;
		var arr: array<f32, 3>;
		acc = acc + 1.0;
		inner.a = inner.a + 2.0;
		arr[1] = arr[1] + 3.0;
		total = total + acc + inner.a + arr[1];
	}
	return vec4<f32>(total, 0.0, 0.0, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}

	// GLSL ES 3.00 & 3.30 Core
	for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersionDefault, glsl.GLSLVersionES300} {
		out, err := glsl.CompilePipeline(prog.IR, ver)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline(%v): %v", ver, err)
		}
		fs := out.FragmentSource
		if strings.Contains(fs, "// init") {
			t.Errorf("GLSL(%v) emitted no-op // init comment:\n%s", ver, fs)
		}
		for _, want := range []string{
			"float l1 = 0.0;",
			"S0 l2 = S0(0.0, vec2(0.0), 0);",
			"float l3[3];",
			"l3[0] = 0.0;",
			"l3[2] = 0.0;",
			"\t\tl6 = 0.0;",
			"\t\tl7 = S0(0.0, vec2(0.0), 0);",
			"\t\tl8[0] = 0.0;",
			"\t\tl8[2] = 0.0;",
		} {
			if !strings.Contains(fs, want) {
				t.Errorf("GLSL(%v) missing executable zero-init %q:\n%s", ver, want, fs)
			}
		}
	}

	// HLSL SM 5.0
	hlslOut, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	ps := hlslOut.PixelSource
	if strings.Contains(ps, "// init") {
		t.Errorf("HLSL emitted no-op // init comment:\n%s", ps)
	}
	if strings.Contains(ps, "(A") {
		t.Errorf("HLSL emitted invalid array cast (A...)0:\n%s", ps)
	}
	for _, want := range []string{
		"float l1 = (float)0;",
		"S0 l2 = (S0)0;",
		"l3[0] = (float)0;",
		"l3[2] = (float)0;",
		"\t\tl6 = (float)0;",
		"\t\tl7 = (S0)0;",
		"\t\tl8[0] = (float)0;",
		"\t\tl8[2] = (float)0;",
	} {
		if !strings.Contains(ps, want) {
			t.Errorf("HLSL missing executable zero-init %q:\n%s", want, ps)
		}
	}

	// WGSL emitter (and round-trip validation through our WGSL compiler)
	wgslOut, err := irwgsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	if strings.Contains(wgslOut, "// init") {
		t.Errorf("WGSL emitted no-op // init comment:\n%s", wgslOut)
	}
	for _, want := range []string{
		"l1 = f32();",
		"l2 = S0();",
		"l3 = array<f32, 3>();",
		"\t\tl6 = f32();",
		"\t\tl7 = S0();",
		"\t\tl8 = array<f32, 3>();",
	} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL missing executable zero-init %q:\n%s", want, wgslOut)
		}
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("emitted WGSL failed round-trip CompilePipeline: %v\n%s", err, wgslOut)
	}

	// MSL emitter
	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{
		"\t\tl6 = {};",
		"\t\tl7 = {};",
		"\t\tl8 = {};",
	} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL missing loop-body zero-init %q:\n%s", want, mslOut.Source)
		}
	}
}

func TestTextureDimensionsAndStorageTexturesAcrossBackends(t *testing.T) {
	const renderSrc = `
@group(0) @binding(0) var t2d: texture_2d<f32>;
@group(0) @binding(1) var tArr: texture_2d_array<f32>;
@group(0) @binding(2) var tCube: texture_cube<f32>;
@group(0) @binding(3) var tDepth: texture_depth_2d;
@group(0) @binding(4) var t3d: texture_3d<f32>;
@group(0) @binding(5) var tMS: texture_multisampled_2d<f32>;

@fragment
fn fs_main() -> @location(0) vec4<f32> {
	let d0 = textureDimensions(t2d);
	let d1 = textureDimensions(t2d, 1);
	let d2 = textureDimensions(tArr, 0);
	let d3 = textureDimensions(tCube, 2);
	let d4 = textureDimensions(tDepth);
	let d5 = textureDimensions(t3d, 0);
	let d6 = textureDimensions(tMS);
	let sum = d0 + d1 + d2 + d3 + d4 + d5.xy + d6;
	return vec4<f32>(f32(sum.x), f32(sum.y), f32(d5.z), 1.0);
}
`
	rProg, err := wgsl.CompilePipeline(renderSrc)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline render: %v", err)
	}

	// HLSL: no uint2(0u, 0u) stub, typed helpers for all texture kinds.
	rHLSL, err := hlsl.CompilePipeline(rProg.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline render: %v", err)
	}
	if strings.Contains(rHLSL.PixelSource, "uint2(0u, 0u)") {
		t.Errorf("HLSL render still emitted uint2(0u, 0u) stub:\n%s", rHLSL.PixelSource)
	}
	for _, want := range []string{
		"uint2 __dim2(Texture2D t, uint lod)",
		"uint2 __dim2Array(Texture2DArray t, uint lod)",
		"uint2 __dimCube(TextureCube t, uint lod)",
		"uint3 __dim3(Texture3D t, uint lod)",
		"uint2 __dim2MS(Texture2DMS<float4> t)",
		"__dim2(B0, 0u)",
		"__dim2(B0, uint(1))",
		"__dim2Array(B1, uint(0))",
		"__dimCube(B2, uint(2))",
		"__dim2(B3, 0u)",
		"__dim3(B4, uint(0))",
		"__dim2MS(B5)",
	} {
		if !strings.Contains(rHLSL.PixelSource, want) {
			t.Errorf("HLSL render missing %q:\n%s", want, rHLSL.PixelSource)
		}
	}

	// GLSL 4.30 Core
	rGLSL, err := glsl.CompilePipeline(rProg.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline render: %v", err)
	}
	for _, want := range []string{
		"uniform sampler2D S_t0_raw;",
		"uniform sampler2DArray S_t1_raw;",
		"uniform samplerCube S_t2_raw;",
		"uniform sampler3D S_t4_raw;",
		"uniform sampler2DMS S_t5_raw;",
		"uvec2(textureSize(S_t0_raw, 0))",
		"uvec2(textureSize(S_t1_raw, int(0)).xy)",
		"uvec3(textureSize(S_t4_raw, int(0)))",
		"uvec2(textureSize(S_t5_raw))",
	} {
		if !strings.Contains(rGLSL.FragmentSource, want) {
			t.Errorf("GLSL render missing %q:\n%s", want, rGLSL.FragmentSource)
		}
	}

	// Compute shader with rgba8unorm, r32uint, r32sint, r32float storage textures + helper.
	const computeSrc = `
@group(0) @binding(0) var imgRGBA: texture_storage_2d<rgba8unorm, write>;
@group(0) @binding(1) var imgU32: texture_storage_2d<r32uint, write>;
@group(0) @binding(2) var imgI32: texture_storage_2d<r32sint, write>;
@group(0) @binding(3) var imgF32: texture_storage_2d<r32float, write>;
@group(0) @binding(4) var imgReadU32: texture_storage_2d<r32uint, read>;

fn write_all(c: vec2<i32>) {
	let d0 = textureDimensions(imgRGBA);
	let d1 = textureDimensions(imgU32);
	let d2 = textureDimensions(imgI32);
	let d3 = textureDimensions(imgF32);
	let prev = textureLoad(imgReadU32, c);
	textureStore(imgRGBA, c, vec4<f32>(f32(d0.x), f32(d3.y), 0.0, 1.0));
	textureStore(imgU32, c, vec4<u32>(prev.x + d1.x, 0u, 0u, 1u));
	textureStore(imgI32, c, vec4<i32>(i32(d2.x), -1, 0, 1));
	textureStore(imgF32, c, vec4<f32>(1.5, 0.0, 0.0, 1.0));
}

@compute @workgroup_size(1, 1, 1)
fn cs_main(@builtin(global_invocation_id) gid: vec3<u32>) {
	write_all(vec2<i32>(i32(gid.x), i32(gid.y)));
}
`
	cProg, err := wgsl.CompilePipeline(computeSrc)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline compute storage: %v", err)
	}

	// HLSL compute
	cHLSL, err := hlsl.CompilePipeline(cProg.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline compute storage: %v", err)
	}
	if strings.Contains(cHLSL.ComputeSource, "uint2(0u, 0u)") {
		t.Errorf("HLSL compute still emitted uint2(0u, 0u) stub:\n%s", cHLSL.ComputeSource)
	}
	for _, want := range []string{
		"RWTexture2D<float4> B0 : register(u0);",
		"RWTexture2D<uint> B1 : register(u1);",
		"RWTexture2D<int> B2 : register(u2);",
		"RWTexture2D<float> B3 : register(u3);",
		"RWTexture2D<uint> B4 : register(u4);",
		"uint2 __dimStorage2D_float4(RWTexture2D<float4> t)",
		"uint2 __dimStorage2D_uint(RWTexture2D<uint> t)",
		"uint2 __dimStorage2D_int(RWTexture2D<int> t)",
		"uint2 __dimStorage2D_float(RWTexture2D<float> t)",
		"__dimStorage2D_float4(B0)",
		"__dimStorage2D_uint(B1)",
		"__dimStorage2D_int(B2)",
		"__dimStorage2D_float(B3)",
		"uint4(B4[l0], 0u, 0u, 1u)",
		"B1[l0] = (",
		").x;",
	} {
		if !strings.Contains(cHLSL.ComputeSource, want) {
			t.Errorf("HLSL compute storage missing %q:\n%s", want, cHLSL.ComputeSource)
		}
	}

	// GLSL 4.30 & ES 3.10: must use imageSize(B...), imageLoad(B...), and zero SamplerPairs.
	for _, ver := range []glsl.GLSLVersion{glsl.GLSLVersion430, glsl.GLSLVersionES310} {
		cGLSL, err := glsl.CompilePipeline(cProg.IR, ver)
		if err != nil {
			t.Fatalf("glsl.CompilePipeline(%v) compute storage: %v", ver, err)
		}
		if len(cGLSL.SamplerPairs) != 0 {
			t.Errorf("GLSL(%v) registered phantom SamplerPairs for storage textures: %+v", ver, cGLSL.SamplerPairs)
		}
		if strings.Contains(cGLSL.ComputeSource, "S_t") || strings.Contains(cGLSL.ComputeSource, "textureSize(") {
			t.Errorf("GLSL(%v) emitted sampler2D/textureSize for storage textures:\n%s", ver, cGLSL.ComputeSource)
		}
		for _, want := range []string{
			"layout(rgba8, binding = 0) writeonly uniform image2D B0;",
			"layout(r32ui, binding = 1) writeonly uniform uimage2D B1;",
			"layout(r32i, binding = 2) writeonly uniform iimage2D B2;",
			"layout(r32f, binding = 3) writeonly uniform image2D B3;",
			"layout(r32ui, binding = 4) readonly uniform uimage2D B4;",
			"uvec2(imageSize(B0))",
			"uvec2(imageSize(B1))",
			"uvec2(imageSize(B2))",
			"uvec2(imageSize(B3))",
			"imageLoad(B4, ivec2(",
			"imageStore(B1, ivec2(",
			"imageStore(B2, ivec2(",
		} {
			if !strings.Contains(cGLSL.ComputeSource, want) {
				t.Errorf("GLSL(%v) compute storage missing %q:\n%s", ver, want, cGLSL.ComputeSource)
			}
		}
		if ver == glsl.GLSLVersionES310 {
			for _, prec := range []string{"precision highp image2D;", "precision highp uimage2D;", "precision highp iimage2D;"} {
				if !strings.Contains(cGLSL.ComputeSource, prec) {
					t.Errorf("GLSL ES 3.10 missing %q:\n%s", prec, cGLSL.ComputeSource)
				}
			}
		}
	}

	// MSL: texture2d<uint, ...> and texture2d<int, ...> in both kernel and helper params.
	cMSL, err := msl.CompilePipeline(cProg.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline compute storage: %v", err)
	}
	for _, want := range []string{
		"texture2d<float, access::write> B0 [[texture(0)]]",
		"texture2d<uint, access::write> B1 [[texture(1)]]",
		"texture2d<int, access::write> B2 [[texture(2)]]",
		"texture2d<float, access::write> B3 [[texture(3)]]",
		"texture2d<uint, access::read> B4 [[texture(4)]]",
		"texture2d<uint, access::write> B1, texture2d<int, access::write> B2",
		"B4.read(uint2(l0))",
		"uint2(B0.get_width(), B0.get_height())",
	} {
		if !strings.Contains(cMSL.Source, want) {
			t.Errorf("MSL compute storage missing %q:\n%s", want, cMSL.Source)
		}
	}

	// WGSL round-trip
	cWGSL, err := irwgsl.CompilePipeline(cProg.IR)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline compute storage: %v", err)
	}
	if _, err := wgsl.CompilePipeline(cWGSL); err != nil {
		t.Errorf("emitted WGSL compute storage failed round-trip: %v\n%s", err, cWGSL)
	}
}

func TestStorageTextureValidationErrors(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "r32uint rejects vec4<f32>",
			src: `
@group(0) @binding(0) var img: texture_storage_2d<r32uint, write>;
@compute @workgroup_size(1) fn main() {
	var v: vec4<f32> = vec4<f32>(1.0, 0.0, 0.0, 1.0);
	textureStore(img, vec2<i32>(0, 0), v);
}`,
			want: "cannot use a vec4<f32> as a vec4<u32>",
		},
		{
			name: "r32sint rejects vec4<u32>",
			src: `
@group(0) @binding(0) var img: texture_storage_2d<r32sint, write>;
@compute @workgroup_size(1) fn main() {
	var v: vec4<u32> = vec4<u32>(1u, 0u, 0u, 1u);
	textureStore(img, vec2<i32>(0, 0), v);
}`,
			want: "cannot use a vec4<u32> as a vec4<i32>",
		},
		{
			name: "rgba8unorm rejects vec4<i32>",
			src: `
@group(0) @binding(0) var img: texture_storage_2d<rgba8unorm, write>;
@compute @workgroup_size(1) fn main() {
	var v: vec4<i32> = vec4<i32>(1, 0, 0, 1);
	textureStore(img, vec2<i32>(0, 0), v);
}`,
			want: "cannot use a vec4<i32> as a vec4<f32>",
		},
		{
			name: "textureLoad rejects write-only storage texture",
			src: `
@group(0) @binding(0) var img: texture_storage_2d<r32uint, write>;
@compute @workgroup_size(1) fn main() {
	let v = textureLoad(img, vec2<i32>(0, 0));
}`,
			want: "textureLoad requires a read or read_write storage texture",
		},
		{
			name: "textureDimensions rejects mip level on storage texture",
			src: `
@group(0) @binding(0) var img: texture_storage_2d<rgba8unorm, write>;
@compute @workgroup_size(1) fn main() {
	let d = textureDimensions(img, 0);
}`,
			want: "takes 1 argument",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(tc.src)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("CompilePipeline error = %v, want substring %q", err, tc.want)
			}
		})
	}
}

func TestRectangularMatricesAndColumnIndexingAcrossBackends(t *testing.T) {
	const src = `
struct Skin {
	m34: mat3x4<f32>,
	m43: mat4x3<f32>,
	m23: mat2x3<f32>,
	m44: mat4x4<f32>,
}

@group(0) @binding(0) var<storage, read> skins: array<Skin>;

@vertex
fn vs_main(@builtin(vertex_index) idx: u32) -> @builtin(position) vec4<f32> {
	let s = skins[idx];
	let built34 = mat3x4<f32>(
		vec4<f32>(1.0, 2.0, 3.0, 4.0),
		vec4<f32>(5.0, 6.0, 7.0, 8.0),
		vec4<f32>(9.0, 10.0, 11.0, 12.0),
	);
	let built43 = mat4x3<f32>(
		vec3<f32>(1.0, 0.0, 0.0),
		vec3<f32>(0.0, 1.0, 0.0),
		vec3<f32>(0.0, 0.0, 1.0),
		vec3<f32>(2.0, 3.0, 4.0),
	);
	var built23 = mat2x3<f32>(
		vec3<f32>(1.0, 2.0, 3.0),
		vec3<f32>(4.0, 5.0, 6.0),
	);
	built23[1] = vec3<f32>(7.0, 8.0, 9.0);
	built23[0][2] = 10.0;
	built23[0].y = 11.0;

	let col34 = built34[2];
	let col43 = s.m43[3];
	let col44 = s.m44[3];
	let dynCol = built43[idx];
	let prod34 = built34 * vec3<f32>(1.0, 2.0, 3.0);
	let prod43 = built43 * vec4<f32>(1.0, 2.0, 3.0, 1.0);
	let prod23 = built23 * vec2<f32>(1.0, 1.0);
	let v3 = col43 + dynCol + prod43 + prod23;
	return prod34 + col34 + col44 + vec4<f32>(v3, 1.0);
}
`
	prog, err := wgsl.CompilePipeline(src)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}

	// HLSL: floatRxC types, transpose(floatCxR(...)) constructors, matching storage helper return type,
	// transpose(m)[col] column reads, and row-by-row column/element lvalue writes.
	hlslOut, err := hlsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("hlsl.CompilePipeline: %v", err)
	}
	vs := hlslOut.VertexSource
	for _, want := range []string{
		"float4x3 M0;",
		"float3x4 M1;",
		"float3x2 M2;",
		"float4x4 M3;",
		"float4x3 __load_B0_",
		"return transpose(float3x4(",
		"float3x4 __load_B0_",
		"return transpose(float4x3(",
		"float3x2 __load_B0_",
		"return transpose(float2x3(",
		"transpose(float3x4(float4(1.0, 2.0, 3.0, 4.0)",
		"transpose(float4x3(float3(1.0, 0.0, 0.0)",
		"transpose(float2x3(float3(1.0, 2.0, 3.0)",
		"transpose(l2)[2]",
		"transpose((l1).M1)[3]",
		"transpose((l1).M3)[3]",
		"transpose(l3)[",
		"mul(l2, float3(1.0, 2.0, 3.0))",
		"mul(l3, float4(1.0, 2.0, 3.0, 1.0))",
		"mul(l4, float2(1.0, 1.0))",
		"float3 __col = float3(7.0, 8.0, 9.0);",
		"(l4)[0][1] = __col.x;",
		"(l4)[1][1] = __col.y;",
		"(l4)[2][1] = __col.z;",
		"(l4)[2][0] = 10.0;",
		"(l4)[1][0] = 11.0;",
	} {
		if !strings.Contains(vs, want) {
			t.Errorf("HLSL VS missing %q:\n%s", want, vs)
		}
	}
	if strings.Contains(vs, "transpose(l4)[1] =") {
		t.Errorf("HLSL VS assigned to rvalue transpose(...):\n%s", vs)
	}

	// GLSL 4.30 Core
	glslOut, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430)
	if err != nil {
		t.Fatalf("glsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"mat3x4(", "mat4x3(", "mat2x3(", "(l2)[2]", "((l1).M3)[3]"} {
		if !strings.Contains(glslOut.VertexSource, want) {
			t.Errorf("GLSL VS missing %q:\n%s", want, glslOut.VertexSource)
		}
	}

	// MSL
	mslOut, err := msl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("msl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"float3x4(", "float4x3(", "float2x3(", "(l2)[2]", "((l1).M3)[3]"} {
		if !strings.Contains(mslOut.Source, want) {
			t.Errorf("MSL missing %q:\n%s", want, mslOut.Source)
		}
	}

	// WGSL round-trip
	wgslOut, err := irwgsl.CompilePipeline(prog.IR)
	if err != nil {
		t.Fatalf("irwgsl.CompilePipeline: %v", err)
	}
	for _, want := range []string{"mat3x4<f32>(", "mat4x3<f32>(", "mat2x3<f32>("} {
		if !strings.Contains(wgslOut, want) {
			t.Errorf("WGSL missing %q:\n%s", want, wgslOut)
		}
	}
	if _, err := wgsl.CompilePipeline(wgslOut); err != nil {
		t.Errorf("emitted WGSL rectangular matrices failed round-trip: %v\n%s", err, wgslOut)
	}
}

func TestUniformMatCx2RejectedAndStorageAccepted(t *testing.T) {
	rejectCases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "struct with mat2x2",
			src: `
struct U { m: mat2x2<f32>, v: vec4<f32> }
@group(0) @binding(0) var<uniform> u: U;
@fragment fn fs() -> @location(0) vec4<f32> { return u.v + vec4<f32>(u.m * vec2<f32>(1.0, 2.0), 0.0, 1.0); }
`,
			want: "mat2x2<f32>",
		},
		{
			name: "struct with mat3x2",
			src: `
struct U { m: mat3x2<f32>, v: vec4<f32> }
@group(0) @binding(0) var<uniform> u: U;
@fragment fn fs() -> @location(0) vec4<f32> { return u.v + vec4<f32>(u.m * vec3<f32>(1.0, 2.0, 3.0), 0.0, 1.0); }
`,
			want: "mat3x2<f32>",
		},
		{
			name: "struct with mat4x2",
			src: `
struct U { m: mat4x2<f32>, v: vec4<f32> }
@group(0) @binding(0) var<uniform> u: U;
@fragment fn fs() -> @location(0) vec4<f32> { return u.v + vec4<f32>(u.m * vec4<f32>(1.0, 2.0, 3.0, 4.0), 0.0, 1.0); }
`,
			want: "mat4x2<f32>",
		},
		{
			name: "top-level uniform mat2x2",
			src: `
@group(0) @binding(0) var<uniform> m: mat2x2<f32>;
@fragment fn fs() -> @location(0) vec4<f32> { return vec4<f32>(m * vec2<f32>(1.0, 2.0), 0.0, 1.0); }
`,
			want: "mat2x2<f32>",
		},
	}
	for _, tc := range rejectCases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := wgsl.CompilePipeline(tc.src)
			if err == nil {
				t.Fatalf("expected uniform matCx2 error containing %q, got nil", tc.want)
			}
			for _, sub := range []string{tc.want, "std140", "cbuffer"} {
				if !strings.Contains(err.Error(), sub) {
					t.Errorf("error = %q, want substring %q", err.Error(), sub)
				}
			}
		})
	}

	// mat2x2/mat3x2/mat4x2 remain valid in storage buffers and locals.
	const storageSrc = `
struct S {
	m22: mat2x2<f32>,
	m32: mat3x2<f32>,
	m42: mat4x2<f32>,
	v: vec4<f32>,
}
@group(0) @binding(0) var<storage, read> buf: S;
@vertex fn vs() -> @builtin(position) vec4<f32> {
	let a = buf.m22 * vec2<f32>(1.0, 2.0);
	let b = buf.m32 * vec3<f32>(1.0, 2.0, 3.0);
	let c = buf.m42 * vec4<f32>(1.0, 2.0, 3.0, 4.0);
	return vec4<f32>(a + b + c, buf.v.zw);
}
`
	prog, err := wgsl.CompilePipeline(storageSrc)
	if err != nil {
		t.Fatalf("storage matCx2 should compile: %v", err)
	}
	if _, err := hlsl.CompilePipeline(prog.IR); err != nil {
		t.Fatalf("hlsl.CompilePipeline storage matCx2: %v", err)
	}
	if _, err := glsl.CompilePipeline(prog.IR, glsl.GLSLVersion430); err != nil {
		t.Fatalf("glsl.CompilePipeline storage matCx2: %v", err)
	}
	if _, err := msl.CompilePipeline(prog.IR); err != nil {
		t.Fatalf("msl.CompilePipeline storage matCx2: %v", err)
	}
	if _, err := irwgsl.CompilePipeline(prog.IR); err != nil {
		t.Fatalf("irwgsl.CompilePipeline storage matCx2: %v", err)
	}
}
