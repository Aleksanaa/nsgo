package tsx_test

import (
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/nsgotest"
)

// Traces, as DevTools, name a TSX app's writes and computations by their TSX lines, through the bundle's source map, not the Go that runs them.
func TestTracesNameTSXLines(t *testing.T) {
	var trace strings.Builder
	app := run(t, `import { mount, signal, computed, Text } from "nsgo";
function App() {
	const count = signal(41);
	const next = computed(() => count() + 1);
	return <Text testID="t" onPress={() => count.set(count() + 1)}>{next()}</Text>;
}
mount(App);`, nsgotest.Trace(&trace))
	trace.Reset()
	app.Press("id:t")
	if got := app.Find("id:t").Text; got != "43" {
		t.Fatalf("text = %q, want 43", got)
	}
	out := trace.String()
	if !strings.Contains(out, "after App.tsx:5") || !strings.Contains(out, "memo App.tsx:4") {
		t.Fatalf("trace names no TSX lines, want the write at App.tsx:5 and the memo at App.tsx:4:\n%s", out)
	}
}
