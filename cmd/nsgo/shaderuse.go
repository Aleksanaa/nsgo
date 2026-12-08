package main

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// shaderCompilers are core's functions that compile or load a shader program, which the nsgo_noshader builds leave out and an app's package calls to draw one.
var shaderCompilers = []string{"CompileWGSL", "MustCompileWGSL", "CompileShader", "MustCompileShader", "LoadShaderIR", "MustLoadShaderIR"}

// shaderUse names what in the app needs shaders at run time, as a build with extra's tags links it: package gpu, which draws GPU views, or the first package that calls one of core's shaderCompilers; "" when nothing does. NSGo's core and internal packages are left out, as core names its compilers itself for transitions it only plays with shaders.
func shaderUse(ctx context.Context, p *project, env []string, extra ...string) (string, error) {
	tags, err := goTags(ctx, p, env, extra...)
	if err != nil {
		return "", err
	}
	args := append([]string{"list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}\t{{.Dir}}\t{{join .GoFiles \"\\t\"}}{{end}}"}, tagsArgs(tags)...)
	cmd := exec.CommandContext(ctx, "go", append(args, ".")...)
	cmd.Dir = p.Dir
	cmd.Env = append(os.Environ(), env...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("go list: %w\n%s", err, stderr.Bytes())
	}
	const core = nsgoModule + "/core"
	for line := range strings.SplitSeq(string(out), "\n") {
		fields := strings.Split(strings.TrimSpace(line), "\t")
		if len(fields) < 2 {
			continue
		}
		path, dir := fields[0], fields[1]
		switch {
		case path == nsgoModule+"/gpu":
			return "package gpu", nil
		case path == core || strings.HasPrefix(path, nsgoModule+"/internal/"):
			continue
		}
		for _, name := range fields[2:] {
			if call := compilesShader(filepath.Join(dir, name)); call != "" {
				return fmt.Sprintf("%s (%s)", path, call), nil
			}
		}
	}
	return "", nil
}

// compilesShader returns the first call of core's shaderCompilers in the Go file at path, as core.Name, or "" for none or a file that does not parse.
func compilesShader(path string) string {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
	if err != nil {
		return ""
	}
	name := ""
	for _, imp := range f.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil && p == nsgoModule+"/core" {
			name = "core"
			if imp.Name != nil {
				name = imp.Name.Name
			}
		}
	}
	if name == "" || name == "_" {
		return ""
	}
	if f, err = parser.ParseFile(fset, path, nil, parser.SkipObjectResolution); err != nil {
		return ""
	}
	found := ""
	ast.Inspect(f, func(n ast.Node) bool {
		if found != "" {
			return false
		}
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == name && slices.Contains(shaderCompilers, sel.Sel.Name) {
				found = "core." + sel.Sel.Name
			}
		}
		return true
	})
	return found
}

// fileCallsKageCompiler reports whether Go source data references runtime Kage
// compilation (core.CompileShader, core.MustCompileShader, or gpu.CompileKage),
// distinguishing core.CompileShader from gpu.CompileShader (which compiles WGSL).
func fileCallsKageCompiler(data []byte, importsCore, importsGPU bool) bool {
	if bytes.Contains(data, []byte("MustCompileShader")) || bytes.Contains(data, []byte("CompileKage")) {
		return true
	}
	if !importsCore || !bytes.Contains(data, []byte("CompileShader")) {
		return false
	}
	if !importsGPU {
		return true
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "", data, parser.SkipObjectResolution)
	if err != nil {
		return true
	}
	coreName := ""
	for _, imp := range f.Imports {
		if p, err := strconv.Unquote(imp.Path.Value); err == nil && p == nsgoModule+"/core" {
			coreName = "core"
			if imp.Name != nil {
				coreName = imp.Name.Name
			}
		}
	}
	if coreName == "" || coreName == "_" {
		return false
	}
	if coreName == "." {
		return true
	}
	found := false
	ast.Inspect(f, func(n ast.Node) bool {
		if found {
			return false
		}
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if x, ok := sel.X.(*ast.Ident); ok && x.Name == coreName && sel.Sel.Name == "CompileShader" {
				found = true
			}
		}
		return true
	})
	return found
}
