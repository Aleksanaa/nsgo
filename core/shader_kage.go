//go:build !nsgo_noshader && !nsgo_nokage

package core

import "github.com/nsgo-dev/nsgo/internal/shader"

func compileFragment(src string) (*ShaderProgram, error) {
	p, err := shader.CompileFragment([]byte(src))
	if err != nil {
		return nil, err
	}
	return kageProgramFromIR(p), nil
}
