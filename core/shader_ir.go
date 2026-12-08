//go:build !nsgo_noshader

package core

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

func loadShaderIR(data []byte) (*ShaderProgram, error) {
	s, err := shaderir.UnmarshalShader(data)
	if err != nil {
		return nil, err
	}
	switch s.Kind {
	case shaderir.KindFragmentKage:
		return kageProgramFromIR(s.Program), nil
	case shaderir.KindFragmentWGSL:
		return wgslProgramFromIR(s.Program, s.Animated, s.Inputs, s.Uniforms), nil
	default:
		return nil, fmt.Errorf("core: shader IR kind %d is not a fragment shader", s.Kind)
	}
}

func kageProgramFromIR(p *shaderir.Program) *ShaderProgram {
	sp := &ShaderProgram{p: &driver.ShaderProgram{IR: p}, uniforms: map[string]uniformSlot{}, enable: (*Tree).enableShaders}
	lane := 0
	for i, name := range p.UniformNames {
		if name == shaderir.RectSizeUniform || name == shaderir.ScaleUniform || name == shaderir.ImageSizesUniform {
			continue
		}
		t := p.Uniforms[i]
		n := t.DwordCount()
		float1 := t.Main == shaderir.Float
		if t.Main == shaderir.Array {
			t = t.Sub[0]
		}
		sp.uniforms[name] = uniformSlot{lane: lane, n: n, vec3: t.Main == shaderir.Vec3, float1: float1}
		lane += n
	}
	sp.lanes = lane
	return sp
}

func wgslProgramFromIR(ir *shaderir.Program, animated bool, inputs uint8, uniforms []shaderir.FragmentUniform) *ShaderProgram {
	sp := &ShaderProgram{
		p:        &driver.ShaderProgram{IR: ir, WGSL: true},
		uniforms: map[string]uniformSlot{},
		animated: animated,
		pictures: driver.Pictures(inputs),
		enable:   (*Tree).enableShaders,
	}
	lane := driver.ShaderBuiltinLanes
	for _, u := range uniforms {
		sp.uniforms[u.Name] = uniformSlot{lane: lane, n: u.Lanes, vec3: u.Vec3}
		lane += u.Lanes
	}
	sp.lanes = lane
	return sp
}
