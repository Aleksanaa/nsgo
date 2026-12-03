package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nsgo-dev/nsgo/internal/automation"
)

// nsgo mcp records the steps an agent takes and exports them as an nsgotest test. The app's agent answers each step with its nsgotest line (package nsgotest's automation_record.go); the recorder keeps them here, in the tool, as the app starts again on every save and would lose them.

// mcpRecorded are the methods whose lines a recording keeps: the steps, and find and wait, which assert what they found.
var mcpRecorded = []string{automation.Press, automation.Type, automation.Key, automation.Scroll, automation.Drag, automation.Hover, automation.Menu, automation.Alert, automation.Wait, automation.Find}

// mcpRecorder keeps the lines of the steps an agent took while recording.
type mcpRecorder struct {
	// dir is the app's main package, which an exported test is written beside.
	dir    string
	bridge mcpBridge

	mu    sync.Mutex
	on    bool
	steps []recordedStep
	// main is the main window, the oldest windows lists, as the first step recorded left it, whose size and locale the exported test starts the app in; sized is set once it was asked for.
	main  automation.Window
	sized bool
	// run is status's run count as recording started, 0 when status did not answer.
	run int
}

// recordedStep is a step's line and what it could not keep.
type recordedStep struct {
	line, note string
}

// take keeps the line of method's result, a step's that succeeded, while recording.
func (r *mcpRecorder) take(ctx context.Context, method string, result json.RawMessage) {
	if !slices.Contains(mcpRecorded, method) {
		return
	}
	var step struct{ Line, Note string }
	if json.Unmarshal(result, &step) != nil || step.Line == "" {
		return
	}
	r.mu.Lock()
	if !r.on {
		r.mu.Unlock()
		return
	}
	r.steps = append(r.steps, recordedStep{step.Line, step.Note})
	ask := !r.sized
	r.sized = true
	r.mu.Unlock()
	if !ask {
		return
	}
	var ws automation.WindowsResult
	if data, err := r.bridge.call(ctx, automation.Windows, nil); err == nil && json.Unmarshal(data, &ws) == nil && len(ws.Windows) > 0 {
		r.mu.Lock()
		r.main = ws.Windows[0]
		r.mu.Unlock()
	}
}

// runCount is status's run count, 0 when it does not answer.
func (r *mcpRecorder) runCount(ctx context.Context) int {
	var s automation.StatusResult
	if data, err := r.bridge.call(ctx, automation.Status, nil); err == nil && json.Unmarshal(data, &s) == nil {
		return s.Run
	}
	return 0
}

// record starts recording afresh, or stops it.
func (r *mcpRecorder) record(ctx context.Context, p automation.RecordParams) (string, error) {
	if p.Stop {
		r.mu.Lock()
		defer r.mu.Unlock()
		if !r.on {
			return "", errors.New("not recording: record starts it")
		}
		r.on = false
		return fmt.Sprintf("stopped recording with %d steps: export writes them as a test", len(r.steps)), nil
	}
	run := r.runCount(ctx)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.on, r.steps, r.main, r.sized, r.run = true, nil, automation.Window{}, false, run
	return "recording: each step, find and wait that succeeds is kept until record with stop, and export writes them as a test", nil
}

// export answers the recording as a test's source, the notes on its steps first, and writes it to p.File when given.
func (r *mcpRecorder) export(ctx context.Context, p automation.ExportParams) (string, error) {
	r.mu.Lock()
	steps, win, started := slices.Clone(r.steps), r.main, r.run
	r.mu.Unlock()
	if len(steps) == 0 {
		return "", errors.New("nothing recorded: record, take steps, then export")
	}
	var notes []string
	for i, s := range steps {
		if s.note != "" {
			notes = append(notes, fmt.Sprintf("step %d: %s", i+1, s.note))
		}
	}
	if run := r.runCount(ctx); started > 0 && run > 0 && run != started {
		notes = append(notes, "the app restarted while recording: steps before the restart acted on the app as it was, which the test starts afresh")
	}
	dir, err := filepath.Abs(r.dir)
	if err != nil {
		return "", err
	}
	var path string
	if p.File != "" {
		if path, err = exportPath(dir, p.File, p.Overwrite); err != nil {
			return "", err
		}
	}
	src, err := exportTest(dir, p, steps, win)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	if len(notes) > 0 {
		out.WriteString("notes:\n")
		for _, n := range notes {
			out.WriteString("- " + n + "\n")
		}
		out.WriteString("\n")
	}
	out.Write(src)
	if path != "" {
		flag := os.O_WRONLY | os.O_CREATE | os.O_EXCL
		if p.Overwrite {
			flag = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
		}
		f, err := os.OpenFile(path, flag, 0o644)
		if err != nil {
			return "", err
		}
		_, err = f.Write(src)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return "", err
		}
		fmt.Fprintf(&out, "\nwritten to %s: run it with go tool nsgo test -run '^%s$'\n", path, testName(p.Name))
	}
	return out.String(), nil
}

// exportPath is where file, a bare name ending in _test.go, goes in dir: never through a symbolic link, which could point out of the project, and over a file only with overwrite.
func exportPath(dir, file string, overwrite bool) (string, error) {
	if filepath.Base(file) != file || strings.HasPrefix(file, ".") || !strings.HasSuffix(file, "_test.go") || strings.ContainsAny(file, `/\`) {
		return "", fmt.Errorf("file %q: give a file name ending in _test.go, without a directory: the test goes beside the app's main package", file)
	}
	path := filepath.Join(dir, file)
	info, err := os.Lstat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		return path, nil
	case err != nil:
		return "", err
	case info.Mode()&os.ModeSymlink != 0:
		return "", fmt.Errorf("%s is a symbolic link: the test is written only to a file of the project's own", path)
	case !info.Mode().IsRegular():
		return "", fmt.Errorf("%s is not a file", path)
	case !overwrite:
		return "", fmt.Errorf("%s exists: pass overwrite to replace it, or name another file", path)
	}
	return path, nil
}

// testName is name, or TestRecorded, the name DevTools' recorder gives its test.
func testName(name string) string {
	if name == "" {
		return "TestRecorded"
	}
	return name
}

// exportTest returns the test of steps as a formatted Go file of dir's package, which starts the app at win's size and in its locale.
func exportTest(dir string, p automation.ExportParams, steps []recordedStep, win automation.Window) ([]byte, error) {
	name := testName(p.Name)
	if rest, ok := strings.CutPrefix(name, "Test"); !ok || !token.IsIdentifier(name) || rest != "" && unicode.IsLower(first(rest)) {
		return nil, fmt.Errorf("test name %q: go test runs a function named Test, or Test followed by a name not starting in lower case", name)
	}
	pkg, err := readMainPackage(dir, p.File)
	if err != nil {
		return nil, err
	}
	if slices.Contains(pkg.tests, name) {
		return nil, fmt.Errorf("the package's tests already declare %s: name the test another way", name)
	}
	root := pkg.root
	if p.Root != "" {
		root, err = pkg.rootFrom(p.Root, p.App)
		if err != nil {
			return nil, err
		}
	} else if root.err != nil {
		return nil, root.err
	}

	var body strings.Builder
	start := "Start"
	if root.app {
		start = "StartApp"
	}
	fmt.Fprintf(&body, "app := nsgotest.%s(t, %s", start, root.expr)
	if win.Width > 0 && win.Height > 0 {
		fmt.Fprintf(&body, ", nsgotest.Size(%s, %s)", strconv.FormatFloat(win.Width, 'g', -1, 64), strconv.FormatFloat(win.Height, 'g', -1, 64))
	}
	// Text selectors name text in the locale the app ran in, which a test's headless platform would otherwise report as its own default.
	if win.Locale != "" {
		fmt.Fprintf(&body, ", nsgotest.Environment(core.Environment{Locale: %s})", strconv.Quote(win.Locale))
	}
	// The live app keeps alerts until the agent answers them; a test's would answer them with their default at its next step.
	body.WriteString(", nsgotest.PendingAlerts())\n")
	for i, s := range steps {
		if err := checkLine(s.line); err != nil {
			return nil, fmt.Errorf("step %d's line %q: %v", i+1, s.line, err)
		}
		if s.note != "" {
			body.WriteString("// " + strings.Join(strings.Fields(s.note), " ") + "\n")
		}
		body.WriteString(s.line + "\n")
	}
	fn := fmt.Sprintf("// %s replays the steps an agent took through nsgo mcp.\nfunc %s(t *testing.T) {\n%s}\n", name, name, body.String())

	imports := []string{`"testing"`, ""}
	used, err := packagesUsed(fn)
	if err != nil {
		return nil, err
	}
	if used["time"] {
		imports = slices.Insert(imports, 1, `"time"`)
	}
	if used["core"] {
		imports = append(imports, `"github.com/nsgo-dev/nsgo/core"`)
	}
	imports = append(imports, `"github.com/nsgo-dev/nsgo/nsgotest"`)
	if root.imp != "" {
		imports = append(imports, root.imp)
	}
	var src bytes.Buffer
	fmt.Fprintf(&src, "package %s\n\nimport (\n%s\n)\n\n", pkg.name, strings.Join(imports, "\n"))
	if !pkg.testMain {
		src.WriteString("// TestMain gives the platform the main thread under nsgo test -target.\nfunc TestMain(m *testing.M) { nsgotest.Main(m) }\n\n")
	}
	src.WriteString(fn)
	return format.Source(src.Bytes())
}

func first(s string) rune {
	r, _ := utf8.DecodeRuneInString(s)
	return r
}

// checkLine checks that line, which the app answered, is statements and nothing more: no declaration of its own around the function it goes in.
func checkLine(line string) error {
	f, err := parser.ParseFile(token.NewFileSet(), "", "package p\nfunc _() {\n"+line+"\n}\n", parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	if len(f.Decls) != 1 {
		return errors.New("not statements alone")
	}
	return nil
}

// packagesUsed reports which names fn, a function's source, selects from, such as time of time.Second: a parsed selector, never a string's text.
func packagesUsed(fn string) (map[string]bool, error) {
	f, err := parser.ParseFile(token.NewFileSet(), "", "package p\n"+fn, parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if sel, ok := n.(*ast.SelectorExpr); ok {
			if id, ok := sel.X.(*ast.Ident); ok {
				used[id.Name] = true
			}
		}
		return true
	})
	return used, nil
}

// mainPackage is what an exported test needs of the app's main package.
type mainPackage struct {
	name string
	// tests are the functions the directory's test files declare, either package's; testMain is set when one declares TestMain.
	tests    []string
	testMain bool
	// root is what the package's nsgo.Run runs.
	root testRoot
	// imports are the non-test files' imports by the name they are used by, as an import spec.
	imports map[string]string
}

// testRoot is the expression a test starts: app is set for the app's function, started with StartApp; imp is the import spec it needs; err says why none was found.
type testRoot struct {
	expr string
	app  bool
	imp  string
	err  error
}

// readMainPackage reads dir's package, leaving out skip, the file an export replaces.
func readMainPackage(dir, skip string) (*mainPackage, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	fset := token.NewFileSet()
	pkg := &mainPackage{imports: map[string]string{}}
	var files []*ast.File
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_") || n == skip {
			continue
		}
		path := filepath.Join(dir, n)
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			// Not a file go builds, such as a link to nothing.
			continue
		}
		test := strings.HasSuffix(n, "_test.go")
		f, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		if test {
			for _, d := range f.Decls {
				if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil {
					pkg.tests = append(pkg.tests, fd.Name.Name)
					pkg.testMain = pkg.testMain || fd.Name.Name == "TestMain"
				}
			}
			continue
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s has no Go files", dir)
	}
	for _, f := range files {
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			local := filepath.Base(path)
			spec := imp.Path.Value
			if imp.Name != nil {
				local = imp.Name.Name
				spec = imp.Name.Name + " " + spec
			}
			if local != "_" && local != "." {
				pkg.imports[local] = spec
			}
		}
	}
	pkg.name = files[0].Name.Name
	pkg.root = findRoot(files)
	return pkg, nil
}

// nsgoPath is the import path of package nsgo, whose Run an app's main calls.
const nsgoPath = "github.com/nsgo-dev/nsgo"

// findRoot returns what the files' nsgo.Run runs: a function of the package, started with Start when it returns a view and StartApp when it is the app's function, a variable, which a TSX app's Root is, or another package's name, as examples/embedded's app.Root is.
func findRoot(files []*ast.File) testRoot {
	funcs := map[string]*ast.FuncType{}
	vars := map[string]*ast.ValueSpec{}
	for _, f := range files {
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil {
					funcs[d.Name.Name] = d.Type
				}
			case *ast.GenDecl:
				if d.Tok == token.VAR {
					for _, s := range d.Specs {
						for _, n := range s.(*ast.ValueSpec).Names {
							vars[n.Name] = s.(*ast.ValueSpec)
						}
					}
				}
			}
		}
	}
	var roots []testRoot
	for _, f := range files {
		nsgo := ""
		imports := map[string]string{}
		for _, imp := range f.Imports {
			path, _ := strconv.Unquote(imp.Path.Value)
			local := filepath.Base(path)
			if imp.Name != nil {
				local = imp.Name.Name
			}
			if path == nsgoPath {
				local = "nsgo"
				if imp.Name != nil {
					local = imp.Name.Name
				}
				nsgo = local
			}
			spec := imp.Path.Value
			if imp.Name != nil {
				spec = imp.Name.Name + " " + spec
			}
			imports[local] = spec
		}
		if nsgo == "" || nsgo == "_" || nsgo == "." {
			continue
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) == 0 {
				return true
			}
			fun := call.Fun
			switch x := fun.(type) {
			case *ast.IndexExpr:
				fun = x.X
			case *ast.IndexListExpr:
				fun = x.X
			}
			sel, ok := fun.(*ast.SelectorExpr)
			if !ok || sel.Sel.Name != "Run" {
				return true
			}
			if id, ok := sel.X.(*ast.Ident); !ok || id.Name != nsgo {
				return true
			}
			roots = append(roots, rootOf(call.Args[0], funcs, vars, imports))
			return true
		})
	}
	if len(roots) == 0 {
		return testRoot{err: errors.New("no nsgo.Run found in the package: pass root, the expression the test starts, and app when it is the app's function")}
	}
	for _, r := range roots[1:] {
		if r != roots[0] {
			return testRoot{err: errors.New("the package's files run different things with nsgo.Run: pass root, the expression the test starts, and app when it is the app's function")}
		}
	}
	return roots[0]
}

// rootOf is the root arg, nsgo.Run's argument, names.
func rootOf(arg ast.Expr, funcs map[string]*ast.FuncType, vars map[string]*ast.ValueSpec, imports map[string]string) testRoot {
	unknown := testRoot{err: errors.New("nsgo.Run runs neither a function nor a variable the export can name: pass root, the expression the test starts, and app when it is the app's function")}
	switch x := arg.(type) {
	case *ast.Ident:
		if ft, ok := funcs[x.Name]; ok {
			return testRoot{expr: x.Name, app: !returns(ft)}
		}
		if spec, ok := vars[x.Name]; ok {
			app := false
			if ft, ok := spec.Type.(*ast.FuncType); ok {
				app = !returns(ft)
			} else if i := slices.IndexFunc(spec.Names, func(n *ast.Ident) bool { return n.Name == x.Name }); i < len(spec.Values) {
				if lit, ok := spec.Values[i].(*ast.FuncLit); ok {
					app = !returns(lit.Type)
				}
			}
			return testRoot{expr: x.Name, app: app}
		}
	case *ast.SelectorExpr:
		if pkg, ok := x.X.(*ast.Ident); ok && imports[pkg.Name] != "" {
			// Another package's root view, as Run's other form is a function of the app's own.
			return testRoot{expr: pkg.Name + "." + x.Sel.Name, imp: imports[pkg.Name]}
		}
	}
	return unknown
}

func returns(ft *ast.FuncType) bool { return ft.Results != nil && len(ft.Results.List) > 0 }

// rootFrom is the root expr names, as export's root param gives it.
func (pkg *mainPackage) rootFrom(expr string, app bool) (testRoot, error) {
	e, err := parser.ParseExpr(expr)
	if err != nil {
		return testRoot{}, fmt.Errorf("root %q: %v", expr, err)
	}
	r := testRoot{expr: expr, app: app}
	if sel, ok := e.(*ast.SelectorExpr); ok {
		if id, ok := sel.X.(*ast.Ident); ok {
			r.imp = pkg.imports[id.Name]
		}
	}
	return r, nil
}

// addRecordTools adds the tools nsgo mcp answers itself: record and export.
func addRecordTools(s *mcp.Server, rec *mcpRecorder) {
	text := func(out string, err error) (*mcp.CallToolResult, any, error) {
		if err != nil {
			return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: err.Error()}}}, nil, nil
		}
		return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: out}}}, nil, nil
	}
	mcp.AddTool(s, &mcp.Tool{Name: automation.Record, Description: "Start recording the steps taken, afresh, to export them as an nsgotest test, or stop with stop. The test starts the app afresh with empty storage, so start on the app's first screen (reload first otherwise)"},
		func(ctx context.Context, _ *mcp.CallToolRequest, in automation.RecordParams) (*mcp.CallToolResult, any, error) {
			return text(rec.record(ctx, in))
		})
	mcp.AddTool(s, &mcp.Tool{Name: automation.Export, Description: "The steps recorded as a Go test, nsgotest calls with stable selectors that go tool nsgo test replays headless, after the notes on what a step could not keep; with file, also written beside the app's main package"},
		func(ctx context.Context, _ *mcp.CallToolRequest, in automation.ExportParams) (*mcp.CallToolResult, any, error) {
			return text(rec.export(ctx, in))
		})
}
