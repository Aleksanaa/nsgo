package shaderir_test

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

func TestMergeStagesSeparateModules(t *testing.T) {
	vsProg, err := wgsl.CompilePipeline(`
struct VSUniform {
	offset: vec2<f32>,
}
@group(0) @binding(0) var<uniform> u_vs: VSUniform;
var<private> p_vs: f32 = 0.25;

fn f_vs(p: vec2<f32>) -> vec2<f32> {
	p_vs = p_vs + 0.0;
	return p + u_vs.offset;
}

struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
	@location(1) tint: vec4<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec2<f32>, @location(1) uv: vec2<f32>) -> VSOut {
	var out: VSOut;
	let shifted = f_vs(pos);
	out.pos = vec4<f32>(shifted, 0.0, 1.0);
	out.uv = uv;
	out.tint = vec4<f32>(p_vs, 1.0, 1.0, 1.0);
	return out;
}
`)
	if err != nil {
		t.Fatalf("compile vs: %v", err)
	}

	fsProg, err := wgsl.CompilePipeline(`
@group(0) @binding(1) var tex: texture_2d<f32>;
@group(0) @binding(2) var samp: sampler;
var<private> p_fs: f32 = 0.5;

fn f_fs(uv: vec2<f32>) -> vec4<f32> {
	let c = textureSample(tex, samp, uv);
	return vec4<f32>(c.rgb * p_fs, c.a);
}

struct FSIn {
	@location(1) tint: vec4<f32>,
	@location(0) uv: vec2<f32>,
}

@fragment
fn fs_main(in: FSIn) -> @location(0) vec4<f32> {
	return f_fs(in.uv) * in.tint;
}
`)
	if err != nil {
		t.Fatalf("compile fs: %v", err)
	}

	vsOrigBindings := len(vsProg.IR.Bindings)
	fsOrigBindings := len(fsProg.IR.Bindings)
	vsOrigFuncs := len(vsProg.IR.Funcs)
	fsOrigFuncs := len(fsProg.IR.Funcs)

	merged := shaderir.MergeStages(vsProg.IR, fsProg.IR)

	// Inputs must not be mutated.
	if len(vsProg.IR.Bindings) != vsOrigBindings || len(fsProg.IR.Bindings) != fsOrigBindings {
		t.Fatalf("MergeStages mutated input Bindings lengths")
	}
	if len(vsProg.IR.Funcs) != vsOrigFuncs || len(fsProg.IR.Funcs) != fsOrigFuncs {
		t.Fatalf("MergeStages mutated input Funcs lengths")
	}

	// Merged bindings must contain UBO (0,0), texture (0,1), and sampler (0,2).
	if len(merged.Bindings) != 3 {
		t.Fatalf("len(merged.Bindings) = %d, want 3", len(merged.Bindings))
	}
	if merged.Bindings[0].Binding != 0 || merged.Bindings[1].Binding != 1 || merged.Bindings[2].Binding != 2 {
		t.Fatalf("unexpected merged bindings: %+v", merged.Bindings)
	}

	// Merged privates must contain both stages' privates (2 total).
	if len(merged.Privates) != 2 {
		t.Fatalf("len(merged.Privates) = %d, want 2", len(merged.Privates))
	}

	// All helper function indices must be unique and include both stages' helpers + initPrivs.
	if len(merged.Funcs) != vsOrigFuncs+fsOrigFuncs {
		t.Fatalf("len(merged.Funcs) = %d, want %d", len(merged.Funcs), vsOrigFuncs+fsOrigFuncs)
	}
	seenFn := map[int]bool{}
	for _, fn := range merged.Funcs {
		if seenFn[fn.Index] {
			t.Fatalf("duplicate helper function index %d in merged program", fn.Index)
		}
		seenFn[fn.Index] = true
	}

	// Verify fragment helpers reference remapped binding indices (1 and 2, not 0 and 1)
	// and remapped private index (1, not 0).
	var foundFSBinding1, foundFSBinding2, foundFSPriv1 bool
	var walkExpr func(e shaderir.Expr)
	walkExpr = func(e shaderir.Expr) {
		switch e.Type {
		case shaderir.BindingVariable:
			if e.Index == 1 {
				foundFSBinding1 = true
			}
			if e.Index == 2 {
				foundFSBinding2 = true
			}
		case shaderir.PrivateVariable:
			if e.Index == 1 {
				foundFSPriv1 = true
			}
		}
		for _, sub := range e.Exprs {
			walkExpr(sub)
		}
	}
	var walkBlock func(b *shaderir.Block)
	walkBlock = func(b *shaderir.Block) {
		if b == nil {
			return
		}
		for _, s := range b.Stmts {
			for _, e := range s.Exprs {
				walkExpr(e)
			}
			for _, sub := range s.Blocks {
				walkBlock(sub)
			}
		}
	}
	for _, fn := range merged.Funcs[vsOrigFuncs:] {
		walkBlock(fn.Block)
	}
	walkBlock(merged.FragmentFunc.Block)

	if !foundFSBinding1 || !foundFSBinding2 || !foundFSPriv1 {
		t.Fatalf("fragment remapping missing expected indices: b1=%v b2=%v p1=%v", foundFSBinding1, foundFSBinding2, foundFSPriv1)
	}

	// Varyings must preserve VS's order (@location(0) at 0, @location(1) at 1)
	// and remap FS's reversed struct fields accordingly.
	if len(merged.Varyings) != 2 || merged.VaryingMeta[0].Location != 0 || merged.VaryingMeta[1].Location != 1 {
		t.Fatalf("unexpected merged varyings: %+v meta=%+v", merged.Varyings, merged.VaryingMeta)
	}
}

func TestMergeStagesDeduplicatesSharedBinding(t *testing.T) {
	vsProg, err := wgsl.CompilePipeline(`
struct U { scale: f32 }
@group(0) @binding(0) var<uniform> u: U;
@vertex fn vs_main(@location(0) p: vec2<f32>) -> @builtin(position) vec4<f32> {
	return vec4<f32>(p * u.scale, 0.0, 1.0);
}
`)
	if err != nil {
		t.Fatalf("compile vs: %v", err)
	}
	fsProg, err := wgsl.CompilePipeline(`
struct U { scale: f32 }
@group(0) @binding(0) var<uniform> u: U;
@fragment fn fs_main() -> @location(0) vec4<f32> {
	return vec4<f32>(u.scale, 0.0, 0.0, 1.0);
}
`)
	if err != nil {
		t.Fatalf("compile fs: %v", err)
	}
	merged := shaderir.MergeStages(vsProg.IR, fsProg.IR)
	if len(merged.Bindings) != 1 {
		t.Fatalf("len(merged.Bindings) = %d, want 1 (shared binding deduplicated)", len(merged.Bindings))
	}
}
