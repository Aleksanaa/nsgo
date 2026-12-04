package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"

	"github.com/nsgo-dev/nsgo/project"
	"github.com/nsgo-dev/nsgo/toolplugin"
	"github.com/nsgo-dev/nsgo/tsx/bundler"
	"github.com/nsgo-dev/nsgo/tsx/websrc"
)

// A TSX app's bundles: the plugin compiles each entry its main package names (compiler.App(src, "App.tsx")) ahead, and its builds add them to the package with a file calling compiler.Bundled, built with the nsgo_bundled tag, which leaves the compiler out.

const (
	tsxPath      = "github.com/nsgo-dev/nsgo/tsx"
	compilerPath = tsxPath + "/compiler"
)

// build answers the Build hook: the app's bundles, compiled ahead, as a file of the main package; a web release's split, as its site's files; and nsgo dev's server and sandbox for the compiler.
func build(ctx context.Context, req *toolplugin.Request, s settings) (*toolplugin.Response, error) {
	if slices.Contains(req.Tags, "nsgominiprogram") {
		// A mini program runs no code it did not ship, which the page's engine would, and moejs does not fit in its package.
		if linked, err := links(ctx, req, tsxPath); err != nil {
			return nil, err
		} else if linked {
			what := "mini programs"
			if slices.Contains(req.Tags, "nsgominigame") {
				what = "mini games"
			}
			return nil, fmt.Errorf("%s run Go apps alone: this app links package tsx", what)
		}
		return nil, nil
	}
	resp := &toolplugin.Response{}
	if req.DevServer != "" {
		resp.LDFlags = append(resp.LDFlags, fmt.Sprintf("-X '%s.devServer=%s'", compilerPath, req.DevServer))
	}
	if req.Dev && s.Limits != "" {
		resp.LDFlags = append(resp.LDFlags, fmt.Sprintf("-X '%s.devLimits=%s'", compilerPath, s.Limits))
		cfg, err := project.Load(req.Dir)
		if err != nil {
			return nil, err
		}
		if caps, err := cfg.ParseCapabilities(); err != nil {
			return nil, err
		} else if caps != nil {
			data, err := json.Marshal(caps)
			if err != nil {
				return nil, err
			}
			resp.LDFlags = append(resp.LDFlags, fmt.Sprintf("-X %s.devCapabilities=%s", compilerPath, base64.RawURLEncoding.EncodeToString(data)))
		}
	}
	entries, err := buildEntries(ctx, req)
	if err != nil || len(entries) == 0 {
		return resp, err
	}
	var file string
	if req.Site {
		// A release's TSX is split: the page fetches each module an import() names when the import runs. Its files hold the scripts the page's realm runs, wrapped so the runtime finds them by name, and the app links none of them.
		web := &toolplugin.Web{}
		write := func(file, name, code string) string {
			data := websrc.Bundle(name, code)
			file = toolplugin.HashedName(file, []byte(data))
			web.Files = append(web.Files, toolplugin.File{Name: file, Content: data})
			return file
		}
		// The runtime's programs first.
		runtime := websrc.Runtime()
		name := toolplugin.HashedName("nsgo-runtime.js", []byte(runtime))
		web.Files = append(web.Files, toolplugin.File{Name: name, Content: runtime})
		web.Realm = append(web.Realm, name)
		bundles, chunks := map[string]string{}, map[string]map[string]string{}
		for _, e := range entries {
			main, split, err := bundler.CompileSplit(os.DirFS(req.Dir), e)
			if err != nil {
				return nil, fmt.Errorf("compiling %s: %w", e, err)
			}
			urls := map[string]string{}
			for key, code := range split {
				name := strings.TrimPrefix(key, "app:")
				urls[key] = write("chunks/"+strings.ReplaceAll(strings.TrimSuffix(name, filepath.Ext(name)), "/", "-")+".js", name, code)
			}
			chunks[e] = urls
			web.Realm = append(web.Realm, write(strings.TrimSuffix(filepath.Base(e), filepath.Ext(e))+".js", e, main))
			// The page ships it: tsx runs the file's program by name.
			bundles[e] = ""
		}
		resp.Web = web
		file = bundleFile(bundles, chunks)
	} else {
		bundles, err := compile(req.Dir, entries, req.Dev && !req.Release)
		if err != nil {
			return nil, err
		}
		file = bundleFile(bundles, nil)
	}
	resp.Files = append(resp.Files, toolplugin.File{Name: "bundle.go", Content: file})
	if !req.TestBinary {
		// A test binary still links the compiler for its own files.
		resp.Tags = append(resp.Tags, "nsgo_bundled")
	}
	return resp, nil
}

// bundleFile is the Go file that gives compiler.App the bundles, by entry, and the URLs of their chunks; an empty bundle is one the page ships.
func bundleFile(bundles map[string]string, chunks map[string]map[string]string) string {
	var b strings.Builder
	b.WriteString("// Written by nsgo-tsx: the app's TSX, compiled ahead.\n\npackage main\n\n")
	fmt.Fprintf(&b, "import %q\n\nfunc init() {\n", compilerPath)
	for _, e := range slices.Sorted(maps.Keys(bundles)) {
		fmt.Fprintf(&b, "\tcompiler.Bundled(%q, %s)\n", e, strconv.Quote(bundles[e]))
		if urls := chunks[e]; len(urls) > 0 {
			fmt.Fprintf(&b, "\tcompiler.BundledChunks(%q, map[string]string{\n", e)
			for _, k := range slices.Sorted(maps.Keys(urls)) {
				fmt.Fprintf(&b, "\t\t%q: %q,\n", k, urls[k])
			}
			b.WriteString("\t})\n")
		}
	}
	b.WriteString("}\n")
	return b.String()
}

// compile compiles entries of the app in dir, by entry; hot ones for nsgo dev, which updates them in place (bundler.CompileHot).
func compile(dir string, entries []string, hot bool) (map[string]string, error) {
	out := map[string]string{}
	for _, e := range entries {
		compile := bundler.Compile
		if hot {
			compile = bundler.CompileHot
		}
		code, err := compile(os.DirFS(dir), e)
		if err != nil {
			return nil, fmt.Errorf("compiling %s: %w", e, err)
		}
		out[e] = code
	}
	return out, nil
}

// buildEntries are the entries of the files go builds the main package from: a release may select a variant of the package by its tags, whose files may name entries the other does not ship.
func buildEntries(ctx context.Context, req *toolplugin.Request) ([]string, error) {
	if req.Dev || req.TestBinary {
		return entries(req.Dir)
	}
	args := append([]string{"list", "-e", "-f", `{{range .GoFiles}}{{println .}}{{end}}{{range .CgoFiles}}{{println .}}{{end}}`}, req.Flags...)
	args = append(args, tagsArgs(req.Tags)...)
	out, err := goOutput(ctx, req.Dir, req.Env, append(args, ".")...)
	if err != nil {
		return nil, fmt.Errorf("listing Go files for TSX: %w", err)
	}
	var files []string
	for f := range strings.FieldsSeq(out) {
		files = append(files, filepath.Join(req.Dir, f))
	}
	return entriesIn(files)
}

// entries are the entries the main package in dir passes to compiler.App as string literals, relative to dir.
func entries(dir string) ([]string, error) {
	matches, _ := filepath.Glob(filepath.Join(dir, "*.go"))
	return entriesIn(matches)
}

func entriesIn(files []string) ([]string, error) {
	fset := token.NewFileSet()
	seen := map[string]bool{}
	var out []string
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		name := ""
		for _, imp := range f.Imports {
			if p, _ := strconv.Unquote(imp.Path.Value); p == compilerPath {
				name = "compiler"
				if imp.Name != nil {
					name = imp.Name.Name
				}
			}
		}
		if name == "" || name == "_" {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 2 {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "App" {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); !ok || id.Name != name {
				return true
			}
			if lit, ok := call.Args[1].(*ast.BasicLit); ok && lit.Kind == token.STRING {
				if entry, err := strconv.Unquote(lit.Value); err == nil && !seen[entry] {
					seen[entry] = true
					out = append(out, entry)
				}
			}
			return true
		})
	}
	sort.Strings(out)
	return out, nil
}

// links reports whether the build req describes links the package pkg.
func links(ctx context.Context, req *toolplugin.Request, pkg string) (bool, error) {
	args := []string{"list", "-deps", "-f", "{{.ImportPath}}"}
	if req.TestBinary {
		args = append(args, "-test")
	}
	args = append(append(args, req.Flags...), tagsArgs(req.Tags)...)
	out, err := goOutput(ctx, req.Dir, req.Env, append(args, ".")...)
	if err != nil {
		return false, err
	}
	return slices.Contains(strings.Fields(out), pkg), nil
}

// tagsArgs is go's -tags flag for tags, none without any.
func tagsArgs(tags []string) []string {
	if len(tags) == 0 {
		return nil
	}
	return []string{"-tags", strings.Join(tags, ",")}
}

// goOutput runs go with args in dir under env over the plugin's, returning its standard output, and its standard error in the error of a failure.
func goOutput(ctx context.Context, dir string, env []string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Dir, cmd.Env = dir, append(os.Environ(), env...)
	out, err := cmd.Output()
	if exit, ok := errors.AsType[*exec.ExitError](err); ok {
		return "", fmt.Errorf("go %s: %w\n%s", args[0], err, strings.TrimSpace(string(exit.Stderr)))
	}
	return string(out), err
}
