//go:build !nsgo_noshader && !nsgo_nokage

package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shader"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

func TestLoadShaderIRKage(t *testing.T) {
	src := `package main

var Time float
var Tint vec3
var Progress float

func Fragment(dst vec4, pos vec2) vec4 {
	c := image0At(dst.xy)
	return vec4(Tint*sin(Time+Progress), 1) * c
}
`
	compiled, err := CompileShader(src)
	if err != nil {
		t.Fatalf("CompileShader: %v", err)
	}
	ir, err := shader.CompileFragment([]byte(src))
	if err != nil {
		t.Fatalf("shader.CompileFragment: %v", err)
	}
	raw, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:    shaderir.KindFragmentKage,
		Program: ir,
	})
	if err != nil {
		t.Fatalf("MarshalShader: %v", err)
	}
	loaded := MustLoadShaderIR(raw)
	if loaded.lanes != compiled.lanes {
		t.Fatalf("lanes = %d, want %d", loaded.lanes, compiled.lanes)
	}
	for _, name := range []string{"Time", "Tint", "Progress"} {
		wLane, wN, wOK := compiled.UniformLanes(name)
		gLane, gN, gOK := loaded.UniformLanes(name)
		if gLane != wLane || gN != wN || gOK != wOK {
			t.Errorf("UniformLanes(%q) = (%d,%d,%v), want (%d,%d,%v)", name, gLane, gN, gOK, wLane, wN, wOK)
		}
	}
	if loaded.uniforms["Tint"] != compiled.uniforms["Tint"] || loaded.uniforms["Progress"] != compiled.uniforms["Progress"] {
		t.Fatalf("uniform slots differ: got %+v, want %+v", loaded.uniforms, compiled.uniforms)
	}
	// Verify Kage effect/transition metadata behaves identically on the loaded program.
	d := loaded.values(Uniforms{"Time": 1.5, "Tint": RGB(0x336699)}, nil)
	loaded.builtins(d, driver.ShaderEffect, nil, Constant(0.5), true, 4)
	if d.Pictures != driver.PictureContent {
		t.Errorf("Pictures = %v, want PictureContent", d.Pictures)
	}
	progLane, _, _ := loaded.UniformLanes("Progress")
	if d.Lanes[progLane] != 0.5 {
		t.Errorf("Progress lane = %v, want 0.5", d.Lanes[progLane])
	}
}

func TestLoadShaderIRWGSL(t *testing.T) {
	src := `struct Uniforms {
	tint: vec3f,
	strength: f32,
}

fn shade(uv: vec2f) -> vec4f {
	let c = sample_content(uv);
	let pulse = 0.5 + 0.5 * sin(nsh.time);
	return vec4f(c.rgb * uniforms.tint * uniforms.strength * pulse, c.a);
}
`
	compiled, err := CompileWGSL(src)
	if err != nil {
		t.Fatalf("CompileWGSL: %v", err)
	}
	c, err := wgsl.Compile(src)
	if err != nil {
		t.Fatalf("wgsl.Compile: %v", err)
	}
	uniforms := make([]shaderir.FragmentUniform, len(c.Uniforms))
	for i, u := range c.Uniforms {
		uniforms[i] = shaderir.FragmentUniform{Name: u.Name, Lanes: u.Lanes, Vec3: u.Vec3}
	}
	raw, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:     shaderir.KindFragmentWGSL,
		Program:  c.IR,
		Animated: c.Animated,
		Inputs:   uint8(c.Inputs),
		Uniforms: uniforms,
	})
	if err != nil {
		t.Fatalf("MarshalShader: %v", err)
	}
	loaded := MustLoadShaderIR(raw)
	if !loaded.p.WGSL || loaded.animated != compiled.animated || loaded.pictures != compiled.pictures || loaded.lanes != compiled.lanes {
		t.Fatalf("loaded metadata mismatch: got (wgsl=%v anim=%v pic=%v lanes=%d), want (wgsl=%v anim=%v pic=%v lanes=%d)",
			loaded.p.WGSL, loaded.animated, loaded.pictures, loaded.lanes,
			compiled.p.WGSL, compiled.animated, compiled.pictures, compiled.lanes)
	}
	for _, name := range []string{"tint", "strength"} {
		wLane, wN, wOK := compiled.UniformLanes(name)
		gLane, gN, gOK := loaded.UniformLanes(name)
		if gLane != wLane || gN != wN || gOK != wOK {
			t.Errorf("UniformLanes(%q) = (%d,%d,%v), want (%d,%d,%v)", name, gLane, gN, gOK, wLane, wN, wOK)
		}
	}
}

func TestLoadShaderIRRejectsInvalidAndPipeline(t *testing.T) {
	if _, err := LoadShaderIR([]byte("not-ir")); err == nil {
		t.Fatal("expected error for invalid IR")
	}
	pipeRaw, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind:    shaderir.KindPipeline,
		Program: &shaderir.Program{},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := LoadShaderIR(pipeRaw); err == nil {
		t.Fatal("expected error loading a GPU pipeline IR with core.LoadShaderIR")
	}
}
