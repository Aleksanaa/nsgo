package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

func TestCompileShaderCommand(t *testing.T) {
	dir := t.TempDir()
	kagePath := filepath.Join(dir, "tint.kage")
	kageSrc := `package main

var Tint vec4

func Fragment(dst vec4, pos vec2) vec4 {
	return Tint
}
`
	if err := os.WriteFile(kagePath, []byte(kageSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	wgslViewPath := filepath.Join(dir, "pulse.wgsl")
	wgslViewSrc := `struct Uniforms { strength: f32 }
fn shade(uv: vec2f) -> vec4f {
	return vec4f(uv, sin(nsh.time) * uniforms.strength, 1.0);
}
`
	if err := os.WriteFile(wgslViewPath, []byte(wgslViewSrc), 0o644); err != nil {
		t.Fatal(err)
	}
	wgslPipePath := filepath.Join(dir, "mesh.wgsl")
	wgslPipeSrc := `struct VSOut {
	@builtin(position) pos: vec4<f32>,
}

@vertex
fn vs_main(@location(0) pos: vec3<f32>) -> VSOut {
	var out: VSOut;
	out.pos = vec4<f32>(pos, 1.0);
	return out;
}

@fragment
fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	return vec4<f32>(1.0, 0.0, 0.0, 1.0);
}

@fragment
fn fs_alt(in: VSOut) -> @location(0) vec4<f32> {
	return vec4<f32>(0.0, 1.0, 0.0, 1.0);
}
`
	if err := os.WriteFile(wgslPipePath, []byte(wgslPipeSrc), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := compileShaderCommand("auto", "", []string{kagePath, wgslViewPath, wgslPipePath}); err != nil {
		t.Fatalf("compileShaderCommand: %v", err)
	}

	kageIR, err := os.ReadFile(filepath.Join(dir, "tint.nsgoir"))
	if err != nil {
		t.Fatal(err)
	}
	kageDecoded, err := shaderir.UnmarshalShader(kageIR)
	if err != nil {
		t.Fatalf("UnmarshalShader(kage): %v", err)
	}
	if kageDecoded.Kind != shaderir.KindFragmentKage {
		t.Fatalf("kage kind = %d, want KindFragmentKage", kageDecoded.Kind)
	}

	viewIR, err := os.ReadFile(filepath.Join(dir, "pulse.nsgoir"))
	if err != nil {
		t.Fatal(err)
	}
	viewDecoded, err := shaderir.UnmarshalShader(viewIR)
	if err != nil {
		t.Fatalf("UnmarshalShader(wgsl view): %v", err)
	}
	if viewDecoded.Kind != shaderir.KindFragmentWGSL || !viewDecoded.Animated || len(viewDecoded.Uniforms) != 1 {
		t.Fatalf("wgsl view decoded = %+v", viewDecoded)
	}

	pipeIR, err := os.ReadFile(filepath.Join(dir, "mesh.nsgoir"))
	if err != nil {
		t.Fatal(err)
	}
	pipeDecoded, err := shaderir.UnmarshalShader(pipeIR)
	if err != nil {
		t.Fatalf("UnmarshalShader(wgsl pipeline): %v", err)
	}
	if pipeDecoded.Kind != shaderir.KindPipeline || len(pipeDecoded.FragmentEntries) != 2 || len(pipeDecoded.Variants) == 0 {
		t.Fatalf("wgsl pipeline decoded = (kind=%d, entries=%v, variants=%d)", pipeDecoded.Kind, pipeDecoded.FragmentEntries, len(pipeDecoded.Variants))
	}

	// Explicit -o and -kind.
	customOut := filepath.Join(dir, "custom.bin")
	if err := compileShaderCommand("kage", customOut, []string{kagePath}); err != nil {
		t.Fatalf("compileShaderCommand(-o): %v", err)
	}
	if _, err := os.Stat(customOut); err != nil {
		t.Fatalf("missing -o output: %v", err)
	}

	// Error cases.
	if err := compileShaderCommand("auto", "", nil); err == nil {
		t.Error("expected error with no inputs")
	}
	if err := compileShaderCommand("auto", customOut, []string{kagePath, wgslViewPath}); err == nil {
		t.Error("expected error with -o and multiple inputs")
	}
	if err := compileShaderCommand("bogus", "", []string{kagePath}); err == nil {
		t.Error("expected error with unknown -kind")
	}
}
