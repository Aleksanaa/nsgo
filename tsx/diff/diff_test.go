package diff_test

import (
	"strings"
	"testing"
	"testing/fstest"

	_ "github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
	"github.com/nsgo-dev/nsgo/tsx"
	"github.com/nsgo-dev/nsgo/tsx/compiler"
	_ "github.com/nsgo-dev/nsgo/tsx/diff"
	_ "github.com/nsgo-dev/nsgo/tsx/ui"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func start(t *testing.T, source string) *nsgotest.App {
	t.Helper()
	view := compiler.App(fstest.MapFS{"App.tsx": {Data: []byte(source)}}, "App.tsx")
	return nsgotest.Start(t, view, nsgotest.Size(600, 400), nsgotest.Environment(core.Environment{Locale: "en-US"}))
}

func TestDiffViewLayoutFollowsSignal(t *testing.T) {
	app := start(t, `import { mount, signal, Text, View } from "nsgo";
import { DiffView as BaseDiffView } from "nsgo/base";
import { DiffView as UIDiffView } from "nsgo/ui";

function App() {
  const layout = signal<"split" | "unified">("split");
  return <View style={{ flexGrow: 1 }}>
    <View testID="toggle" style={{ width: 120, height: 32 }} onPress={() => layout.set(layout() === "split" ? "unified" : "split")}>
      <Text>Toggle</Text>
    </View>
    <BaseDiffView testID="base-dv" oldValue="a\nb\n" newValue="a\nB\n" layout={layout()} style={{ width: 400, height: 120 }} />
    <UIDiffView testID="ui-dv" oldValue="a\nb\n" newValue="a\nB\n" layout={layout()} style={{ width: 400, height: 120 }} />
    <BaseDiffView testID="static-dv" oldValue="a\nb\n" newValue="a\nB\n" layout="unified" style={{ width: 400, height: 120 }} />
  </View>;
}
mount(App);`)
	if got := len(app.Query("id:base-dv >> id:diff-rows")); got != 2 {
		t.Fatalf("initial base-dv diff-rows = %d, want 2 (split)", got)
	}
	if got := len(app.Query("id:ui-dv >> id:diff-rows")); got != 2 {
		t.Fatalf("initial ui-dv diff-rows = %d, want 2 (split)", got)
	}
	if got := len(app.Query("id:static-dv >> id:diff-rows")); got != 1 {
		t.Fatalf("static unified diff-rows = %d, want 1", got)
	}
	app.Press("id:toggle")
	app.Settle()
	if got := len(app.Query("id:base-dv >> id:diff-rows")); got != 1 {
		t.Fatalf("unified base-dv diff-rows = %d, want 1", got)
	}
	if got := len(app.Query("id:ui-dv >> id:diff-rows")); got != 1 {
		t.Fatalf("unified ui-dv diff-rows = %d, want 1", got)
	}
	app.Press("id:toggle")
	app.Settle()
	if got := len(app.Query("id:base-dv >> id:diff-rows")); got != 2 {
		t.Fatalf("restored split base-dv diff-rows = %d, want 2", got)
	}
	if got := len(app.Query("id:ui-dv >> id:diff-rows")); got != 2 {
		t.Fatalf("restored split ui-dv diff-rows = %d, want 2", got)
	}
}

func TestDiffViewDeclarationsKeepLayoutProp(t *testing.T) {
	decls := tsx.Declarations()
	for _, path := range []string{"types/nsgo/base.d.ts", "types/nsgo/ui.d.ts"} {
		d := decls[path]
		start := strings.Index(d, "export interface DiffViewProps")
		if start < 0 {
			t.Fatalf("%s lacks DiffViewProps", path)
		}
		end := strings.Index(d[start:], "}\n")
		if end < 0 {
			t.Fatalf("%s has unterminated DiffViewProps", path)
		}
		block := d[start : start+end]
		if !strings.Contains(block, "layout?: DiffLayout;") {
			t.Errorf("%s DiffViewProps lacks layout?: DiffLayout;\n%s", path, block)
		}
		if strings.Contains(block, "unified?:") {
			t.Errorf("%s DiffViewProps leaked unified prop;\n%s", path, block)
		}
		if !strings.Contains(block, "language?: string;") {
			t.Errorf("%s DiffViewProps lacks language?: string;\n%s", path, block)
		}
	}
}
