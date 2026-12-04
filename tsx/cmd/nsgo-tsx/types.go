package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo/project"
	"github.com/nsgo-dev/nsgo/toolplugin"
)

// tsgo is TypeScript 7's compiler, built from its Go sources and cached by Go, so checking needs only Go.
const tsgo = "github.com/microsoft/typescript-go/cmd/tsgo@v0.0.0-20260820064610-89d5d5b2849a"

// check answers the Check hook: it writes the app's types and type-checks its TSX against them. An app without a tsconfig.json has no TSX to check, so no types are written.
func check(ctx context.Context, req *toolplugin.Request) (*toolplugin.Response, error) {
	if !hasTSConfig(req.Dir) {
		return &toolplugin.Response{Notes: []string{"no tsconfig.json: nothing to type-check (a TSX app's extends .nsgo/tsconfig.json)"}}, nil
	}
	if err := writeTypes(ctx, req); err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, "go", "run", tsgo, "-p", filepath.Join(req.Dir, "tsconfig.json"), "--pretty", "false")
	cmd.Dir = req.Dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("type-checking failed\n%s", strings.TrimSpace(string(out)))
	}
	return nil, nil
}

// built answers the Built hook: editors read the TSX's types from .nsgo/types, and a Go build may have registered new ones.
func built(ctx context.Context, req *toolplugin.Request) (*toolplugin.Response, error) {
	if !hasTSConfig(req.Dir) {
		return nil, nil
	}
	return nil, writeTypes(ctx, req)
}

// hasTSConfig reports whether the app in dir has a tsconfig.json, as a TSX app's does, extending .nsgo/tsconfig.json.
func hasTSConfig(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, "tsconfig.json"))
	return err == nil
}

// typesInit is the file the plugin adds to the app's main package, through go's -overlay, to write the declarations of the modules its TSX imports: run last of the package's init functions, after every tsx.Register, it writes them, with the names token() reads from the app's theme file (nsgo.yaml's theme) over the default theme's, and ends the program before main, so the plugin links no tsx.
const typesInit = `package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/tsx"
)

func init() {
	dir := os.Getenv("NSGO_TYPES")
	if dir == "" {
		return
	}
	write := func() error {
		if err := tsx.WriteDeclarations(dir); err != nil {
			return err
		}
		file := os.Getenv("NSGO_THEME")
		if file == "" {
			return nil
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("nsgo.yaml: theme: %w", err)
		}
		theme, err := core.ParseTheme(data)
		if err != nil {
			return fmt.Errorf("nsgo.yaml: theme: %w", err)
		}
		return os.WriteFile(filepath.Join(dir, "types", "nsgo", "tokens.d.ts"), []byte(tsx.TokenDeclarations(theme)), 0o644)
	}
	if err := write(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}
`

// tsxModules are the packages registering every TSX module NSGo gives, which a directory of TSX alone is checked against: a host decides which its packages may import.
var tsxModules = []string{"diff", "editor", "richeditor", "terminal", "textview", "ui", "ui/chat", "ui/richeditor"}

// writeTypes writes the declarations of the modules the app's TSX can import to .nsgo/types, running its main package with typesInit. It first checks that go sees typesInit in the package, so the app itself never runs.
func writeTypes(ctx context.Context, req *toolplugin.Request) error {
	if err := os.MkdirAll(req.Cache, 0o755); err != nil {
		return err
	}
	if files, _ := filepath.Glob(filepath.Join(req.Dir, "*.go")); len(files) == 0 {
		return writeModuleTypes(ctx, req)
	}
	file := filepath.Join(req.Cache, "tsx-types.go")
	if err := writeFile(file, []byte(typesInit)); err != nil {
		return err
	}
	ov, err := overlay(req, map[string]string{"zz_nsgo_tsx_types.go": file})
	if err != nil {
		return err
	}
	list := func() (string, error) {
		args := append([]string{"list", "-overlay", ov}, tagsArgs(req.Tags)...)
		return goOutput(ctx, req.Dir, nil, append(args, "-f", "{{.Name}} {{.GoFiles}}", ".")...)
	}
	out, err := list()
	// The types import tsx, which go mod tidy, not seeing them, may have left out what it needs.
	if err != nil && lacksModule(err.Error()) {
		if _, err := goOutput(ctx, req.Dir, nil, "mod", "tidy"); err != nil {
			return err
		}
		out, err = list()
	}
	if err != nil {
		return err
	}
	if name, files, _ := strings.Cut(strings.TrimSpace(out), " "); name != "main" || !strings.Contains(files, "zz_nsgo_tsx_types.go") {
		return fmt.Errorf("cannot write types: %s is not a main package go adds zz_nsgo_tsx_types.go to (%s)", req.Dir, out)
	}
	return runTypes(ctx, req, "-overlay", ov, ".")
}

// writeModuleTypes writes the types of every module NSGo gives, for a directory of TSX alone, from a main package of typesInit the plugin makes in .nsgo.
func writeModuleTypes(ctx context.Context, req *toolplugin.Request) error {
	var imports strings.Builder
	for _, m := range tsxModules {
		imports.WriteString("\t_ \"" + tsxPath + "/" + m + "\"\n")
	}
	src := strings.Replace(typesInit, "import (\n", "import (\n"+imports.String(), 1) + "\nfunc main() {}\n"
	dir := filepath.Join(req.Cache, "typesmain")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := writeFile(filepath.Join(dir, "main.go"), []byte(src)); err != nil {
		return err
	}
	rel, err := filepath.Rel(req.Dir, dir)
	if err != nil {
		return err
	}
	return runTypes(ctx, req, "./"+filepath.ToSlash(rel))
}

// runTypes builds the package of buildArgs with typesInit and runs it.
func runTypes(ctx context.Context, req *toolplugin.Request, buildArgs ...string) error {
	bin := filepath.Join(req.Cache, "nsgo-types")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	args := append(append([]string{"build"}, tagsArgs(req.Tags)...), "-o", bin)
	if _, err := goOutput(ctx, req.Dir, nil, append(args, buildArgs...)...); err != nil {
		return err
	}
	// typesInit ends the program before main; the timeout guards the machine should it not.
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin)
	cmd.Dir = req.Dir
	cmd.Env = append(os.Environ(), "NSGO_TYPES="+req.Cache)
	if cfg, err := project.Load(req.Dir); err == nil && cfg.Theme != "" {
		cmd.Env = append(cmd.Env, "NSGO_THEME="+cfg.Resolve(cfg.Theme))
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("writing types failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// overlay writes go's -overlay file adding files, by name, to the package in req.Dir. go names the package's files by its directory as $PWD spells it or by its real path (macOS's /tmp is /private/tmp), so the overlay names both.
func overlay(req *toolplugin.Request, files map[string]string) (string, error) {
	real, err := filepath.EvalSymlinks(req.Dir)
	if err != nil {
		return "", err
	}
	replace := map[string]string{}
	for name, src := range files {
		replace[filepath.Join(req.Dir, name)] = src
		replace[filepath.Join(real, name)] = src
	}
	data, err := json.Marshal(map[string]map[string]string{"Replace": replace})
	if err != nil {
		return "", err
	}
	path := filepath.Join(req.Cache, "tsx-types-overlay.json")
	return path, writeFile(path, data)
}

// writeFile writes data to path through a file beside it, so a check and a dev session of the app never read it half written.
func writeFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+"-*.tmp")
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	if err := errors.Join(err, tmp.Chmod(0o644), tmp.Close()); err != nil {
		os.Remove(tmp.Name())
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// lacksModule reports whether go list's error for a package says the main module's go.mod or go.sum lacks what provides it.
func lacksModule(err string) bool {
	return strings.Contains(err, "missing go.sum entry") || strings.Contains(err, "no required module provides package") ||
		strings.Contains(err, "updates to go.mod needed")
}
