//go:build !nsgo_noshader

package core

import (
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

// builtinLanes are the lanes a WGSL program's built-ins take first.
const builtinLanes = wgsl.BuiltinLanes

// crossfadeSource is the transitions' default program.
const crossfadeSource = wgsl.Crossfade

func compileWGSL(src string) (*ShaderProgram, error) {
	c, err := wgsl.Compile(src)
	if err != nil {
		return nil, err
	}
	uniforms := make([]shaderir.FragmentUniform, len(c.Uniforms))
	for i, u := range c.Uniforms {
		uniforms[i] = shaderir.FragmentUniform{Name: u.Name, Lanes: u.Lanes, Vec3: u.Vec3}
	}
	return wgslProgramFromIR(c.IR, c.Animated, uint8(c.Inputs), uniforms), nil
}
