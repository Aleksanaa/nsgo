package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/nsgo-dev/nsgo/internal/shader"
	"github.com/nsgo-dev/nsgo/internal/shader/wgsl"
	"github.com/nsgo-dev/nsgo/internal/shaderir"
)

func compileShaderCommand(kind, outPath string, inputs []string) error {
	if len(inputs) == 0 {
		return errors.New("shader: give at least one input file (.kage or .wgsl)")
	}
	if outPath != "" && len(inputs) != 1 {
		return errors.New("shader: -o takes a single input file")
	}
	switch kind {
	case "", "auto", "kage", "wgsl", "gpu-wgsl", "gpu-kage":
	default:
		return fmt.Errorf("shader: unknown -kind %q (use auto, kage, wgsl, gpu-wgsl, or gpu-kage)", kind)
	}
	for _, in := range inputs {
		src, err := os.ReadFile(in)
		if err != nil {
			return fmt.Errorf("shader: %w", err)
		}
		resolved := kind
		if resolved == "" || resolved == "auto" {
			resolved, err = inferShaderKind(in, src)
			if err != nil {
				return err
			}
		}
		data, err := compileShaderSource(resolved, src)
		if err != nil {
			return fmt.Errorf("shader: %s: %w", in, err)
		}
		dst := outPath
		if dst == "" {
			ext := filepath.Ext(in)
			dst = strings.TrimSuffix(in, ext) + ".nsgoir"
		}
		if err := os.WriteFile(dst, data, 0o644); err != nil {
			return fmt.Errorf("shader: write %s: %w", dst, err)
		}
	}
	return nil
}

func inferShaderKind(path string, src []byte) (string, error) {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".kage":
		return "kage", nil
	case ".wgsl":
		if bytes.Contains(src, []byte("@vertex")) || bytes.Contains(src, []byte("@fragment")) || bytes.Contains(src, []byte("@compute")) {
			return "gpu-wgsl", nil
		}
		return "wgsl", nil
	default:
		return "", fmt.Errorf("shader: %s: cannot infer shader kind from extension (pass -kind kage|wgsl|gpu-wgsl|gpu-kage)", path)
	}
}

func compileShaderSource(kind string, src []byte) ([]byte, error) {
	switch kind {
	case "kage", "gpu-kage":
		prog, err := shader.CompileFragment(src)
		if err != nil {
			return nil, err
		}
		return shaderir.MarshalShader(&shaderir.CompiledShader{
			Kind:    shaderir.KindFragmentKage,
			Program: prog,
		})
	case "wgsl":
		c, err := wgsl.Compile(string(src))
		if err != nil {
			return nil, err
		}
		uniforms := make([]shaderir.FragmentUniform, len(c.Uniforms))
		for i, u := range c.Uniforms {
			uniforms[i] = shaderir.FragmentUniform{Name: u.Name, Lanes: u.Lanes, Vec3: u.Vec3}
		}
		return shaderir.MarshalShader(&shaderir.CompiledShader{
			Kind:     shaderir.KindFragmentWGSL,
			Program:  c.IR,
			Animated: c.Animated,
			Inputs:   uint8(c.Inputs),
			Uniforms: uniforms,
		})
	case "gpu-wgsl":
		p, err := wgsl.CompilePipeline(string(src))
		if err != nil {
			return nil, err
		}
		cs := &shaderir.CompiledShader{
			Kind:            shaderir.KindPipeline,
			Program:         p.IR,
			VertexEntries:   p.VertexEntries,
			FragmentEntries: p.FragmentEntries,
			ComputeEntries:  p.ComputeEntries,
		}
		if p.SelectEntries != nil {
			cs.Variants = collectPipelineVariants(p)
		}
		return shaderir.MarshalShader(cs)
	default:
		return nil, fmt.Errorf("unknown kind %q", kind)
	}
}

func collectPipelineVariants(p *wgsl.PipelineProgram) []shaderir.PipelineVariant {
	type key struct{ v, f, c string }
	seen := map[key]bool{
		{p.IR.VertexEntry, p.IR.FragmentEntry, p.IR.ComputeEntry}: true,
	}
	var out []shaderir.PipelineVariant
	add := func(v, f, c string) {
		k := key{v, f, c}
		if seen[k] {
			return
		}
		seen[k] = true
		prog, err := p.SelectEntries(v, f, c)
		if err != nil || prog == nil {
			return
		}
		out = append(out, shaderir.PipelineVariant{
			Vertex:   v,
			Fragment: f,
			Compute:  c,
			Program:  prog,
		})
	}
	vEntries := slices.Clone(p.VertexEntries)
	fEntries := slices.Clone(p.FragmentEntries)
	if len(vEntries) > 0 && len(fEntries) > 0 {
		for _, v := range vEntries {
			add(v, "", "")
			for _, f := range fEntries {
				add(v, f, "")
			}
		}
		for _, f := range fEntries {
			add("", f, "")
		}
	} else if len(vEntries) > 1 {
		for _, v := range vEntries {
			add(v, "", "")
		}
	} else if len(fEntries) > 1 {
		for _, f := range fEntries {
			add("", f, "")
		}
	}
	for _, c := range p.ComputeEntries {
		if c != p.IR.ComputeEntry {
			add("", "", c)
		}
	}
	return out
}
