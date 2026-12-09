package chat

import (
	"slices"
	"strings"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDraftModelAndDocOperations(t *testing.T) {
	fileTok := Token{ID: "f1", Label: "main.go", Kind: "file"}
	agentTok := Token{ID: "a1", Label: "reviewer", Kind: "agent"}

	if got := fileTok.AccessibleLabel(); got != "main.go, file" {
		t.Fatalf("AccessibleLabel = %q", got)
	}
	if got := (Token{Label: "notes"}).AccessibleLabel(); got != "notes" {
		t.Fatalf("label-only AccessibleLabel = %q", got)
	}
	if got := (Token{Kind: "quote"}).AccessibleLabel(); got != "quote" {
		t.Fatalf("kind-only AccessibleLabel = %q", got)
	}

	raw := Draft{Runs: []Run{
		TextRun(""),
		TextRun("compare "),
		TextRun("this "),
		TokenRun(fileTok),
		TextRun(""),
		TextRun(" with "),
		TokenRun(agentTok),
	}}
	norm := raw.Normalized()
	want := Draft{Runs: []Run{
		TextRun("compare this "),
		TokenRun(fileTok),
		TextRun(" with "),
		TokenRun(agentTok),
	}}
	if !norm.Equal(want) {
		t.Fatalf("normalized %+v != want %+v", norm, want)
	}
	if got := norm.Text(); got != "compare this main.go with reviewer" {
		t.Fatalf("Text() = %q", got)
	}
	if got := norm.Tokens(); !slices.Equal(got, []Token{fileTok, agentTok}) {
		t.Fatalf("Tokens() = %+v", got)
	}
	if !DraftText("").Empty() || !DraftText("   \n\t").Blank() || DraftText("   ").Empty() {
		t.Fatal("empty/blank checks failed on text drafts")
	}
	tokOnly := Draft{Runs: []Run{TokenRun(fileTok)}}
	if tokOnly.Empty() || tokOnly.Blank() {
		t.Fatal("a token-only draft must be neither empty nor blank")
	}

	// Verify UTF-16 offset stepping across emoji (surrogate pair) and tokens.
	var doc tokenDoc
	doc.setDraft(Draft{Runs: []Run{TextRun("😀"), TokenRun(fileTok), TextRun("ok")}})
	if got := doc.len(); got != 5 { // 2 (emoji) + 1 (token) + 2 ("ok")
		t.Fatalf("doc.len() = %d, want 5", got)
	}
	if got := doc.nextPos(0); got != 2 {
		t.Fatalf("nextPos(0) over emoji = %d, want 2", got)
	}
	if got := doc.nextPos(2); got != 3 {
		t.Fatalf("nextPos(2) over token = %d, want 3", got)
	}
	if got := doc.prevPos(3); got != 2 {
		t.Fatalf("prevPos(3) over token = %d, want 2", got)
	}
	if got := doc.prevPos(2); got != 0 {
		t.Fatalf("prevPos(2) over emoji = %d, want 0", got)
	}
	if got := doc.sliceText(0, 5); got != "😀main.gook" {
		t.Fatalf("sliceText = %q", got)
	}
	if got := doc.sliceText(2, 3); got != "main.go" {
		t.Fatalf("sliceText(token) = %q", got)
	}
	// Replace between emoji and token.
	caret := doc.replace(2, 2, TextRun(" "))
	if caret != 3 || doc.draft().Text() != "😀 main.gook" {
		t.Fatalf("after insert before token: caret=%d text=%q", caret, doc.draft().Text())
	}
	// Delete token whole.
	caret = doc.replace(3, 4)
	if caret != 3 || doc.draft().Text() != "😀 ok" || len(doc.draft().Tokens()) != 0 {
		t.Fatalf("after deleting token: caret=%d draft=%+v", caret, doc.draft())
	}
}

type tokenStage struct {
	draft     *core.Signal[Draft]
	submitted []Draft
	changes   int
	sends     int
	sel       core.TextRange
	clipboard string
}

func startTokenComposer(t *testing.T, e core.Environment, more ...func(*Composer)) (*nsgotest.App, *tokenStage) {
	t.Helper()
	s := &tokenStage{}
	files := []Suggestion{
		{ID: "f-main", Label: "main.go", Detail: "cmd/", Icon: lucide.FileText, Token: &Token{ID: "f-main", Label: "main.go", Kind: "file"}},
		{ID: "f-readme", Label: "README.md", Icon: lucide.FileText, Token: &Token{ID: "f-readme", Label: "README.md", Kind: "file"}},
	}
	agents := []Suggestion{
		{ID: "a-rev", Label: "reviewer", Icon: lucide.Bot},
		{ID: "a-plan", Label: "planner", Icon: lucide.Bot},
	}
	matching := func(rows []Suggestion) func(string) []Suggestion {
		return func(q string) []Suggestion {
			var out []Suggestion
			for _, row := range rows {
				if strings.HasPrefix(strings.ToLower(row.Label), strings.ToLower(q)) {
					out = append(out, row)
				}
			}
			return out
		}
	}
	app := start(t, e, func(cx *core.Scope) core.Node {
		s.draft = core.NewSignalFunc(cx, Draft{}, Draft.Equal)
		c := Composer{
			Tokens: s.draft.Get,
			OnTokensChange: func(d Draft) {
				s.changes++
				s.draft.Set(d)
			},
			Label:        "Message",
			Placeholder:  "Ask anything…",
			SendLabel:    "Send",
			StopLabel:    "Stop",
			SuggestLabel: "Files",
			Suggest:      matching(files),
			Triggers: []Trigger{
				{
					Text:    "#",
					Label:   "Agents",
					Suggest: matching(agents),
					OnAcceptRun: func(row Suggestion, _ int) Run {
						if row.ID == "a-plan" {
							return Run{} // remove trigger and query without inserting
						}
						return TokenRun(Token{ID: row.ID, Label: row.Label, Kind: "agent"})
					},
				},
				{
					Text:  "$",
					Label: "Snippets",
					Suggest: matching([]Suggestion{
						{ID: "s1", Label: "plain", Insert: "plain-text"},
					}),
				},
			},
			OnSelectionChange: func(r core.TextRange) { s.sel = r },
			OnSubmit: func(d Draft) {
				s.submitted = append(s.submitted, d)
				s.draft.Set(Draft{})
			},
			OnSend: func() { s.sends++ },
		}
		for _, fn := range more {
			fn(&c)
		}
		return c
	})
	return app, s
}

// TestComposerTokenSuggestStepDeleteUndo verifies the full inline token
// lifecycle: inserting a chip via Suggest and Trigger.OnAcceptRun, arrow keys
// stepping over chips atomically, Backspace/Delete removing a chip whole, and
// undo/redo restoring it.
func TestComposerTokenSuggestStepDeleteUndo(t *testing.T) {
	app, s := startTokenComposer(t, desktopEnv)
	app.Find("text:Ask anything…")

	app.Type("id:composer", "compare @ma")
	app.Find("role:listbox Files")
	if !app.Find("role:combobox Message").Props.Expanded {
		t.Fatal("editor is not expanded while suggestions show")
	}
	changes := s.changes
	app.Key("enter")
	if app.Exists("id:composer-suggestions") || app.Find("role:combobox Message").Props.Expanded {
		t.Fatal("suggestions stayed open after accepting a token")
	}
	if s.changes != changes+1 || len(s.submitted) != 0 {
		t.Fatalf("changes delta %d, submitted %d", s.changes-changes, len(s.submitted))
	}
	if app.Exists("text:Ask anything…") {
		t.Fatal("placeholder stayed visible with a token")
	}
	// Chip renders inline with accessible label "<Label>, <Kind>".
	chip := app.Find("label:main.go, file")
	if chip == nil {
		t.Fatal("inline chip missing")
	}

	wantAfterFirst := Draft{Runs: []Run{
		TextRun("compare "),
		TokenRun(Token{ID: "f-main", Label: "main.go", Kind: "file"}),
	}}
	if got := s.draft.GetUntracked(); !got.Equal(wantAfterFirst) {
		t.Fatalf("draft = %+v, want %+v", got, wantAfterFirst)
	}
	// Caret stands immediately after the chip (offset 9: 8 chars + 1 token).
	if s.sel != (core.TextRange{Start: 9, End: 9}) {
		t.Fatalf("selection after token insert = %v, want 9..9", s.sel)
	}

	// Left arrow steps over the whole chip in a single keystroke.
	app.Key("left")
	if s.sel != (core.TextRange{Start: 8, End: 8}) {
		t.Fatalf("selection after Left over chip = %v, want 8..8", s.sel)
	}
	// Right arrow steps back over the whole chip in a single keystroke.
	app.Key("right")
	if s.sel != (core.TextRange{Start: 9, End: 9}) {
		t.Fatalf("selection after Right over chip = %v, want 9..9", s.sel)
	}

	// Backspace deletes the whole token in one keystroke.
	app.Key("backspace")
	if got := s.draft.GetUntracked(); !got.Equal(DraftText("compare ")) {
		t.Fatalf("after Backspace draft = %+v, want %q", got, "compare ")
	}
	if app.Exists("label:main.go, file") {
		t.Fatal("deleted chip still rendered")
	}

	// Undo restores the deleted token and its caret.
	app.Key("mod+z")
	if got := s.draft.GetUntracked(); !got.Equal(wantAfterFirst) {
		t.Fatalf("after Undo draft = %+v, want %+v", got, wantAfterFirst)
	}
	app.Find("label:main.go, file")
	if s.sel != (core.TextRange{Start: 9, End: 9}) {
		t.Fatalf("selection after Undo = %v, want 9..9", s.sel)
	}

	// Redo deletes it again, then Undo brings it back.
	app.Key("mod+shift+z")
	if got := s.draft.GetUntracked(); !got.Equal(DraftText("compare ")) {
		t.Fatalf("after Redo draft = %+v", got)
	}
	app.Key("mod+z")
	if got := s.draft.GetUntracked(); !got.Equal(wantAfterFirst) {
		t.Fatalf("after second Undo draft = %+v", got)
	}

	// Forward Delete right before the chip deletes it whole, and Undo restores it.
	app.Key("left")
	app.Key("delete")
	if got := s.draft.GetUntracked(); !got.Equal(DraftText("compare ")) {
		t.Fatalf("after Delete draft = %+v", got)
	}
	app.Key("mod+z")
	if got := s.draft.GetUntracked(); !got.Equal(wantAfterFirst) {
		t.Fatalf("after Undo of Delete draft = %+v", got)
	}
}

// TestComposerTokenOnSubmitOrder verifies that OnSubmit receives text runs and
// inline tokens in exact order, including Trigger.OnAcceptRun returning tokens,
// text or empty runs, and that a token-only draft can be sent.
func TestComposerTokenOnSubmitOrder(t *testing.T) {
	app, s := startTokenComposer(t, desktopEnv)
	app.Type("id:composer", "compare @ma")
	app.Key("enter")
	app.Type("id:composer", " with what #rev")
	app.Key("enter")
	// Trigger.OnAcceptRun returning empty Run removes "#pl" cleanly.
	app.Type("id:composer", " #pl")
	app.Key("enter")
	// Plain text trigger still inserts text.
	app.Type("id:composer", "$pl")
	app.Key("tab")
	app.Type("id:composer", " now")

	// Submit via Return on desktop.
	app.Key("enter")
	if len(s.submitted) != 1 || s.sends != 1 {
		t.Fatalf("submitted=%d sends=%d", len(s.submitted), s.sends)
	}
	want := Draft{Runs: []Run{
		TextRun("compare "),
		TokenRun(Token{ID: "f-main", Label: "main.go", Kind: "file"}),
		TextRun(" with what "),
		TokenRun(Token{ID: "a-rev", Label: "reviewer", Kind: "agent"}),
		TextRun(" plain-text now"),
	}}
	if !s.submitted[0].Equal(want) {
		t.Fatalf("submitted = %+v, want %+v", s.submitted[0], want)
	}
	if !s.draft.GetUntracked().Empty() {
		t.Fatalf("draft not cleared on submit: %+v", s.draft.GetUntracked())
	}

	// A draft holding only a quoted selection chip is sendable via Send button.
	quote := Token{ID: "q-1", Label: "func main()", Kind: "quote"}
	app.Post(func() { s.draft.Set(Draft{Runs: []Run{TokenRun(quote)}}) })
	app.Settle()
	app.Find("label:func main(), quote")
	app.Press("role:button Send")
	if len(s.submitted) != 2 || !s.submitted[1].Equal(Draft{Runs: []Run{TokenRun(quote)}}) {
		t.Fatalf("second submit = %+v", s.submitted)
	}
}

// TestComposerTokenCopyCutPaste verifies that copying across chips yields their
// Labels in order, pressing a chip selects it atomically, cutting removes it
// and copies its Label, and PasteBehavior is respected.
func TestComposerTokenCopyCutPaste(t *testing.T) {
	app, s := startTokenComposer(t, desktopEnv)
	app.Post(func() {
		s.draft.Set(Draft{Runs: []Run{
			TextRun("compare "),
			TokenRun(Token{ID: "f-main", Label: "main.go", Kind: "file"}),
			TextRun(" with "),
			TokenRun(Token{ID: "a-rev", Label: "reviewer", Kind: "agent"}),
		}})
	})
	app.Settle()
	app.Focus("id:composer")
	app.Key("mod+a")
	app.Key("mod+c")
	if got := app.Clipboard; got != "compare main.go with reviewer" {
		t.Fatalf("copy all = %q, want %q", got, "compare main.go with reviewer")
	}

	// Pressing a chip selects that chip whole; copying yields its label,
	// cutting removes the whole chip, and undo restores it.
	app.Press("label:main.go, file")
	if s.sel != (core.TextRange{Start: 8, End: 9}) {
		t.Fatalf("selection after pressing chip = %v, want 8..9", s.sel)
	}
	app.Key("mod+c")
	if got := app.Clipboard; got != "main.go" {
		t.Fatalf("copy chip = %q, want main.go", got)
	}
	app.Key("mod+x")
	if got := s.draft.GetUntracked().Text(); got != "compare  with reviewer" {
		t.Fatalf("after cut = %q", got)
	}
	app.Key("mod+z")
	if got := s.draft.GetUntracked().Text(); got != "compare main.go with reviewer" {
		t.Fatalf("after undo cut = %q", got)
	}

	// Paste inserts text at caret by default.
	app.Key("right")
	app.Paste("id:composer", core.PasteEvent{Text: "!"})
	if got := s.draft.GetUntracked().Text(); got != "compare main.go! with reviewer" {
		t.Fatalf("after paste = %q", got)
	}

	// PasteReport forwards OnPaste without mutating the token draft.
	var reported []string
	app2, s2 := startTokenComposer(t, desktopEnv, func(c *Composer) {
		c.PasteBehavior = core.PasteReport
		c.OnPaste = func(ev core.PasteEvent) { reported = append(reported, ev.Text) }
	})
	app2.Post(func() { s2.draft.Set(Draft{Runs: []Run{TokenRun(Token{ID: "f1", Label: "a.go", Kind: "file"})}}) })
	app2.Settle()
	app2.Paste("id:composer", core.PasteEvent{Text: "big log"})
	if !slices.Equal(reported, []string{"big log"}) || s2.draft.GetUntracked().Text() != "a.go" {
		t.Fatalf("PasteReport: reported=%q draft=%q", reported, s2.draft.GetUntracked().Text())
	}
}

// TestComposerTokenIMECompositionAcrossPlatforms checks IME composition before,
// between and after inline chips, composition cancellation, composition while a
// Suggest list is open, and Undo of a committed composition across macOS,
// Windows, Linux, iOS and Android environments.
func TestComposerTokenIMECompositionAcrossPlatforms(t *testing.T) {
	envs := []struct {
		name string
		env  core.Environment
	}{
		{"macos", core.Environment{OS: core.OSMacOS, Idiom: core.IdiomDesktop, Locale: "zh-Hans"}},
		{"windows", core.Environment{OS: core.OSWindows, Idiom: core.IdiomDesktop, Locale: "zh-Hans"}},
		{"linux", core.Environment{OS: core.OSLinux, Idiom: core.IdiomDesktop, Locale: "zh-Hans"}},
		{"ios", core.Environment{OS: core.OSIOS, Idiom: core.IdiomPhone, Locale: "zh-Hans"}},
		{"android", core.Environment{OS: core.OSAndroid, Idiom: core.IdiomPhone, Locale: "zh-Hans"}},
	}
	fTok := Token{ID: "f-main", Label: "main.go", Kind: "file"}
	aTok := Token{ID: "a-rev", Label: "reviewer", Kind: "agent"}

	for _, tc := range envs {
		t.Run(tc.name, func(t *testing.T) {
			app, s := startTokenComposer(t, tc.env)
			app.Post(func() {
				s.draft.Set(Draft{Runs: []Run{TokenRun(fTok), TokenRun(aTok)}})
			})
			app.Settle()
			app.Focus("id:composer")

			// 1. Compose AFTER the last chip: document waits until commit.
			app.Compose("id:composer", "duibi")
			if got := s.draft.GetUntracked(); !got.Equal(Draft{Runs: []Run{TokenRun(fTok), TokenRun(aTok)}}) {
				t.Fatalf("draft mutated during composition: %+v", got)
			}
			app.Commit("id:composer", "对比")
			wantAfter := Draft{Runs: []Run{TokenRun(fTok), TokenRun(aTok), TextRun("对比")}}
			if got := s.draft.GetUntracked(); !got.Equal(wantAfter) {
				t.Fatalf("after commit after chip: %+v, want %+v", got, wantAfter)
			}
			// Undo removes the committed composition as one step without harming chips.
			app.Key("mod+z")
			if got := s.draft.GetUntracked(); !got.Equal(Draft{Runs: []Run{TokenRun(fTok), TokenRun(aTok)}}) {
				t.Fatalf("after undo composition: %+v", got)
			}

			// 2. Compose BETWEEN the two chips.
			app.Key("left") // caret between fTok (0..1) and aTok (1..2)
			if s.sel != (core.TextRange{Start: 1, End: 1}) {
				t.Fatalf("caret between chips = %v, want 1..1", s.sel)
			}
			app.Compose("id:composer", "he")
			app.Commit("id:composer", "和")
			wantMid := Draft{Runs: []Run{TokenRun(fTok), TextRun("和"), TokenRun(aTok)}}
			if got := s.draft.GetUntracked(); !got.Equal(wantMid) {
				t.Fatalf("after commit between chips: %+v, want %+v", got, wantMid)
			}

			// 3. Compose BEFORE the first chip.
			app.Key("left") // before "和" (pos 1)
			app.Key("left") // before fTok (pos 0)
			if s.sel != (core.TextRange{Start: 0, End: 0}) {
				t.Fatalf("caret before first chip = %v, want 0..0", s.sel)
			}
			app.Compose("id:composer", "kan")
			app.Commit("id:composer", "看")
			wantStart := Draft{Runs: []Run{TextRun("看"), TokenRun(fTok), TextRun("和"), TokenRun(aTok)}}
			if got := s.draft.GetUntracked(); !got.Equal(wantStart) {
				t.Fatalf("after commit before chip: %+v, want %+v", got, wantStart)
			}

			// 4. Cancelled composition leaves chips and text untouched.
			app.Compose("id:composer", "cancelme")
			app.Compose("id:composer", "")
			if got := s.draft.GetUntracked(); !got.Equal(wantStart) {
				t.Fatalf("cancelled composition changed draft: %+v", got)
			}

			// 5. Software keyboard Backspace on empty sink deletes chip whole.
			app.Key("right") // step over fTok -> pos 2
			app.KeyPress("id:composer", "Backspace")
			wantDel := Draft{Runs: []Run{TextRun("看和"), TokenRun(aTok)}}
			if got := s.draft.GetUntracked(); !got.Equal(wantDel) {
				t.Fatalf("software Backspace over chip = %+v, want %+v", got, wantDel)
			}
			app.Key("mod+z")
			if got := s.draft.GetUntracked(); !got.Equal(wantStart) {
				t.Fatalf("undo software Backspace = %+v, want %+v", got, wantStart)
			}

			// 6. Composition while a Suggest list is open keeps keys out of the list.
			app.Key("end")
			app.Type("id:composer", " @ma")
			app.Find("role:listbox Files")
			app.Compose("id:composer", "ni")
			app.Key("escape")
			if !app.Exists("id:composer-suggestions") {
				t.Fatal("SuggestList took Escape while an input method was composing")
			}
			app.Compose("id:composer", "")
			app.Key("escape")
			if app.Exists("id:composer-suggestions") {
				t.Fatal("Escape after composition did not close SuggestList")
			}

			// 7. On macOS/iOS, Cocoa deleteBackward: text command deletes a whole chip.
			if tc.env.OS == core.OSMacOS || tc.env.OS == core.OSIOS {
				app.Post(func() { s.draft.Set(wantStart) })
				app.Settle()
				app.Focus("id:composer")
				app.Key("home")
				app.Key("right") // after "看"
				app.Key("right") // after fTok
				app.TextCommand("id:composer", "deleteBackward:")
				if got := s.draft.GetUntracked(); !got.Equal(wantDel) {
					t.Fatalf("TextCommand deleteBackward: = %+v, want %+v", got, wantDel)
				}
			}
		})
	}
}

// TestComposerTokenAccessibilityAndCustomRender verifies screen-reader labels
// on inline chips (default and custom) and custom RenderToken selection state.
func TestComposerTokenAccessibilityAndCustomRender(t *testing.T) {
	// Default chip hides its inner visual text from assistive technology so the
	// chip reads once as "<Label>, <Kind>".
	appDef, _ := startTokenComposer(t, desktopEnv)
	appDef.Type("id:composer", "@ma")
	appDef.Key("enter")
	chip := appDef.Find("label:main.go, file")
	if chip.Props.Accessible != core.AccessibleYes {
		t.Fatalf("default chip Accessible = %v, want AccessibleYes", chip.Props.Accessible)
	}
	hidden := false
	for v := appDef.Find("text:main.go"); v != nil && v != chip; v = v.Parent {
		if v.Props.ElementsHidden {
			hidden = true
			break
		}
	}
	if !hidden {
		t.Fatal("inner chip text is not hidden behind the chip's accessible label")
	}

	selectedSeen := false
	app, s := startTokenComposer(t, desktopEnv, func(c *Composer) {
		c.RenderToken = func(_ *core.Scope, tok Token, selected bool) core.Node {
			if selected {
				selectedSeen = true
			}
			return core.Text{Content: "[" + tok.Kind + ":" + tok.Label + "]"}
		}
	})
	app.Type("id:composer", "@ma")
	app.Key("enter")
	app.Find("label:main.go, file")
	app.Find("text:[file:main.go]")
	app.Press("label:main.go, file")
	if !selectedSeen {
		t.Fatal("RenderToken did not receive selected=true when chip was pressed")
	}
	if s.sel != (core.TextRange{Start: 0, End: 1}) {
		t.Fatalf("selection = %v, want 0..1", s.sel)
	}
}

// TestComposerTokenUncontrolledAndPhone checks an uncontrolled token-aware
// composer (OnSubmit without Tokens) and phone Return inserting a newline while
// tapping a Suggest row inserts a token and keeps focus.
func TestComposerTokenUncontrolledAndPhone(t *testing.T) {
	var submitted []Draft
	app := start(t, phoneEnv, func(*core.Scope) core.Node {
		return Composer{
			Label:        "Message",
			SendLabel:    "Send",
			SuggestLabel: "Files",
			Suggest: func(q string) []Suggestion {
				if strings.HasPrefix("main.go", q) {
					return []Suggestion{{
						ID:    "f1",
						Label: "main.go",
						Token: &Token{ID: "f1", Label: "main.go", Kind: "file"},
					}}
				}
				return nil
			},
			OnSubmit: func(d Draft) { submitted = append(submitted, d) },
		}
	})
	app.Type("id:composer", "check @ma")
	app.Press("role:option main.go")
	if app.Exists("id:composer-suggestions") || !app.Find("id:composer").Focused {
		t.Fatal("tapping a token suggestion on phone did not close list or keep focus")
	}
	// On phone, Return inserts a newline rather than submitting.
	app.Key("enter")
	if len(submitted) != 0 {
		t.Fatalf("phone Return submitted early: %+v", submitted)
	}
	app.Type("id:composer", "line 2")
	app.Press("role:button Send")
	want := Draft{Runs: []Run{
		TextRun("check "),
		TokenRun(Token{ID: "f1", Label: "main.go", Kind: "file"}),
		TextRun("\nline 2"),
	}}
	if len(submitted) != 1 || !submitted[0].Equal(want) {
		t.Fatalf("submitted = %+v, want %+v", submitted, want)
	}
}

func TestComposerControlledClearInsideOnTokensChangeKeepsSinkSynced(t *testing.T) {
	var draft *core.Signal[Draft]
	app := start(t, desktopEnv, func(cx *core.Scope) core.Node {
		draft = core.NewSignalFunc(cx, Draft{}, Draft.Equal)
		return Composer{
			Label:     "Message",
			SendLabel: "Send",
			Tokens:    draft.Get,
			OnTokensChange: func(next Draft) {
				if next.Text() == "!" {
					draft.Set(Draft{})
					return
				}
				draft.Set(next)
			},
		}
	})
	app.Type("id:composer", "!")
	if got := draft.GetUntracked().Text(); got != "" {
		t.Fatalf("after rejected char, text = %q, want empty", got)
	}
	app.Type("id:composer", "ok")
	if got := draft.GetUntracked().Text(); got != "ok" {
		t.Fatalf("after typing ok, text = %q, want ok", got)
	}
}
