package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nsgo-dev/nsgo/internal/automation"
)

// appMain is a main package whose nsgo.Run runs the app's function App.
const appMain = `package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func main() { nsgo.Run(App) }

func App(app *core.Scope) {}
`

// tool calls name with args, returning its text and whether it failed.
func tool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) (string, bool) {
	t.Helper()
	r, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return r.Content[0].(*mcp.TextContent).Text, r.IsError
}

func TestMCPRecordExport(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.go": appMain})
	b := &fakeBridge{}
	cs := connectMCPIn(t, b, dir)
	if text, failed := tool(t, cs, automation.Export, nil); !failed || !strings.Contains(text, "nothing recorded") {
		t.Errorf("exporting nothing: %q", text)
	}
	if text, failed := tool(t, cs, automation.Record, map[string]any{"stop": true}); !failed || !strings.Contains(text, "not recording") {
		t.Errorf("stopping before recording: %q", text)
	}
	// Steps before recording are not kept, and record starts afresh.
	tool(t, cs, automation.Press, map[string]any{"selector": "id:before"})
	tool(t, cs, automation.Record, nil)
	tool(t, cs, automation.Press, map[string]any{"selector": "id:dropped"})
	tool(t, cs, automation.Record, nil)
	tool(t, cs, automation.Press, map[string]any{"selector": "id:add"})
	// A failed step is not kept.
	if _, failed := tool(t, cs, automation.Press, map[string]any{"selector": "id:none"}); !failed {
		t.Fatal("pressing id:none succeeded")
	}
	tool(t, cs, automation.Press, map[string]any{"selector": "view:3"})
	tool(t, cs, automation.Type, map[string]any{"selector": "id:name", "text": "Ada"})
	tool(t, cs, automation.Snapshot, nil)
	tool(t, cs, automation.Wait, map[string]any{"selector": `text:"Hello, Ada"`})
	if text, _ := tool(t, cs, automation.Record, map[string]any{"stop": true}); !strings.Contains(text, "4 steps") {
		t.Errorf("stopping: %q", text)
	}
	// Steps after stopping are not kept.
	tool(t, cs, automation.Press, map[string]any{"selector": "id:after"})
	b.run = 2
	text, failed := tool(t, cs, automation.Export, nil)
	if failed {
		t.Fatal(text)
	}
	want := "notes:\n- step 2: view:3 has no test ID, role, label or text\n- the app restarted while recording: steps before the restart acted on the app as it was, which the test starts afresh\n\n" + `package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestMain gives the platform the main thread under nsgo test -target.
func TestMain(m *testing.M) { nsgotest.Main(m) }

// TestRecorded replays the steps an agent took through nsgo mcp.
func TestRecorded(t *testing.T) {
	app := nsgotest.StartApp(t, App, nsgotest.Size(420, 320), nsgotest.Environment(core.Environment{Locale: "zh-CN"}), nsgotest.PendingAlerts())
	app.Press("id:add")
	// view:3 has no test ID, role, label or text
	app.Press("view:3")
	app.Type("id:name", "Ada")
	app.WaitFor("text:\"Hello, Ada\"", 5*time.Second)
}
`
	if text != want {
		t.Errorf("export:\n%s\nwant:\n%s", text, want)
	}
	if _, err := os.Stat(filepath.Join(dir, "recorded_test.go")); !os.IsNotExist(err) {
		t.Errorf("export without file wrote one: %v", err)
	}

	// A package whose tests have TestMain gets none, and a name they declare is refused, as is one go test would not run.
	writeFiles(t, dir, map[string]string{"main_test.go": "package main\n\nimport \"testing\"\n\nfunc TestMain(m *testing.M) {}\n\nfunc TestTaken(t *testing.T) {}\n"})
	text, _ = tool(t, cs, automation.Export, map[string]any{"name": "TestFlow"})
	if strings.Contains(text, "func TestMain") || !strings.Contains(text, "func TestFlow(t *testing.T)") {
		t.Errorf("export beside a TestMain:\n%s", text)
	}
	for _, name := range []string{"TestTaken", "Testflow", "Flow", "Test-1"} {
		if text, failed := tool(t, cs, automation.Export, map[string]any{"name": name}); !failed {
			t.Errorf("exporting as %s: %s", name, text)
		}
	}
}

func TestMCPExportFile(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.go": appMain})
	cs := connectMCPIn(t, &fakeBridge{}, dir)
	tool(t, cs, automation.Record, nil)
	tool(t, cs, automation.Press, map[string]any{"selector": "id:add"})
	outside := t.TempDir()
	if err := os.Symlink(filepath.Join(outside, "target_test.go"), filepath.Join(dir, "link_test.go")); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"sub/flow_test.go", "../flow_test.go", "..", ".flow_test.go", "flow.go", filepath.Join(outside, "flow_test.go"), "link_test.go"} {
		if text, failed := tool(t, cs, automation.Export, map[string]any{"file": file, "overwrite": true}); !failed {
			t.Errorf("exporting to %s: %s", file, text)
		}
	}
	if _, err := os.Lstat(filepath.Join(outside, "target_test.go")); !os.IsNotExist(err) {
		t.Errorf("the export wrote through a link: %v", err)
	}
	text, failed := tool(t, cs, automation.Export, map[string]any{"file": "flow_test.go"})
	path := filepath.Join(dir, "flow_test.go")
	if failed || !strings.Contains(text, "written to "+path) {
		t.Fatalf("exporting to flow_test.go: %s", text)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.Contains(string(data), `app.Press("id:add")`) {
		t.Fatalf("the file: %s, %v", data, err)
	}
	if text, failed := tool(t, cs, automation.Export, map[string]any{"file": "flow_test.go"}); !failed || !strings.Contains(text, "exists") {
		t.Errorf("exporting over a file: %s", text)
	}
	// Replacing the file reads the package without it, whose TestRecorded and TestMain it replaces.
	tool(t, cs, automation.Press, map[string]any{"selector": "id:more"})
	if text, failed := tool(t, cs, automation.Export, map[string]any{"file": "flow_test.go", "overwrite": true}); failed {
		t.Fatalf("replacing the file: %s", text)
	}
	if data, _ := os.ReadFile(path); !strings.Contains(string(data), `app.Press("id:more")`) || !strings.Contains(string(data), "func TestMain") {
		t.Errorf("the replaced file:\n%s", data)
	}
}

func TestMainRoot(t *testing.T) {
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		dir  string
		want testRoot
	}{
		{filepath.Join(root, "examples", "hello"), testRoot{expr: "Root"}},
		{filepath.Join(root, "testdata", "automation"), testRoot{expr: "App", app: true}},
		{filepath.Join(root, "examples", "embedded"), testRoot{expr: "app.Root", imp: `"github.com/nsgo-dev/nsgo/examples/embedded/app"`}},
	} {
		pkg, err := readMainPackage(c.dir, "")
		if err != nil || pkg.name != "main" || pkg.root != c.want {
			t.Errorf("%s: %+v, %v; want %+v", c.dir, pkg, err, c.want)
		}
	}
	for _, c := range []struct {
		name, src string
		want      testRoot
	}{
		{"tsx", "package main\n\nimport (\n\t\"embed\"\n\n\t\"github.com/nsgo-dev/nsgo\"\n\t\"github.com/nsgo-dev/nsgo/tsx/compiler\"\n)\n\nvar src embed.FS\n\nvar Root = compiler.App(src, \"App.tsx\")\n\nfunc main() { nsgo.Run(Root) }\n", testRoot{expr: "Root"}},
		{"var func", "package main\n\nimport (\n\tn \"github.com/nsgo-dev/nsgo\"\n\t\"github.com/nsgo-dev/nsgo/core\"\n)\n\nvar App = func(app *core.Scope) {}\n\nfunc main() { n.Run(App, n.WindowSize(1, 2)) }\n", testRoot{expr: "App", app: true}},
	} {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"main.go": c.src})
		if pkg, err := readMainPackage(dir, ""); err != nil || pkg.root != c.want {
			t.Errorf("%s: %+v, %v; want %+v", c.name, pkg, err, c.want)
		}
	}
	for name, src := range map[string]string{
		"literal": "package main\n\nimport (\n\t\"github.com/nsgo-dev/nsgo\"\n\t\"github.com/nsgo-dev/nsgo/core\"\n)\n\nfunc main() { nsgo.Run(func(app *core.Scope) {}) }\n",
		"no run":  "package main\n\nfunc main() {}\n",
	} {
		dir := t.TempDir()
		writeFiles(t, dir, map[string]string{"main.go": src})
		pkg, err := readMainPackage(dir, "")
		if err != nil || pkg.root.err == nil {
			t.Errorf("%s: %+v, %v; want no root", name, pkg, err)
		}
		// root and app name it instead.
		src, err := exportTest(dir, automation.ExportParams{Root: "mypkg.Root"}, []recordedStep{{line: `app.Press("id:add")`}}, automation.Window{})
		if err != nil || !strings.Contains(string(src), "nsgotest.Start(t, mypkg.Root, nsgotest.PendingAlerts())") {
			t.Errorf("%s with root: %s, %v", name, src, err)
		}
		src, err = exportTest(dir, automation.ExportParams{Root: "Main", App: true}, []recordedStep{{line: `app.Press("id:add")`}}, automation.Window{})
		if err != nil || !strings.Contains(string(src), "nsgotest.StartApp(t, Main, nsgotest.PendingAlerts())") {
			t.Errorf("%s with root and app: %s, %v", name, src, err)
		}
	}
	// Different things run in different files.
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.go": appMain, "other.go": "//go:build other\n\npackage main\n\nimport \"github.com/nsgo-dev/nsgo\"\n\nfunc init() { nsgo.Run(Other) }\n"})
	if pkg, err := readMainPackage(dir, ""); err != nil || pkg.root.err == nil {
		t.Errorf("different roots: %+v, %v", pkg, err)
	}
}

func TestExportRefusesLinesBeyondStatements(t *testing.T) {
	dir := t.TempDir()
	writeFiles(t, dir, map[string]string{"main.go": appMain})
	for _, line := range []string{"}\nfunc init() {", "app.Press(", `app.Press("a") // ok`} {
		_, err := exportTest(dir, automation.ExportParams{}, []recordedStep{{line: line}}, automation.Window{})
		if err == nil != strings.HasSuffix(line, "// ok") {
			t.Errorf("line %q: %v", line, err)
		}
	}
	// A selector naming core. or time. imports neither.
	src, err := exportTest(dir, automation.ExportParams{}, []recordedStep{{line: `app.Press("text:core.Point time.Second")`}}, automation.Window{})
	if err != nil || strings.Contains(string(src), `"time"`) || strings.Contains(string(src), "nsgo/core\"") {
		t.Errorf("imports for a string: %s, %v", src, err)
	}
	src, err = exportTest(dir, automation.ExportParams{}, []recordedStep{{line: `app.PressAt("id:a", core.Point{X: 1, Y: 2})`}}, automation.Window{})
	if err != nil || !strings.Contains(string(src), `"github.com/nsgo-dev/nsgo/core"`) {
		t.Errorf("imports for a point: %s, %v", src, err)
	}
}

// The export of a session runs headless: the lines the agent answers for press, type and wait on testdata/automation, exported through nsgo mcp, pass under go tool nsgo test unchanged.
func TestMCPExportRuns(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs an exported test")
	}
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := copyAutomationApp(t, root)
	cs := connectMCPIn(t, &fakeBridge{}, dir)
	tool(t, cs, automation.Record, nil)
	tool(t, cs, automation.Press, map[string]any{"selector": "id:add"})
	tool(t, cs, automation.Type, map[string]any{"selector": "id:name", "text": "Ada"})
	tool(t, cs, automation.Wait, map[string]any{"selector": `text:"Hello, Ada"`})
	tool(t, cs, automation.Find, map[string]any{"selector": `text:"Count: 1"`})
	if text, failed := tool(t, cs, automation.Export, map[string]any{"file": "recorded_test.go"}); failed {
		t.Fatal(text)
	}
	runExportedTest(t, root, dir)
}

// copyAutomationApp copies testdata/automation into a directory of testdata whose name, with no leading dot, Go takes as an import path, removed as the test ends.
func copyAutomationApp(t *testing.T, root string) string {
	t.Helper()
	dir, err := os.MkdirTemp(filepath.Join(root, "testdata"), "record-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	for _, name := range []string{"nsgo.yaml", "main.go"} {
		code, err := os.ReadFile(filepath.Join(root, "testdata", "automation", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), code, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// runExportedTest runs dir's TestRecorded headless with go tool nsgo test from root, failing with its output when it fails.
func runExportedTest(t *testing.T, root, dir string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	rel, err := filepath.Rel(root, dir)
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, "go", "tool", "nsgo", "test", "-run", "^TestRecorded$", "./"+filepath.ToSlash(rel))
	cmd.Dir = root
	out, err := cmd.CombinedOutput()
	if err != nil {
		src, _ := os.ReadFile(filepath.Join(dir, "recorded_test.go"))
		t.Fatalf("the exported test failed: %v\n%s\n%s", err, out, src)
	}
	if !strings.Contains(string(out), "TestRecorded") {
		t.Fatalf("the exported test did not run:\n%s", out)
	}
}
