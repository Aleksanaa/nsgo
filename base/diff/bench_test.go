package diff

import (
	"fmt"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/base/internal/syntax"
	"github.com/nsgo-dev/nsgo/core"
)

func BenchmarkPair(b *testing.B) {
	old := make([]string, 64)
	newLines := make([]string, 64)
	for i := range old {
		old[i] = fmt.Sprintf("\tif value%d == expected%d { callThing(%d, name) } // note %d", i, i, i, i)
		newLines[i] = fmt.Sprintf("\tif value%d == expected%d { callThing(%d, name2) } // note %d", i, i, i, i)
	}
	b.ReportAllocs()
	for b.Loop() {
		if got := pair(old, newLines, 0, 0); len(got) != 64 {
			b.Fatalf("pairs %d", len(got))
		}
	}
}

func BenchmarkBuildUnifiedFallback20k(b *testing.B) {
	const n = 20_000
	oldLines := make([]string, n)
	newLines := make([]string, n)
	for i := range n {
		oldLines[i] = fmt.Sprintf("old line %d\n", i)
		newLines[i] = fmt.Sprintf("new line %d\n", i)
	}
	h := hunk{
		oldStart: 0, oldEnd: n,
		newStart: 0, newEnd: n,
		pairs: pair(oldLines, newLines, 0, 0),
	}
	cx := core.NewRoot(core.RootOptions{})
	defer cx.Dispose()
	v := &dv{
		cx:        cx,
		unified:   true,
		lh:        20,
		sepH:      20,
		m:         &model{old: oldLines, new: newLines, hunks: []hunk{h}},
		segs:      []segment{{oldAt: 0, newAt: 0, oldLen: n, newLen: n, hunk0: 0, hunk1: 1}},
		expand:    map[int][2]int{},
		collapsed: map[string]bool{},
		rev:       core.NewSignal(cx, 0),
		geo:       core.NewSignal(cx, 0),
		rowSel:    core.NewSignal(cx, noRows),
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		v.build()
		if len(v.rows) != 2*n {
			b.Fatalf("rows = %d, want %d", len(v.rows), 2*n)
		}
	}
}

func BenchmarkSpans20kTokens(b *testing.B) {
	const numToks = 20_000
	var sb strings.Builder
	sb.Grow(numToks * 6)
	toks := make([]syntax.Tok, numToks)
	marks := make([][2]int, 0, numToks/4)
	for i := range numToks {
		start := sb.Len()
		sb.WriteString("tok00")
		end := sb.Len()
		sb.WriteByte(' ')
		toks[i] = syntax.Tok{Start: start, End: end, Kind: syntax.Kind(1 + i%int(syntax.Kinds-1))}
		if i%4 == 0 {
			marks = append(marks, [2]int{start + 1, end + 1})
		}
	}
	text := sb.String()
	word := core.Style{FontWeight: core.FontWeightBold}

	b.Run("Full", func(b *testing.B) {
		b.ReportAllocs()
		for b.Loop() {
			got := buildSpans(text, toks, marks, &syntax.Light, word, 0, len(text))
			if len(got) < numToks {
				b.Fatalf("spans = %d", len(got))
			}
		}
	})

	b.Run("WrappedSlice", func(b *testing.B) {
		from := len(text) / 2
		to := from + 80
		b.ReportAllocs()
		for b.Loop() {
			got := buildSpans(text, toks, marks, &syntax.Light, word, from, to)
			if len(got) == 0 {
				b.Fatal("empty wrapped spans")
			}
		}
	})
}
