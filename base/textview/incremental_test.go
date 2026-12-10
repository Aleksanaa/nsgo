package textview

import (
	"fmt"
	"math/rand/v2"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

func checkStreamSteps(t *testing.T, name, doc string, opts Options, ext []Extension, steps []int) {
	t.Helper()
	for _, step := range steps {
		t.Run(fmt.Sprintf("%s/streaming=%v/step=%d", name, opts.Streaming, step), func(t *testing.T) {
			stream := NewMarkdownStream(opts, ext...)
			for n := 0; n <= len(doc); {
				prefix := doc[:n]
				got := stream.Update(prefix)
				want := parseWhole(prefix, opts, ext)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("mismatch at prefix len %d (%q):\n got: %#v\nwant: %#v", n, tailSnippet(prefix), got, want)
				}
				if n == len(doc) {
					break
				}
				n = min(n+step, len(doc))
				// Avoid splitting inside a multi-byte UTF-8 rune.
				for n < len(doc) && (doc[n]&0xc0) == 0x80 {
					n++
				}
			}
		})
	}
}

func tailSnippet(s string) string {
	if len(s) <= 80 {
		return s
	}
	return "..." + s[len(s)-80:]
}

func TestMarkdownStreamDifferentialAllConstructs(t *testing.T) {
	richDoc := strings.Join([]string{
		"# Intro",
		"",
		"First paragraph with **bold**, *italic*, ~~strike~~, `code`, $E=mc^2$, \\(a+b\\), and [link](https://nsgo.dev).",
		"",
		"## Intro",
		"",
		"Setext Title",
		"---",
		"",
		"- item one",
		"- [x] task done",
		"  - nested a",
		"  - nested b",
		"",
		"- item three (makes list loose)",
		"",
		"1. ordered one",
		"2. ordered two",
		"",
		"> [!TIP]",
		"> Helpful **advice** here.",
		">",
		"> Second line.",
		"",
		"```go title=\"main.go\"",
		"package main",
		"",
		"func main() {",
		"\tprintln(\"hello **not bold**\")",
		"}",
		"```",
		"",
		"  ~~~python",
		"  def f(x):",
		"      return x * 2",
		"  ~~~",
		"",
		"```math",
		"\\int_0^1 x\\,dx",
		"```",
		"",
		"    indented line 1",
		"",
		"    indented line 2",
		"",
		"| Name | Role | Notes |",
		"| :--- | :---: | ---: |",
		"| Alpha | Lead | `code` and **bold** |",
		"| Beta | Dev | Left \\| Right |",
		"| Gamma | QA | $x^2$ |",
		"",
		"$$",
		"a^2 + b^2 = c^2",
		"$$",
		"",
		"\\[",
		"\\sum_{i=1}^n i",
		"\\]",
		"",
		"<details>",
		"<summary>More details</summary>",
		"",
		"Hidden **Markdown** inside details.",
		"",
		"</details>",
		"",
		"---",
		"",
		"Final paragraph with 中文**粗体** and emoji 🚀.",
	}, "\n")

	for _, streaming := range []bool{false, true} {
		checkStreamSteps(t, "rich", richDoc, Options{Streaming: streaming}, nil, []int{1, 3, 17, 64})
	}
}

func TestMarkdownStreamDefinitionsAndFootnotes(t *testing.T) {
	cases := []struct {
		name string
		doc  string
	}{
		{
			name: "late_link_def",
			doc:  "First paragraph.\n\nSee [docs][d] for details.\n\nMore prose.\n\n[d]: https://nsgo.dev \"NSGo\"\n\nAfter def.\n",
		},
		{
			name: "early_link_def_and_stream",
			doc:  "[home]: https://nsgo.dev\n\n# Top\n\nVisit [NSGo][home].\n\n## Second\n\nMore text.\n\n### Third\n\nFinal words.\n",
		},
		{
			name: "footnotes_and_headings",
			doc:  "# Intro\n\nClaim[^a] and second[^b].\n\n## Intro\n\nMore text.\n\n[^a]: First note.\n\n[^b]: # Intro\n    Details in note.\n\nTrailing paragraph.\n",
		},
		{
			name: "multiline_link_def",
			doc:  "Before.\n\n[ref]:\nhttps://example.com\n\nUse [ref].\n",
		},
	}
	for _, tc := range cases {
		for _, streaming := range []bool{false, true} {
			checkStreamSteps(t, tc.name, tc.doc, Options{Streaming: streaming}, nil, []int{1, 5, 19})
		}
	}
}

func TestMarkdownStreamFrontmatterAndExtensions(t *testing.T) {
	frontDoc := "---\ntitle: Hello\ntags: [a, b]\n---\n\n# Heading\n\nBody paragraph.\n\nSecond paragraph.\n"
	for _, streaming := range []bool{false, true} {
		checkStreamSteps(t, "frontmatter", frontDoc, Options{Frontmatter: true, Streaming: streaming}, nil, []int{1, 4, 13})
	}

	ext := []Extension{
		{Name: "mention", Pattern: regexp.MustCompile(`@(\w+)`)},
		{Name: "chart", Language: "chart"},
		{Name: "callout", Tag: "Callout"},
	}
	extDoc := "Hi @ada!\n\n```chart bar\n1,2\n3,4\n```\n\n<Callout kind=\"tip\">\n\nInside **callout**.\n\n</Callout>\n\nDone @bob.\n"
	for _, streaming := range []bool{false, true} {
		checkStreamSteps(t, "extensions", extDoc, Options{Streaming: streaming}, ext, []int{1, 5, 17})
	}

	// Container and MDX fall back to whole parse and still match ParseWith identically.
	contExt := []Extension{{Name: "note", Container: "note"}}
	contDoc := "Intro.\n\n:::note[Hi]\nInside.\n:::\n\nAfter.\n"
	checkStreamSteps(t, "container", contDoc, Options{Streaming: true}, contExt, []int{1, 7})

	mdxDoc := "<Card title=\"a\" />\n\nValue {1 + 2}.\n"
	checkStreamSteps(t, "mdx", mdxDoc, Options{MDX: true, Streaming: true}, nil, []int{1, 5})
}

func TestMarkdownStreamCRLF(t *testing.T) {
	doc := "# Title\r\n\r\nParagraph one.\r\n\r\n```go\r\nx := 1\r\ny := 2\r\n```\r\n\r\n| a | b |\r\n|---|---|\r\n| 1 | 2 |\r\n"
	for _, streaming := range []bool{false, true} {
		checkStreamSteps(t, "crlf", doc, Options{Streaming: streaming}, nil, []int{1, 4, 11})
	}
}

func TestMarkdownStreamFencedCodeCheckpoint(t *testing.T) {
	var inc incrementalParser
	opts := Options{Streaming: true}

	// Settled paragraph before the code block advances outer boundary.
	prefix := "Intro paragraph.\n\n```go\n"
	d1 := inc.parse(prefix, opts, nil)
	if inc.prefix.end == 0 {
		t.Fatalf("expected outer boundary to advance before fenced code, got end=0")
	}
	introPtr := d1.blocks[0]

	// Stream 50 lines line by line and byte by byte; codePrefix should stay active
	// and Intro paragraph pointer must stay identical.
	cur := prefix
	for i := range 50 {
		line := fmt.Sprintf("x%d := %d // line %d\n", i, i, i)
		for k := 1; k <= len(line); k += 5 {
			end := min(k, len(line))
			next := cur + line[:end]
			got := inc.parse(next, opts, nil)
			want := parseWhole(next, opts, nil)
			if !reflect.DeepEqual(got.document(), want) {
				t.Fatalf("line %d partial %d mismatch:\n got %#v\nwant %#v", i, end, got.document(), want)
			}
			if got.blocks[0] != introPtr {
				t.Fatalf("settled intro block pointer changed at line %d", i)
			}
			if inc.prefix.code == nil {
				t.Fatalf("codePrefix checkpoint lost at line %d partial %d", i, end)
			}
		}
		cur += line
	}

	// Partial closing fence, closing fence, trailing blank lines, then a new paragraph.
	for _, extra := range []string{"``", "```", "```\n", "```\n\n", "```\n\nAfter code.\n"} {
		next := cur + extra
		got := inc.parse(next, opts, nil)
		want := parseWhole(next, opts, nil)
		if !reflect.DeepEqual(got.document(), want) {
			t.Fatalf("extra %q mismatch:\n got %#v\nwant %#v", extra, got.document(), want)
		}
		if got.blocks[0] != introPtr {
			t.Fatalf("settled intro block pointer changed for extra %q", extra)
		}
	}

	// Indented fenced code with trailing space-only partial line.
	var inc2 incrementalParser
	for _, s := range []string{" ```go\n", " ```go\n x\n", " ```go\n x\n ", " ```go\n x\n  y\n ```\n"} {
		got := inc2.parse(s, Options{}, nil).document()
		want := parseWhole(s, Options{}, nil)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("indented %q:\n got %#v\nwant %#v", s, got, want)
		}
	}
}

func TestMarkdownStreamPipeTableCheckpoint(t *testing.T) {
	var inc incrementalParser
	opts := Options{Streaming: true}

	cur := "Summary.\n\n| Key | Value |\n| :--- | ---: |\n"
	d0 := inc.parse(cur, opts, nil)
	if inc.prefix.end == 0 {
		t.Fatal("expected boundary to advance past Summary.")
	}
	summaryPtr := d0.blocks[0]

	for r := range 40 {
		row := fmt.Sprintf("| `k%d` | **%d** |\n", r, r*10)
		for _, cut := range []int{3, len(row) / 2, len(row)} {
			next := cur + row[:cut]
			got := inc.parse(next, opts, nil)
			want := parseWhole(next, opts, nil)
			if !reflect.DeepEqual(got.document(), want) {
				t.Fatalf("row %d cut %d mismatch:\n got %#v\nwant %#v", r, cut, got.document(), want)
			}
			if got.blocks[0] != summaryPtr {
				t.Fatalf("settled summary block pointer changed at row %d", r)
			}
			if r > 0 && inc.prefix.table == nil {
				t.Fatalf("tablePrefix checkpoint not active at row %d cut %d", r, cut)
			}
		}
		cur += row
	}

	// Paragraph after table exits tablePrefix cleanly and keeps summary pointer.
	after := cur + "\nClosing paragraph.\n"
	got := inc.parse(after, opts, nil)
	want := parseWhole(after, opts, nil)
	if !reflect.DeepEqual(got.document(), want) {
		t.Fatalf("after table mismatch:\n got %#v\nwant %#v", got.document(), want)
	}
	if got.blocks[0] != summaryPtr {
		t.Fatal("summary pointer changed after table")
	}
}

func TestMarkdownStreamEditWithDefinitions(t *testing.T) {
	var inc incrementalParser
	opts := Options{Streaming: true}

	base := "[docs]: https://nsgo.dev\n\n# Heading\n\nFirst paragraph with [NSGo][docs].\n\nMiddle paragraph.\n\nLast paragraph.\n"
	d0 := inc.parse(base, opts, nil)
	if inc.edit == nil {
		t.Fatal("expected editState for document with link definition")
	}
	firstPtr := d0.blocks[0]
	secondPtr := d0.blocks[1]
	lastPtr := d0.blocks[3]

	// 1. Middle edit keeps unchanged prefix and suffix *sharedBlock pointers.
	edited := strings.Replace(base, "Middle paragraph.", "Middle paragraph, edited!", 1)
	d1 := inc.parse(edited, opts, nil)
	if !reflect.DeepEqual(d1.document(), parseWhole(edited, opts, nil)) {
		t.Fatal("middle edit mismatch")
	}
	if d1.blocks[0] != firstPtr || d1.blocks[1] != secondPtr || d1.blocks[3] != lastPtr {
		t.Fatal("unchanged blocks around middle edit did not keep shared pointers")
	}

	// 2. Append at the end (including a new heading) keeps earlier pointers.
	appended := edited + "\n## New Heading\n\nAppended tail.\n"
	d2 := inc.parse(appended, opts, nil)
	if !reflect.DeepEqual(d2.document(), parseWhole(appended, opts, nil)) {
		t.Fatal("append with definitions mismatch")
	}
	if d2.blocks[0] != firstPtr || d2.blocks[1] != secondPtr {
		t.Fatal("earlier blocks lost shared pointers on append with definitions")
	}

	// 3. Changing the definition itself falls back cleanly and updates link URL.
	redef := strings.Replace(appended, "https://nsgo.dev", "https://example.org", 1)
	d3 := inc.parse(redef, opts, nil)
	if !reflect.DeepEqual(d3.document(), parseWhole(redef, opts, nil)) {
		t.Fatal("redefined link mismatch")
	}
}

func TestMarkdownStreamNonAppendEditsAndReset(t *testing.T) {
	s := NewMarkdownStream(Options{Streaming: true})
	d1 := "First.\n\nSecond.\n\nThird."
	if got, want := s.Update(d1), parseWhole(d1, Options{Streaming: true}, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("d1 mismatch")
	}
	// Truncate.
	d2 := "First.\n\nSec"
	if got, want := s.Update(d2), parseWhole(d2, Options{Streaming: true}, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("truncate mismatch")
	}
	// Replace completely.
	d3 := "| a | b |\n|---|---|\n| 1 | 2 |"
	if got, want := s.Update(d3), parseWhole(d3, Options{Streaming: true}, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("replace mismatch")
	}
	// Reset and zero-value stream.
	s.Reset()
	if got, want := s.Update(d1), parseWhole(d1, Options{Streaming: true}, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("after Reset mismatch")
	}
	var zero MarkdownStream
	if got, want := zero.Update(d1), parseWhole(d1, Options{}, nil); !reflect.DeepEqual(got, want) {
		t.Fatalf("zero-value MarkdownStream mismatch")
	}
}

func TestParseLongDocumentsMatchWhole(t *testing.T) {
	// 1. Long mixed document (> 64 KB triggers parseLong in ParseWith).
	var mixed strings.Builder
	for i := range 1000 {
		fmt.Fprintf(&mixed, "## Section %d\n\nParagraph %d with **bold** and `code_%d`.\n\n- item %d\n\n", i%20, i, i, i)
	}
	mixedSrc := mixed.String()
	if len(mixedSrc) <= 2*incrementalStep {
		t.Fatalf("test doc too short: %d", len(mixedSrc))
	}
	if got, want := ParseWith(mixedSrc, Options{}), parseWhole(mixedSrc, Options{}, nil); !reflect.DeepEqual(got, want) {
		t.Fatal("long mixed document mismatch")
	}

	// 2. Large fenced code block (> 64 KB).
	var code strings.Builder
	code.WriteString("Intro.\n\n```go\n")
	for i := range 3000 {
		fmt.Fprintf(&code, "v%d := compute(%d, \"hello world\")\n", i, i)
	}
	code.WriteString("```\n\nDone.\n")
	codeSrc := code.String()
	if got, want := ParseWith(codeSrc, Options{}), parseWhole(codeSrc, Options{}, nil); !reflect.DeepEqual(got, want) {
		t.Fatal("long code block document mismatch")
	}

	// 3. Large pipe table (> 64 KB).
	var tbl strings.Builder
	tbl.WriteString("Short code:\n\n```go\nx := 1\n```\n\n| Col1 | Col2 | Col3 |\n| :--- | :---: | ---: |\n")
	for i := range 2000 {
		fmt.Fprintf(&tbl, "| row_%d | **val_%d** | `%d` |\n", i, i, i*3)
	}
	tblSrc := tbl.String()
	if got, want := ParseWith(tblSrc, Options{}), parseWhole(tblSrc, Options{}, nil); !reflect.DeepEqual(got, want) {
		t.Fatal("long table document mismatch")
	}
}

func TestMarkdownStreamRandomDifferential(t *testing.T) {
	rng := rand.New(rand.NewPCG(0x12345678, 0x9abcdef0))
	pieces := []string{
		"# Title\n\n",
		"## Title\n\n",
		"Plain **bold** and *em* text.\n\n",
		"- one\n- two\n\n",
		"1. a\n2. b\n\n",
		"> quote line\n\n",
		"```go\nx := 1\ny := 2\n```\n\n",
		"| a | b |\n|---|---|\n| 1 | 2 |\n| 3 | 4 |\n\n",
		"$$\nx^2\n$$\n\n",
		"Inline \\(x+1\\) and $y$.\n\n",
		"<details>\n<summary>S</summary>\n\nBody.\n\n</details>\n\n",
		"[r]: https://nsgo.dev\n\nSee [r].\n\n",
		"Note[^1].\n\n[^1]: Footnote.\n\n",
		"---\n\n",
	}
	for trial := range 20 {
		var sb strings.Builder
		nBlocks := 4 + rng.IntN(8)
		for range nBlocks {
			sb.WriteString(pieces[rng.IntN(len(pieces))])
		}
		doc := sb.String()
		opts := Options{Streaming: trial%2 == 1}
		stream := NewMarkdownStream(opts)
		for pos := 0; pos < len(doc); {
			step := 1 + rng.IntN(17)
			pos = min(pos+step, len(doc))
			prefix := doc[:pos]
			got := stream.Update(prefix)
			want := parseWhole(prefix, opts, nil)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("trial %d pos %d mismatch:\ndoc:\n%s\n got: %#v\nwant: %#v", trial, pos, prefix, got, want)
			}
		}
	}
}

func BenchmarkMarkdownStreamCodeBlock1000Lines(b *testing.B) {
	var chunks []string
	var sb strings.Builder
	sb.WriteString("Here is the implementation:\n\n```go\n")
	chunks = append(chunks, sb.String())
	for i := range 1000 {
		fmt.Fprintf(&sb, "func fn%d(x int) int { return x + %d }\n", i, i)
		chunks = append(chunks, sb.String())
	}
	sb.WriteString("```\n")
	chunks = append(chunks, sb.String())

	b.Run("Incremental", func(b *testing.B) {
		for b.Loop() {
			s := NewMarkdownStream(Options{Streaming: true})
			for _, c := range chunks {
				_ = s.Update(c)
			}
		}
	})
	b.Run("WholeParse", func(b *testing.B) {
		for b.Loop() {
			for _, c := range chunks {
				_ = parseWhole(c, Options{Streaming: true}, nil)
			}
		}
	})
}

func BenchmarkMarkdownStreamReply40KB(b *testing.B) {
	var sb strings.Builder
	var chunks []string
	for i := range 250 {
		fmt.Fprintf(&sb, "## Section %d\n\nThis is paragraph %d with **bold**, *italic*, and `inline_code_%d`.\n\n", i, i, i)
		chunks = append(chunks, sb.String())
	}

	b.Run("Incremental", func(b *testing.B) {
		for b.Loop() {
			s := NewMarkdownStream(Options{Streaming: true})
			for _, c := range chunks {
				_ = s.Update(c)
			}
		}
	})
	b.Run("WholeParse", func(b *testing.B) {
		for b.Loop() {
			for _, c := range chunks {
				_ = parseWhole(c, Options{Streaming: true}, nil)
			}
		}
	})
}

func BenchmarkCodeParts1000Lines(b *testing.B) {
	var sb strings.Builder
	var states []string
	var hlStates [][]Highlight
	for i := range 1000 {
		start := sb.Len()
		fmt.Fprintf(&sb, "func fn%d(x int) int { return x + %d }\n", i, i)
		states = append(states, sb.String())
		prev := []Highlight(nil)
		if len(hlStates) > 0 {
			prev = hlStates[len(hlStates)-1]
		}
		next := make([]Highlight, len(prev)+1)
		copy(next, prev)
		next[len(prev)] = Highlight{Start: start, End: start + 4}
		hlStates = append(hlStates, next)
	}

	b.Run("ChunkedCodeParts", func(b *testing.B) {
		for b.Loop() {
			var cp codeParts
			for i := range states {
				_ = cp.spans(states[i], hlStates[i])
			}
		}
	})
	b.Run("RebuildAllSpans", func(b *testing.B) {
		for b.Loop() {
			for i := range states {
				_ = codeSpans(states[i], hlStates[i])
			}
		}
	})
}
