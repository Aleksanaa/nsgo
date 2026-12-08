//go:build !nsgo_noshader && !nsgo_nokage

package gpu

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shader"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

func TestLoadShaderIRPipelineAndKage(t *testing.T) {
	wgslSrc := `struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) color: vec4<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec3<f32>) -> VSOut {
	var out: VSOut;
	out.pos = vec4<f32>(pos, 1.0);
	out.color = vec4<f32>(1.0, 0.5, 0.25, 1.0);
	return out;
}

@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	return in.color;
}

@fragment
fn fs_alt(in: VSOut) -> @location(0) vec4<f32> {
	return vec4<f32>(0.25, 0.5, 1.0, 1.0);
}
`
	compiled, err := CompileWGSL(wgslSrc)
	if err != nil {
		t.Fatalf("CompileWGSL: %v", err)
	}
	p, err := wgsl.CompilePipeline(wgslSrc)
	if err != nil {
		t.Fatalf("wgsl.CompilePipeline: %v", err)
	}
	altIR, err := p.SelectEntries("vs_main", "fs_alt", "")
	if err != nil {
		t.Fatalf("SelectEntries: %v", err)
	}
	raw, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:            shaderir.KindPipeline,
		Program:         p.IR,
		VertexEntries:   p.VertexEntries,
		FragmentEntries: p.FragmentEntries,
		ComputeEntries:  p.ComputeEntries,
		Variants: []shaderir.PipelineVariant{
			{Vertex: "vs_main", Fragment: "fs_alt", Program: altIR},
		},
	})
	if err != nil {
		t.Fatalf("MarshalShader: %v", err)
	}
	loaded := MustLoadShaderIR(raw)
	if !loaded.HasVertexEntry("vs_main") || !loaded.HasFragmentEntry("fs_main") || !loaded.HasFragmentEntry("fs_alt") {
		t.Fatalf("entry query mismatch on loaded module")
	}
	wantSrc, err := TranslateShaderModule(compiled)
	if err != nil {
		t.Fatalf("TranslateShaderModule(compiled): %v", err)
	}
	gotSrc, err := TranslateShaderModule(loaded)
	if err != nil {
		t.Fatalf("TranslateShaderModule(loaded): %v", err)
	}
	if gotSrc != wantSrc {
		t.Fatalf("translated pipeline sources differ after IR round-trip")
	}

	// Verify alternate entry selection works through renderPipelineIR on the same precompiled module.
	vs, fs, err := renderPipelineIR(
		ShaderStage{Module: loaded, EntryPoint: "vs_main"},
		ShaderStage{Module: loaded, EntryPoint: "fs_alt"},
	)
	if err != nil {
		t.Fatalf("renderPipelineIR(alt): %v", err)
	}
	if vs != fs || fs.FragmentEntry != "fs_alt" {
		t.Fatalf("renderPipelineIR(alt) returned entry %q", fs.FragmentEntry)
	}

	// Kage fragment module via LoadShaderIR.
	kageSrc := `package main
func Fragment(dst vec4, pos vec2) vec4 {
	return vec4(1, 0, 0, 1)
}
`
	kageIR, err := shader.CompileFragment([]byte(kageSrc))
	if err != nil {
		t.Fatalf("CompileFragment: %v", err)
	}
	kageRaw, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:    shaderir.KindFragmentKage,
		Program: kageIR,
	})
	if err != nil {
		t.Fatalf("MarshalShader(kage): %v", err)
	}
	kageMod := MustLoadShaderIR(kageRaw)
	if !kageMod.HasFragmentEntry("Fragment") {
		t.Fatal("loaded Kage module missing Fragment entry")
	}

	// Core WGSL view shader IR must be rejected by gpu.LoadShaderIR.
	viewRaw, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:    shaderir.KindFragmentWGSL,
		Program: &shaderir.Program{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadShaderIR(viewRaw); err == nil {
		t.Fatal("expected error loading KindFragmentWGSL via gpu.LoadShaderIR")
	}
}
