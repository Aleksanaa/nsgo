//go:build !nsgo_noshader && nsgo_nokage

package core

var errKageCompileUnsupported = Unavailable("core: runtime Kage shader compilation is disabled in this build; precompile with nsgo shader and load with core.LoadShaderIR")

func compileFragment(string) (*ShaderProgram, error) { return nil, errKageCompileUnsupported }
