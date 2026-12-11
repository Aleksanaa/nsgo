package richeditor

import (
	"encoding/json"
	"strings"
	"testing"
)

func kitSession(t *testing.T, c SessionConfig, extra ...Extension) *Session {
	t.Helper()
	c.Extensions = append(StarterKit(StarterOptions{}), TableKit(TableOptions{}), Mention(MentionOptions{Suggestion: SuggestionOptions{Class: "suggest", CaptureKeys: []string{"ArrowDown", "Enter"}}}))
	c.Extensions = append(c.Extensions, extra...)
	s, err := NewSession(c)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func typeAll(s *Session, text string) {
	for _, r := range text {
		s.TypeText(string(r), nil)
	}
}

func TestStarterKitTyping(t *testing.T) {
	s := kitSession(t, SessionConfig{})
	typeAll(s, "# Title")
	s.HandleKey("Enter")
	typeAll(s, "- one")
	s.HandleKey("Enter")
	typeAll(s, "two")
	s.HandleKey("Enter")
	s.HandleKey("Enter")
	typeAll(s, "a **bold** word")
	want := "# Title\n\n- one\n- two\n\na **bold** word\n"
	if got := s.Markdown(); got != want {
		t.Fatalf("got %q\nwant %q\ndoc %s", got, want, s.State().Doc)
	}
	if err := s.State().Doc.Check(); err != nil {
		t.Fatal(err)
	}
}

func TestDuplicateExtensionsAndPriority(t *testing.T) {
	if _, err := Build(Extension{Name: "a", Nodes: []NodeSpec{{Name: "doc", Content: "text*"}, {Name: "text"}}}, Extension{Name: "a"}); err == nil {
		t.Fatal("two extensions of one name")
	}
	var order []string
	app := Extension{Name: "app", Keys: func(*Schema) map[string]Command {
		return bind("Enter", func(*State, func(*Transaction)) bool {
			order = append(order, "app")
			return false
		})
	}}
	s := kitSession(t, SessionConfig{}, app)
	s.HandleKey("Enter")
	if len(order) != 1 {
		t.Fatal("an app's binding after the kit runs before it")
	}
}

func TestToggles(t *testing.T) {
	s := kitSession(t, SessionConfig{Markdown: "one\n"})
	if !s.RunNamed("toggleHeading", Attrs{"level": 2}) || !s.IsActive("heading", Attrs{"level": 2}) {
		t.Fatalf("heading: %s", s.State().Doc)
	}
	s.RunNamed("toggleHeading", Attrs{"level": 2})
	if s.IsActive("heading", nil) {
		t.Fatal("toggled off")
	}
	s.RunNamed("toggleBulletList", nil)
	if !s.IsActive("bulletList", nil) {
		t.Fatalf("list: %s", s.State().Doc)
	}
	s.RunNamed("toggleOrderedList", nil)
	if !s.IsActive("orderedList", nil) || s.IsActive("bulletList", nil) {
		t.Fatalf("converted: %s", s.State().Doc)
	}
	s.RunNamed("toggleOrderedList", nil)
	if s.IsActive("orderedList", nil) {
		t.Fatalf("lifted: %s", s.State().Doc)
	}
	s.RunNamed("toggleBlockquote", nil)
	if !s.IsActive("blockquote", nil) {
		t.Fatal("quote")
	}
	if s.Command("nope", nil) != nil {
		t.Fatal("an unknown command")
	}
}

func TestMarkdownRoundTrips(t *testing.T) {
	cases := []string{
		"# Title\n\nSome *em* and **strong** and `code` and ~~gone~~ text.\n",
		"- one\n- two\n  - nested\n\n1. first\n2. second\n",
		"- [x] done\n- [ ] todo\n",
		"> quoted\n>\n> twice\n",
		"```go\nfunc main() {}\n```\n",
		"[link](https://x.dev) here\n\n![pic](a.png)\n\n---\n\nend\n",
		"| a | b |\n| --- | --- |\n| c | d |\n",
	}
	for _, c := range cases {
		s := kitSession(t, SessionConfig{Markdown: c})
		if err := s.State().Doc.Check(); err != nil {
			t.Fatalf("%q: %v\n%s", c, err, s.State().Doc)
		}
		if got := s.Markdown(); strings.TrimSpace(got) != strings.TrimSpace(c) {
			t.Fatalf("got %q\nwant %q\ndoc %s", got, c, s.State().Doc)
		}
	}
	// A table a pipe table cannot hold goes as its HTML, and reads back.
	st := kitSession(t, SessionConfig{Markdown: "| a | b |\n| --- | --- |\n| c | d |\n"})
	if !st.Run(SetCellSelection(2, 2+st.State().Doc.Child(0).Child(0).Child(0).NodeSize())) || !st.Run(MergeCells) {
		t.Fatal("merge")
	}
	md := st.Markdown()
	if !strings.HasPrefix(md, "<table") {
		t.Fatalf("merged table as %q", md)
	}
	back := kitSession(t, SessionConfig{Markdown: md})
	if colspan(back.State().Doc.Child(0).Child(0).Child(0)) != 2 {
		t.Fatalf("read back %s", back.State().Doc)
	}
}

func TestJSONAndHTML(t *testing.T) {
	s := kitSession(t, SessionConfig{Markdown: "# T\n\n- [x] a **b**\n"})
	j := s.JSON()
	back, err := DocFromJSONString(s.State().Schema, j)
	if err != nil || !back.Eq(s.State().Doc) {
		t.Fatalf("%v\n%s\n%s", err, back, s.State().Doc)
	}
	h := kitSession(t, SessionConfig{HTML: s.HTML()})
	if h.JSON() != j {
		t.Fatalf("html read %s\nwant %s", h.JSON(), j)
	}
	bad := `{"type":"doc","content":[{"type":"nope"}]}`
	if _, err := DocFromJSONString(s.State().Schema, bad); err == nil {
		t.Fatal("an unknown type")
	}
	if _, err := DocFromJSONString(s.State().Schema, `{"type":"doc","content":[{"type":"text","text":"x"}]}`); err == nil {
		t.Fatal("content the schema refuses")
	}
}

func TestPasteAndCopy(t *testing.T) {
	s := kitSession(t, SessionConfig{Markdown: "ab\n"})
	s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, 2, 2)))
	s.Paste("x\ny", "")
	if got := s.Text(); got != "ax\n\nyb" {
		t.Fatalf("paste %q", got)
	}
	s = kitSession(t, SessionConfig{})
	s.Paste("# H\n\n- item\n", "")
	if got := s.Markdown(); got != "# H\n\n- item\n" {
		t.Fatalf("markdown paste %q %s", got, s.State().Doc)
	}
	s = kitSession(t, SessionConfig{})
	s.Paste("", "<p>a <b>b</b></p>")
	if got := s.Markdown(); got != "a **b**\n" {
		t.Fatalf("html paste %q", got)
	}
	s = kitSession(t, SessionConfig{Markdown: "one two\n"})
	s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, 1, 4)))
	text, html := s.Copy()
	if text != "one" || !strings.Contains(html, "one") {
		t.Fatalf("copy %q %q", text, html)
	}
	s.Paste("https://x.dev", "")
	if got := s.Markdown(); got != "[one](https://x.dev) two\n" {
		t.Fatalf("a URL over a selection: %q", got)
	}
	if text, _ := s.Cut(); text != "one" || s.Text() != " two" {
		t.Fatalf("cut %q %q", text, s.Text())
	}
}

func TestClipboardTextSerializer(t *testing.T) {
	config := SessionConfig{HTML: "<p>xa</p><p></p><p>by</p>"}
	selectLines := func(editor *Session) {
		state := editor.State()
		editor.Dispatch(state.Tr().SetSelection(TextSelectionAt(state.Doc, 2, 8)))
	}
	stock := kitSession(t, config)
	selectLines(stock)
	text, html := stock.Copy()
	if text != "a\n\n\n\nb" || html != "<p>a</p><p></p><p>b</p>" {
		t.Fatalf("default copy = %q, %q", text, html)
	}
	config.Plugins = []*Plugin{
		{Key: "lines", ClipboardTextSerializer: func(slice *Slice) string {
			return slice.Content.TextBetween(0, slice.Content.Size, "\n", "")
		}},
		{Key: "other", ClipboardTextSerializer: func(*Slice) string { return "other" }},
	}
	editor := kitSession(t, config)
	selectLines(editor)
	if text, copiedHTML := editor.Copy(); text != "a\n\nb" || copiedHTML != html {
		t.Fatalf("custom copy = %q, %q", text, copiedHTML)
	}
	if text, cutHTML := editor.Cut(); text != "a\n\nb" || cutHTML != html || editor.Text() != "xy" {
		t.Fatalf("custom cut = %q, %q; remaining text = %q", text, cutHTML, editor.Text())
	}
}

func TestAutolink(t *testing.T) {
	s := kitSession(t, SessionConfig{})
	typeAll(s, "see https://x.dev/a. ")
	if got := s.Markdown(); got != "see [https://x.dev/a](https://x.dev/a). \n" && got != "see [https://x.dev/a.](https://x.dev/a.) \n" {
		t.Fatalf("autolink %q", got)
	}
	if ls := FindLinks("(a.io) me@b.dev www.c.org, not.a.link"); len(ls) != 3 || ls[0].Href != "https://a.io" || ls[1].Href != "mailto:me@b.dev" {
		t.Fatalf("links %+v", ls)
	}
	if IsAllowedURI("javascript:alert(1)", nil) {
		t.Fatal("javascript: is refused")
	}
	if !IsAllowedURI("https://x", nil) || !IsAllowedURI("/rel", nil) {
		t.Fatal("ordinary links are allowed")
	}
}

func TestMentionSuggestion(t *testing.T) {
	s := kitSession(t, SessionConfig{})
	typeAll(s, "hi @al")
	st := SuggestionStateOf(s.State(), "mention")
	if st == nil || !st.Active || st.Query != "al" || st.From != 4 || st.To != 7 {
		t.Fatalf("state %+v", st)
	}
	if !s.HandleKey("ArrowDown") || SuggestionStateOf(s.State(), "mention").KeyCount != 1 {
		t.Fatal("a captured key")
	}
	if !s.RunNamed("insertMention", Attrs{"id": "1", "label": "Alice"}) {
		t.Fatal("insert")
	}
	if got := s.Text(); got != "hi @Alice " {
		t.Fatalf("text %q", got)
	}
	doc := s.State().Doc
	m := doc.Child(0).Child(1)
	if m.Type.Name != "mention" || m.NodeSize() != 1 {
		t.Fatalf("mention %s", doc)
	}
	if SuggestionStateOf(s.State(), "mention").Active {
		t.Fatal("still active after inserting")
	}
	typeAll(s, "@x")
	if !s.HandleKey("Escape") || SuggestionStateOf(s.State(), "mention").Active {
		t.Fatal("Escape dismisses")
	}
	typeAll(s, "y")
	if SuggestionStateOf(s.State(), "mention").Active {
		t.Fatal("dismissed stays dismissed while typing on")
	}
	typeAll(s, " @z")
	if !SuggestionStateOf(s.State(), "mention").Active {
		t.Fatal("a new trigger is active")
	}
}

func TestCharacterCount(t *testing.T) {
	s := kitSession(t, SessionConfig{}, CharacterCount(CharacterCountOptions{Limit: 3}))
	typeAll(s, "abcde")
	if got := s.Text(); got != "abc" {
		t.Fatalf("typed past the limit: %q", got)
	}
	s = kitSession(t, SessionConfig{}, CharacterCount(CharacterCountOptions{Limit: 3}))
	s.Paste("abcdefg", "")
	if got := s.Text(); got != "abc" {
		t.Fatalf("paste %q", got)
	}
	if Characters(s.State(), false) != 3 || Words(s.State()) != 1 {
		t.Fatal("counts")
	}
}

func TestMoves(t *testing.T) {
	s := kitSession(t, SessionConfig{Markdown: "a😀 word\n\nnext\n"})
	s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, 2, 2)))
	s.MoveChar(1, false)
	if got := s.State().Selection.Head(); got != 4 {
		t.Fatalf("over a surrogate pair: %d", got)
	}
	s.MoveChar(-1, false)
	if got := s.State().Selection.Head(); got != 2 {
		t.Fatalf("back: %d", got)
	}
	s.MoveWord(1, false)
	if got := s.State().Selection.Head(); got != 4 {
		t.Fatalf("to the emoji's end: %d", got)
	}
	s.MoveWord(1, false)
	if got := s.State().Selection.Head(); got != 9 {
		t.Fatalf("word: %d", got)
	}
	s.MoveChar(1, false)
	if got := s.State().Selection.Head(); got != 11 {
		t.Fatalf("to the next block: %d", got)
	}
	s.MoveChar(-1, true)
	if s.State().Selection.Empty() {
		t.Fatal("extended")
	}
}

func TestTrailingNodeAndTables(t *testing.T) {
	s := kitSession(t, SessionConfig{})
	if !s.RunNamed("insertTable", Attrs{"rows": 2, "cols": 2, "withHeaderRow": true}) {
		t.Fatal("insert")
	}
	doc := s.State().Doc
	if doc.Child(0).Type.Name != "table" || doc.LastChild().Type.Name != "paragraph" {
		t.Fatalf("doc %s", doc)
	}
	if !isInTable(s.State()) {
		t.Fatalf("the selection left the table: %T", s.State().Selection)
	}
	typeAll(s, "x")
	s.HandleKey("Tab")
	typeAll(s, "y")
	if got := doc.Child(0).Child(0).Child(0).Type.Name; got != "tableHeader" {
		t.Fatal(got)
	}
	if got := grid(s.State().Doc.Child(0)); len(got[0]) != 2 || got[0][0] != "x" || got[0][1] != "y" {
		t.Fatalf("grid %v", got)
	}
}

func TestTableSpanClampedAndValidated(t *testing.T) {
	t.Run("paste huge colspan", func(t *testing.T) {
		s := kitSession(t, SessionConfig{})
		s.Paste("", `<table><tr><td colspan="1000000">x</td></tr><tr><td>y</td></tr></table>`)
		if err := s.State().Doc.Check(); err != nil {
			t.Fatalf("doc.Check: %v", err)
		}
		tbl := s.State().Doc.Child(0)
		if tbl.Type.Name != "table" {
			t.Fatalf("expected table, got %s", tbl.Type.Name)
		}
		m := TableMapOf(tbl)
		if m.Width != maxTableSpan || m.Height != 2 {
			t.Fatalf("table map = %dx%d, want %dx2", m.Width, m.Height, maxTableSpan)
		}
	})

	t.Run("paste huge rowspan", func(t *testing.T) {
		s := kitSession(t, SessionConfig{})
		s.Paste("", `<table><tr><td rowspan="1000000">x</td></tr><tr><td>y</td></tr></table>`)
		if err := s.State().Doc.Check(); err != nil {
			t.Fatalf("doc.Check: %v", err)
		}
		tbl := s.State().Doc.Child(0)
		m := TableMapOf(tbl)
		if m.Width > maxTableSpan || m.Height > maxTableSpan {
			t.Fatalf("table map = %dx%d exceeds limit %d", m.Width, m.Height, maxTableSpan)
		}
	})

	t.Run("paste overflowing colspan", func(t *testing.T) {
		s := kitSession(t, SessionConfig{})
		s.Paste("", `<table><tr><td colspan="999999999999999999999999999999">x</td></tr><tr><td>y</td></tr></table>`)
		if err := s.State().Doc.Check(); err != nil {
			t.Fatalf("doc.Check: %v", err)
		}
		m := TableMapOf(s.State().Doc.Child(0))
		if m.Width > maxTableSpan || m.Height != 2 {
			t.Fatalf("table map = %dx%d, want width <= %d and height 2", m.Width, m.Height, maxTableSpan)
		}
	})

	t.Run("JSON rejects out-of-range spans", func(t *testing.T) {
		s := kitSession(t, SessionConfig{})
		schema := s.State().Schema
		badCases := []struct {
			name string
			json string
		}{
			{"huge colspan", `{"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"colspan":1000000},"content":[{"type":"paragraph"}]}]}]}]}`},
			{"zero colspan", `{"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"colspan":0},"content":[{"type":"paragraph"}]}]}]}]}`},
			{"negative colspan", `{"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"colspan":-2},"content":[{"type":"paragraph"}]}]}]}]}`},
			{"fractional colspan", `{"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"colspan":1.5},"content":[{"type":"paragraph"}]}]}]}]}`},
			{"string colspan", `{"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"colspan":"2"},"content":[{"type":"paragraph"}]}]}]}]}`},
			{"huge rowspan", `{"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"rowspan":1000000},"content":[{"type":"paragraph"}]}]}]}]}`},
			{"zero rowspan", `{"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"rowspan":0},"content":[{"type":"paragraph"}]}]}]}]}`},
			{"null rowspan", `{"type":"doc","content":[{"type":"table","content":[{"type":"tableRow","content":[{"type":"tableCell","attrs":{"rowspan":null},"content":[{"type":"paragraph"}]}]}]}]}`},
		}
		for _, tc := range badCases {
			if _, err := DocFromJSONString(schema, tc.json); err == nil {
				t.Errorf("%s: DocFromJSONString accepted invalid span", tc.name)
			}
			var raw map[string]any
			if err := json.Unmarshal([]byte(tc.json), &raw); err != nil {
				t.Fatalf("%s: unmarshal: %v", tc.name, err)
			}
			if _, err := NodeFromJSON(schema, raw); err == nil {
				t.Errorf("%s: NodeFromJSON accepted invalid span", tc.name)
			}
		}

		// doc.Check agrees on nodes built in code.
		badDoc := schema.Node("doc", nil,
			schema.Node("table", nil,
				schema.Node("tableRow", nil,
					schema.Node("tableCell", Attrs{"colspan": maxTableSpan + 1}, schema.Node("paragraph", nil)),
				),
			),
		)
		if err := badDoc.Check(); err == nil {
			t.Fatal("doc.Check accepted colspan past maxTableSpan")
		}
	})

	t.Run("ordinary spans round-trip", func(t *testing.T) {
		src := `<table><tbody><tr><th colspan="2"><p>head</p></th></tr><tr><td><p>a</p></td><td><p>b</p></td></tr></tbody></table>`
		s := kitSession(t, SessionConfig{HTML: src})
		if err := s.State().Doc.Check(); err != nil {
			t.Fatalf("doc.Check: %v", err)
		}
		if got := s.HTML(); got != src {
			t.Fatalf("HTML = %q, want %q", got, src)
		}
		back, err := DocFromJSONString(s.State().Schema, s.JSON())
		if err != nil || !back.Eq(s.State().Doc) {
			t.Fatalf("JSON round-trip: err=%v doc=%s", err, back)
		}
		md := kitSession(t, SessionConfig{Markdown: s.Markdown()})
		if colspan(md.State().Doc.Child(0).Child(0).Child(0)) != 2 {
			t.Fatalf("Markdown round-trip lost colspan: %s", md.State().Doc)
		}
	})
}

func TestLinkHrefValidationAndSafeReaders(t *testing.T) {
	var opened []string
	exts := StarterKit(StarterOptions{
		Link: LinkOptions{
			Open: func(href string) { opened = append(opened, href) },
		},
	})
	built, err := Build(exts...)
	if err != nil {
		t.Fatal(err)
	}
	schema := built.Schema

	t.Run("JSON rejects non-string href", func(t *testing.T) {
		badCases := []struct {
			name string
			json string
		}{
			{"null", `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"hi","marks":[{"type":"link","attrs":{"href":null}}]}]}]}`},
			{"number", `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"hi","marks":[{"type":"link","attrs":{"href":42}}]}]}]}`},
			{"object", `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"hi","marks":[{"type":"link","attrs":{"href":{"url":"https://x.dev"}}}]}]}]}`},
			{"bool", `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"hi","marks":[{"type":"link","attrs":{"href":true}}]}]}]}`},
		}
		for _, tc := range badCases {
			if _, err := DocFromJSONString(schema, tc.json); err == nil {
				t.Errorf("%s: DocFromJSONString accepted non-string href", tc.name)
			}
			var raw map[string]any
			if err := json.Unmarshal([]byte(tc.json), &raw); err != nil {
				t.Fatalf("%s: unmarshal: %v", tc.name, err)
			}
			if _, err := NodeFromJSON(schema, raw); err == nil {
				t.Errorf("%s: NodeFromJSON accepted non-string href", tc.name)
			}
			if _, err := NewSession(SessionConfig{Extensions: exts, JSON: tc.json}); err == nil {
				t.Errorf("%s: NewSession accepted non-string href", tc.name)
			}
		}
	})

	t.Run("programmatic non-string href does not panic", func(t *testing.T) {
		for _, badHref := range []any{nil, 42, map[string]any{"a": 1}} {
			opened = nil
			mark := schema.Mark("link", Attrs{"href": badHref})
			doc := schema.Node("doc", nil, schema.Node("paragraph", nil, schema.Text("hi", mark)))
			if err := doc.Check(); err == nil {
				t.Fatalf("doc.Check accepted href %#v", badHref)
			}
			if got := WriteHTML(doc); !strings.Contains(got, "hi") {
				t.Fatalf("WriteHTML(%#v) = %q", badHref, got)
			}
			if got := WriteMarkdown(doc); !strings.Contains(got, "hi") {
				t.Fatalf("WriteMarkdown(%#v) = %q", badHref, got)
			}
			st, err := NewState(StateConfig{
				Schema:    schema,
				Doc:       doc,
				Selection: TextSelectionAt(doc, 1, 3),
				Plugins:   built.Plugins,
			})
			if err != nil {
				t.Fatalf("NewState: %v", err)
			}
			s := &Session{state: st, editable: true}
			text, htmlOut := s.Copy()
			if text != "hi" || !strings.Contains(htmlOut, "hi") {
				t.Fatalf("Copy(%#v) = %q, %q", badHref, text, htmlOut)
			}
			for _, p := range s.State().Plugins {
				if p.HandleClick != nil {
					p.HandleClick(s, 1, 1, true)
				}
			}
			if len(opened) != 0 {
				t.Fatalf("Mod-click opened %v for non-string href %#v", opened, badHref)
			}
		}
	})

	t.Run("valid string href works as before", func(t *testing.T) {
		opened = nil
		validJSON := `{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"hi","marks":[{"type":"link","attrs":{"href":"https://x.dev"}}]}]}]}`
		s, err := NewSession(SessionConfig{Extensions: exts, JSON: validJSON})
		if err != nil {
			t.Fatalf("NewSession: %v", err)
		}
		if got := s.HTML(); got != `<p><a href="https://x.dev">hi</a></p>` {
			t.Fatalf("HTML = %q", got)
		}
		if got := s.Markdown(); got != "[hi](https://x.dev)\n" {
			t.Fatalf("Markdown = %q", got)
		}
		s.Dispatch(s.State().Tr().SetSelection(TextSelectionAt(s.State().Doc, 1, 3)))
		text, htmlOut := s.Copy()
		if text != "hi" || htmlOut != `<p><a href="https://x.dev">hi</a></p>` {
			t.Fatalf("Copy = %q, %q", text, htmlOut)
		}
		clicked := false
		for _, p := range s.State().Plugins {
			if p.HandleClick != nil && p.HandleClick(s, 1, 1, true) {
				clicked = true
				break
			}
		}
		if !clicked || len(opened) != 1 || opened[0] != "https://x.dev" {
			t.Fatalf("Mod-click: clicked=%v opened=%v", clicked, opened)
		}
	})
}

func TestLinkOpenRefusesDisallowedSchemes(t *testing.T) {
	clickHref := func(href string, protocols []string) (clicked bool, opened []string) {
		exts := StarterKit(StarterOptions{
			Link: LinkOptions{
				Protocols: protocols,
				Open:      func(u string) { opened = append(opened, u) },
			},
		})
		s, err := NewSession(SessionConfig{Extensions: exts, HTML: `<p><a href="` + href + `">hi</a></p>`})
		if err != nil {
			t.Fatalf("NewSession(%q): %v", href, err)
		}
		for _, p := range s.State().Plugins {
			if p.HandleClick != nil && p.HandleClick(s, 1, 1, true) {
				clicked = true
				break
			}
		}
		return clicked, opened
	}

	for _, bad := range []string{
		"search-ms:query=invoice",
		"ms-msdt:/id",
		"ms-officecmd:foo",
		"smb://attacker.example/share",
		"javascript:alert(1)",
		"JavaScript:alert(1)",
		"file:///etc/passwd",
		"slack://open",
	} {
		if clicked, opened := clickHref(bad, nil); clicked || len(opened) != 0 {
			t.Errorf("Mod-click on %q: clicked=%v opened=%v, want blocked", bad, clicked, opened)
		}
	}

	for _, good := range []string{
		"https://nsgo.dev",
		"HTTPS://nsgo.dev/docs",
		"mailto:ada@nsgo.dev",
		"tel:+15550100",
	} {
		if clicked, opened := clickHref(good, nil); !clicked || len(opened) != 1 || opened[0] != good {
			t.Errorf("Mod-click on %q: clicked=%v opened=%v, want [%q]", good, clicked, opened, good)
		}
	}

	if clicked, opened := clickHref("slack://open", []string{"slack"}); !clicked || len(opened) != 1 || opened[0] != "slack://open" {
		t.Errorf("Mod-click on opt-in slack://open: clicked=%v opened=%v", clicked, opened)
	}
}
