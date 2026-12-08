//go:build !nsgo_noshader && nsgo_nokage

package core

import (
	"errors"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

func TestNoKageDisablesSourceKageKeepsIRAndWGSL(t *testing.T) {
	if p, err := CompileShader("package main\nfunc Fragment(dst vec4) vec4 { return vec4(1) }\n"); p != nil || ErrorCode(err) != CodeUnavailable || !errors.Is(err, errors.ErrUnsupported) {
		t.Fatalf("CompileShader = (%v, %v) code=%q, want nil + CodeUnavailable wrapping ErrUnsupported", p, err, ErrorCode(err))
	}
	if p, err := CompileWGSL("fn shade(uv: vec2f) -> vec4f { return vec4f(1.0); }"); err != nil || p == nil {
		t.Fatalf("CompileWGSL in nsgo_nokage = (%v, %v), want compiled program", p, err)
	}
	raw, err := shaderir.MarshalShader(&shaderir.CompiledShader{
		Kind: shaderir.KindFragmentKage,
		Program: &shaderir.Program{
			UniformNames: []string{shaderir.RectSizeUniform, shaderir.ScaleUniform, "Time"},
			Uniforms:     []shaderir.Type{{Main: shaderir.Vec2}, {Main: shaderir.Float}, {Main: shaderir.Float}},
			FragmentFunc: shaderir.FragmentFunc{Block: &shaderir.Block{}},
		},
	})
	if err != nil {
		t.Fatalf("MarshalShader: %v", err)
	}
	p, err := LoadShaderIR(raw)
	if err != nil || p == nil {
		t.Fatalf("LoadShaderIR in nsgo_nokage = (%v, %v), want loaded program", p, err)
	}
	if lane, n, ok := p.UniformLanes("Time"); !ok || lane != 0 || n != 1 {
		t.Fatalf("UniformLanes(Time) = (%d, %d, %v), want (0, 1, true)", lane, n, ok)
	}
}
