package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"testing"
)

// shaderApp writes a module standing in for NSGo, with a core that names its own compilers and a gpu package, and an app in it whose main.go is main; it returns the app's project.
func shaderApp(t *testing.T, main string) *project {
	t.Helper()
	dir := t.TempDir()
	files := map[string]string{
		"go.mod":         "module " + nsgoModule + "\n\ngo 1.24\n",
		"core/core.go":   "package core\n\ntype Program struct{}\n\nfunc MustCompileWGSL(string) *Program { return nil }\n\nfunc Transition() *Program { return MustCompileWGSL(\"\") }\n\nfunc Run() {}\n",
		"gpu/gpu.go":     "package gpu\n\nfunc View() {}\n",
		"app/main.go":    main,
		"app/lib/lib.go": "package lib\n\nimport ui \"" + nsgoModule + "/core\"\n\n// Shade compiles a program.\nfunc Shade() { ui.MustCompileWGSL(\"\") }\n",
	}
	for name, body := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return &project{Dir: filepath.Join(dir, "app"), Name: "Shaders", ID: "com.example.shaders", Version: "1.0.0"}
}

// TestShaderUse: a mini game keeps the shader compilers in only when a package it links outside NSGo's core compiles a program, by any name for core, or it links package gpu.
func TestShaderUse(t *testing.T) {
	if _, err := exec.LookPath("go"); err != nil {
		t.Skip("needs the go command")
	}
	t.Setenv("GOFLAGS", "")
	for _, c := range []struct{ name, main, want string }{
		{"core alone", "package main\n\nimport \"" + nsgoModule + "/core\"\n\nfunc main() { core.Run() }\n", ""},
		{"compiles", "package main\n\nimport \"" + nsgoModule + "/core\"\n\nvar p = core.MustCompileWGSL(\"\")\n\nfunc main() { core.Run() }\n", nsgoModule + "/app (core.MustCompileWGSL)"},
		{"a library compiles", "package main\n\nimport \"" + nsgoModule + "/app/lib\"\n\nfunc main() { lib.Shade() }\n", nsgoModule + "/app/lib (core.MustCompileWGSL)"},
		{"gpu", "package main\n\nimport \"" + nsgoModule + "/gpu\"\n\nfunc main() { gpu.View() }\n", "package gpu"},
		{"another core", "package main\n\nimport core \"" + nsgoModule + "/gpu\"\n\nfunc main() { core.View() }\n\nvar MustCompileWGSL = 1\n", "package gpu"},
	} {
		p := shaderApp(t, c.main)
		got, err := shaderUse(t.Context(), p, nil, minigameTags...)
		if err != nil || got != c.want {
			t.Errorf("%s: shaderUse = %q, %v; want %q", c.name, got, err, c.want)
		}
	}
}

func TestCompilesShaderReadsTheCoreImport(t *testing.T) {
	dir := t.TempDir()
	for src, want := range map[string]string{
		"package a\n\nimport \"" + nsgoModule + "/core\"\n\nfunc f() { core.CompileShader(nil) }\n":       "core.CompileShader",
		"package a\n\nimport c \"" + nsgoModule + "/core\"\n\nvar _ = c.MustCompileShader\n":              "core.MustCompileShader",
		"package a\n\nimport \"example.com/core\"\n\nfunc f() { core.CompileWGSL(\"\") }\n":               "",
		"package a\n\nimport \"" + nsgoModule + "/core\"\n\nfunc f() { core.Run(); CompileWGSL(\"\") }\n": "",
		"package a\n\nimport _ \"" + nsgoModule + "/core\"\n":                                             "",
		"not Go": "",
	} {
		path := filepath.Join(dir, "a.go")
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := compilesShader(path); got != want {
			t.Errorf("compilesShader(%q) = %q, want %q", src, got, want)
		}
	}
	// The GPU build is the mini game's with the compilers kept.
	if want := slices.DeleteFunc(slices.Clone(minigameTags), func(tag string) bool { return tag == "nsgo_noshader" }); !slices.Equal(minigameGPUTags, want) {
		t.Errorf("minigameGPUTags = %v, want %v", minigameGPUTags, want)
	}
}
