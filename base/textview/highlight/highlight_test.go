package highlight

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/base/textview"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestTokens(t *testing.T) {
	code := "// hi\nfunc main() { x := \"s\" + 42 }"
	got := map[string]syntax.Kind{}
	for _, tk := range tokens("go", code) {
		got[code[tk.start:tk.end]] = tk.kind
	}
	for text, want := range map[string]syntax.Kind{"// hi": syntax.Comment, "func": syntax.Keyword, "main": syntax.Title, `"s"`: syntax.String, "42": syntax.Number} {
		if got[text] != want {
			t.Errorf("%q is %d, want %d (all: %v)", text, got[text], want, got)
		}
	}
	if tokens("no-such-language", code) != nil || tokens("", code) != nil {
		t.Error("an unknown language was colored")
	}
	e := tokensEntry("go", code)
	l1, l2 := e.highlights(false), e.highlights(false)
	if len(l1) == 0 || &l1[0] != &l2[0] {
		t.Error("repeated light highlight reads did not share the same backing slice")
	}
	d1, d2 := e.highlights(true), e.highlights(true)
	if len(d1) == 0 || &d1[0] != &d2[0] {
		t.Error("repeated dark highlight reads did not share the same backing slice")
	}
}

func TestNewLexesUnmeasuredLanguagesOffTheEngine(t *testing.T) {
	// Keep the language cold even when this test repeats in one process.
	speeds.Delete("python")
	cache.Lock()
	clear(cache.entries)
	cache.order = nil
	cache.Unlock()
	var last []textview.Highlight
	var first []textview.Highlight
	calls := 0
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		h := New(cx)
		return textview.TextView{Markdown: "```python\ndef f(x):\n    return x  # done\n```",
			Highlighter: func(c textview.CodeBlock) []textview.Highlight {
				calls++
				last = h(c)
				if calls == 1 {
					first = last
				}
				return last
			}}
	})
	// Start settles the app and may already apply the background result.
	// Only the first call must leave the unmeasured block plain.
	if calls == 0 || len(first) != 0 {
		t.Fatal("a language never measured was lexed on the engine goroutine")
	}
	for i := 0; i < 200 && len(last) == 0; i++ {
		time.Sleep(5 * time.Millisecond)
		app.Settle()
	}
	if len(last) == 0 || calls < 2 {
		t.Fatalf("the block was not colored once lexed (%d calls)", calls)
	}
	if _, ok := speeds.Load("python"); !ok {
		t.Error("python's speed was not measured")
	}
}
