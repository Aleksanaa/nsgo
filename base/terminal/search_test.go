package terminal

import (
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func searchTerminal(t *testing.T, cols, rows int) *Terminal {
	t.Helper()
	term := protocolTerminal(t, Options{Conn: newRecordingConn()})
	term.Resize(cols, rows)
	return term
}

func TestSearchLiteralBackwardCompat(t *testing.T) {
	term := searchTerminal(t, 40, 10)
	term.Feed([]byte("Error one\r\nerror two\r\nERROR three\r\n"))

	term.Search("error")
	st := term.SearchStatus()
	if st != (SearchStatus{Text: "error", Total: 3, Selected: 1, Searching: false}) {
		t.Fatalf("Search status = %+v, want Total=3 Selected=1", st)
	}

	term.SearchNext()
	if st := term.SearchStatus(); st.Selected != 2 {
		t.Fatalf("after SearchNext: %+v, want Selected=2", st)
	}
	// Repeating the same search keeps the selected match.
	term.Search("error")
	if st := term.SearchStatus(); st.Selected != 2 {
		t.Fatalf("repeated Search reset selection: %+v", st)
	}
	if err := term.SearchWith("error", SearchOptions{}); err != nil {
		t.Fatalf("SearchWith zero options failed: %v", err)
	}
	if st := term.SearchStatus(); st.Selected != 2 {
		t.Fatalf("repeated SearchWith zero options reset selection: %+v", st)
	}

	// Same query with different options must restart the search.
	if err := term.SearchWith("error", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatalf("SearchWith case-sensitive failed: %v", err)
	}
	if st := term.SearchStatus(); st != (SearchStatus{Text: "error", Total: 1, Selected: 1, Searching: false}) {
		t.Fatalf("after toggling CaseSensitive: %+v, want Total=1 Selected=1", st)
	}

	// Switching back to default options with the same query text restarts native search.
	if err := term.SearchWith("error", SearchOptions{}); err != nil {
		t.Fatalf("SearchWith back to default failed: %v", err)
	}
	if st := term.SearchStatus(); st != (SearchStatus{Text: "error", Total: 3, Selected: 1, Searching: false}) {
		t.Fatalf("after switching back to default: %+v, want Total=3 Selected=1", st)
	}

	// Empty query ends the search.
	if err := term.SearchWith("", SearchOptions{Regex: true}); err != nil {
		t.Fatalf("SearchWith empty query returned error: %v", err)
	}
	if st := term.SearchStatus(); st != (SearchStatus{}) {
		t.Fatalf("after empty SearchWith: %+v, want zero", st)
	}
}

func TestSearchCaseSensitive(t *testing.T) {
	term := searchTerminal(t, 60, 10)
	term.Feed([]byte("Error error ERROR errOr\r\nCafé café 日本語\r\nfoo[0].bar(x)+$\r\n"))

	if err := term.SearchWith("Error", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st != (SearchStatus{Text: "Error", Total: 1, Selected: 1}) {
		t.Fatalf("CaseSensitive Error = %+v, want Total=1 Selected=1", st)
	}

	if err := term.SearchWith("error", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st != (SearchStatus{Text: "error", Total: 1, Selected: 1}) {
		t.Fatalf("CaseSensitive error = %+v, want Total=1 Selected=1", st)
	}

	// Unicode exact case distinction.
	if err := term.SearchWith("Café", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 1 || st.Selected != 1 {
		t.Fatalf("CaseSensitive Café = %+v, want Total=1 Selected=1", st)
	}

	if err := term.SearchWith("日本語", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 1 || st.Selected != 1 {
		t.Fatalf("CaseSensitive CJK = %+v, want Total=1 Selected=1", st)
	}

	// Regex metacharacters are matched literally when Regex is false.
	if err := term.SearchWith("foo[0].bar(x)+$", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 1 || st.Selected != 1 {
		t.Fatalf("literal metacharacters = %+v, want Total=1 Selected=1", st)
	}
}

func TestSearchRegexAndNavigation(t *testing.T) {
	term := searchTerminal(t, 80, 10)
	term.Feed([]byte("commit a1b2c3d\r\nERROR main.go:42 failed\r\nwarn util.go:108 ok\r\ncommit DEADBEEF\r\n"))

	// Case-insensitive regex by default when CaseSensitive is false.
	if err := term.SearchWith(`[0-9a-f]{7,8}`, SearchOptions{Regex: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st != (SearchStatus{Text: `[0-9a-f]{7,8}`, Total: 2, Selected: 1}) {
		t.Fatalf("case-insensitive regex = %+v, want Total=2 Selected=1", st)
	}

	// Case-sensitive regex distinguishes lowercase vs uppercase hex.
	if err := term.SearchWith(`[0-9a-f]{7,8}`, SearchOptions{Regex: true, CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st != (SearchStatus{Text: `[0-9a-f]{7,8}`, Total: 1, Selected: 1}) {
		t.Fatalf("case-sensitive regex = %+v, want Total=1 Selected=1", st)
	}

	// Multi-match navigation with wrap-around in both directions.
	if err := term.SearchWith(`\.go:[0-9]+`, SearchOptions{Regex: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 2 || st.Selected != 1 {
		t.Fatalf("go:line regex = %+v, want Total=2 Selected=1", st)
	}
	// Repeat same query and options keeps selected match after navigation.
	term.SearchNext()
	if st := term.SearchStatus(); st.Selected != 2 {
		t.Fatalf("after SearchNext: %+v, want Selected=2", st)
	}
	if err := term.SearchWith(`\.go:[0-9]+`, SearchOptions{Regex: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Selected != 2 {
		t.Fatalf("repeated SearchWith reset selection: %+v", st)
	}
	// Wrap forward past oldest back to newest.
	term.SearchNext()
	if st := term.SearchStatus(); st.Selected != 1 {
		t.Fatalf("SearchNext wrap = %+v, want Selected=1", st)
	}
	// Wrap backward past newest to oldest.
	term.SearchPrevious()
	if st := term.SearchStatus(); st.Selected != 2 {
		t.Fatalf("SearchPrevious wrap = %+v, want Selected=2", st)
	}

	// Line anchors ^ and $ operate per logical line.
	if err := term.SearchWith(`^ERROR.*failed$`, SearchOptions{Regex: true, CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 1 || st.Selected != 1 {
		t.Fatalf("line anchor regex = %+v, want Total=1 Selected=1", st)
	}

	// Zero-length and newline-only matches are skipped safely.
	for _, pat := range []string{`^`, `$`, `\n`} {
		if err := term.SearchWith(pat, SearchOptions{Regex: true}); err != nil {
			t.Fatalf("pattern %q returned error: %v", pat, err)
		}
		if st := term.SearchStatus(); st.Total != 0 || st.Selected != 0 {
			t.Fatalf("pattern %q = %+v, want Total=0 Selected=0", pat, st)
		}
	}
	// Pattern that yields both zero-length and non-empty matches keeps only non-empty ones.
	if err := term.SearchWith(`E*`, SearchOptions{Regex: true, CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 3 || st.Selected != 1 {
		t.Fatalf("E* regex = %+v, want Total=3 (E in ERROR, E in DEAD, EE in BEEF)", st)
	}
}

func TestSearchWholeWord(t *testing.T) {
	term := searchTerminal(t, 80, 10)
	term.Feed([]byte("err error myerr _err err1 my-err. ERR\r\ncafé caféine le-café CAFÉ\r\nxerr1 err2 err3y\r\nba-a-a \r\n"))

	// Case-insensitive whole-word literal.
	if err := term.SearchWith("err", SearchOptions{WholeWord: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 3 || st.Selected != 1 {
		t.Fatalf("WholeWord err = %+v, want Total=3 (err, my-err., ERR)", st)
	}

	// Case-sensitive whole-word literal.
	if err := term.SearchWith("err", SearchOptions{WholeWord: true, CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 2 || st.Selected != 1 {
		t.Fatalf("WholeWord+CaseSensitive err = %+v, want Total=2 (err, my-err.)", st)
	}

	// Unicode whole-word matching (case-insensitive and case-sensitive).
	if err := term.SearchWith("café", SearchOptions{WholeWord: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 3 || st.Selected != 1 {
		t.Fatalf("WholeWord unicode café = %+v, want Total=3 (café, le-café, CAFÉ)", st)
	}
	if err := term.SearchWith("café", SearchOptions{WholeWord: true, CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 2 || st.Selected != 1 {
		t.Fatalf("WholeWord+CaseSensitive unicode café = %+v, want Total=2", st)
	}

	// WholeWord combined with Regex (matches err1 on line 1 and err2 on line 3,
	// skipping xerr1 and err3y).
	if err := term.SearchWith(`err[0-9]+`, SearchOptions{Regex: true, WholeWord: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 2 || st.Selected != 1 {
		t.Fatalf("WholeWord+Regex = %+v, want Total=2 (err1, err2)", st)
	}

	// Overlapping rejected whole-word candidate must not hide a valid match right after it.
	for _, cs := range []bool{false, true} {
		if err := term.SearchWith("a-a", SearchOptions{WholeWord: true, CaseSensitive: cs}); err != nil {
			t.Fatal(err)
		}
		if st := term.SearchStatus(); st.Total != 1 || st.Selected != 1 {
			t.Fatalf("WholeWord overlap (CaseSensitive=%v) = %+v, want Total=1", cs, st)
		}
	}
}

func TestSearchInvalidRegexPreservesState(t *testing.T) {
	term := searchTerminal(t, 40, 10)
	term.Feed([]byte("alpha\r\nbeta alpha\r\ngamma alpha\r\n"))

	// Invalid regex with no prior search leaves status empty.
	if err := term.SearchWith("[unclosed", SearchOptions{Regex: true}); err == nil {
		t.Fatal("expected error for invalid regex")
	}
	if st := term.SearchStatus(); st != (SearchStatus{}) {
		t.Fatalf("status after invalid regex = %+v, want zero", st)
	}

	// Unbalanced closing parenthesis must still fail and not be masked by internal flag grouping.
	if err := term.SearchWith("alpha)beta", SearchOptions{Regex: true}); err == nil {
		t.Fatal("expected error for unbalanced closing parenthesis")
	}

	// Preserve an active native search when an invalid regex is supplied.
	term.Search("alpha")
	term.SearchNext()
	wantNative := term.SearchStatus()
	if wantNative.Total != 3 || wantNative.Selected != 2 {
		t.Fatalf("setup native search = %+v, want Total=3 Selected=2", wantNative)
	}
	if err := term.SearchWith("(unclosed", SearchOptions{Regex: true}); err == nil {
		t.Fatal("expected error for invalid regex")
	}
	if got := term.SearchStatus(); got != wantNative {
		t.Fatalf("invalid regex mutated native search status: got %+v, want %+v", got, wantNative)
	}

	// Preserve an active custom search when an invalid regex is supplied.
	if err := term.SearchWith("alpha", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	term.SearchNext()
	wantCustom := term.SearchStatus()
	if wantCustom.Total != 3 || wantCustom.Selected != 2 {
		t.Fatalf("setup custom search = %+v, want Total=3 Selected=2", wantCustom)
	}
	if err := term.SearchWith("[bad", SearchOptions{Regex: true, CaseSensitive: true}); err == nil {
		t.Fatal("expected error for invalid regex")
	}
	if got := term.SearchStatus(); got != wantCustom {
		t.Fatalf("invalid regex mutated custom search status: got %+v, want %+v", got, wantCustom)
	}

	// Same string is valid when Regex is false (literal search).
	term.Feed([]byte("[unclosed\r\n"))
	if err := term.SearchWith("[unclosed", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatalf("literal search for [unclosed failed: %v", err)
	}
	if st := term.SearchStatus(); st.Total != 1 || st.Selected != 1 {
		t.Fatalf("literal [unclosed = %+v, want Total=1 Selected=1", st)
	}
}

func TestSearchMultiLineWrappedWideAndScrollback(t *testing.T) {
	// Soft-wrapped line and wide characters in a narrow terminal.
	term := searchTerminal(t, 10, 6)
	term.Feed([]byte("hello_world_99\r\n12345678d中\r\nfoo\r\nbar\r\n"))

	// Soft-wrapped match ("world" starts at col 6 of row 0 and ends at col 0 of row 1).
	if err := term.SearchWith("world", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 1 || st.Selected != 1 {
		t.Fatalf("wrapped literal = %+v, want Total=1 Selected=1", st)
	}
	term.mu.Lock()
	spans, _ := term.viewportMatches(nil, nil, 10, 6)
	term.mu.Unlock()
	if len(spans) != 2 || spans[0] != (matchSpan{y: 0, x0: 6, x1: 9, selected: true}) || spans[1] != (matchSpan{y: 1, x0: 0, x1: 0, selected: true}) {
		t.Fatalf("wrapped spans = %+v", spans)
	}

	// Wide character wrapped across SpacerHead (row 2 has 9 ASCII chars + SpacerHead at col 9,
	// row 3 has "中" at cols 0..1).
	if err := term.SearchWith("d中", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 1 || st.Selected != 1 {
		t.Fatalf("wide wrapped match = %+v", st)
	}
	term.mu.Lock()
	term.term.ScrollToRow(0)
	spans, _ = term.viewportMatches(nil, nil, 10, 6)
	term.mu.Unlock()
	if len(spans) != 2 || spans[0] != (matchSpan{y: 2, x0: 8, x1: 9, selected: true}) || spans[1] != (matchSpan{y: 3, x0: 0, x1: 1, selected: true}) {
		t.Fatalf("wide wrapped spans = %+v, want row 2 [8..9] and row 3 [0..1]", spans)
	}

	// Single wide character match covers both cells of the glyph.
	if err := term.SearchWith("中", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	term.mu.Lock()
	term.term.ScrollToRow(0)
	spans, _ = term.viewportMatches(nil, nil, 10, 6)
	term.mu.Unlock()
	if len(spans) != 1 || spans[0] != (matchSpan{y: 3, x0: 0, x1: 1, selected: true}) {
		t.Fatalf("single wide char spans = %+v, want row 3 [0..1]", spans)
	}

	// Multi-line regex across hard line break ("foo\nbar").
	if err := term.SearchWith(`foo\nbar`, SearchOptions{Regex: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 1 || st.Selected != 1 {
		t.Fatalf("multiline regex = %+v, want Total=1 Selected=1", st)
	}
	term.mu.Lock()
	term.term.ScrollToRow(0)
	spans, _ = term.viewportMatches(nil, nil, 10, 6)
	term.mu.Unlock()
	if len(spans) != 2 || spans[0] != (matchSpan{y: 4, x0: 0, x1: 9, selected: true}) || spans[1] != (matchSpan{y: 5, x0: 0, x1: 2, selected: true}) {
		t.Fatalf("multiline spans = %+v, want row 4 [0..9] and row 5 [0..2]", spans)
	}

	// Scrollback navigation scrolls the viewport to reveal older matches and wraps back.
	sbTerm := searchTerminal(t, 40, 4)
	sbTerm.Feed([]byte("Target_0\r\n" + strings.Repeat("filler\r\n", 20) + "Target_1\r\n"))
	if err := sbTerm.SearchWith(`Target_[0-9]`, SearchOptions{Regex: true, CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := sbTerm.SearchStatus(); st.Total != 2 || st.Selected != 1 {
		t.Fatalf("scrollback regex = %+v, want Total=2 Selected=1", st)
	}
	sbTerm.SearchNext()
	if st := sbTerm.SearchStatus(); st.Selected != 2 {
		t.Fatalf("scrollback SearchNext = %+v, want Selected=2", st)
	}
	sbTerm.mu.Lock()
	offset := sbTerm.term.Scrollbar().Offset
	sbSpans, _ := sbTerm.viewportMatches(nil, nil, 40, 4)
	sbTerm.mu.Unlock()
	if offset != 0 || len(sbSpans) != 1 || !sbSpans[0].selected || sbSpans[0].y != 0 {
		t.Fatalf("scrollback reveal: offset=%d spans=%+v", offset, sbSpans)
	}
}

func TestSearchAlternateScreen(t *testing.T) {
	term := searchTerminal(t, 40, 6)
	term.Feed([]byte("PrimaryError\r\nPrimaryError\r\n"))
	if err := term.SearchWith("Error", SearchOptions{CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	if st := term.SearchStatus(); st.Total != 2 {
		t.Fatalf("primary screen matches = %+v, want Total=2", st)
	}

	// Switch to alternate screen with its own content.
	term.Feed([]byte("\x1b[?1049h\x1b[HAltError\r\n"))
	if st := term.SearchStatus(); st.Total != 1 {
		t.Fatalf("alternate screen matches = %+v, want Total=1", st)
	}

	// Leave alternate screen: primary screen matches return.
	term.Feed([]byte("\x1b[?1049l"))
	if st := term.SearchStatus(); st.Total != 2 {
		t.Fatalf("restored primary matches = %+v, want Total=2", st)
	}
}

func TestSearchWithViewHighlightsAndOnSearch(t *testing.T) {
	th := DarkTheme()
	th.Search = core.RGB(0x123456)
	th.SearchText = core.RGB(0xabcdef)
	th.SearchSelected = core.RGB(0x654321)
	th.SearchSelectedText = core.RGB(0xfedcba)
	var mu sync.Mutex
	var statuses []SearchStatus
	term, ref, app := graphicsView(t, Options{OnSearch: func(s SearchStatus) {
		mu.Lock()
		statuses = append(statuses, s)
		mu.Unlock()
	}}, th)

	term.Feed([]byte("Err100 err200 Err300\r\n"))
	app.Settle()

	if err := term.SearchWith(`Err[0-9]+`, SearchOptions{Regex: true, CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(time.Second, func() bool {
		st := term.SearchStatus()
		return st.Total == 2 && st.Selected == 1 && !st.Searching
	})
	app.Settle()

	// Exactly 2 highlights (Err100 and Err300), not err200.
	fill := core.Color(0)
	highlights := 0
	selectedHighlights := 0
	for _, op := range canvasOps(t, app) {
		if op.Kind == driver.DrawFillColor {
			fill = op.Color
		}
		if op.Kind == driver.DrawRect {
			if fill == th.Search {
				highlights++
			} else if fill == th.SearchSelected {
				highlights++
				selectedHighlights++
			}
		}
	}
	if highlights != 2 || selectedHighlights != 1 {
		t.Fatalf("highlights=%d selected=%d, want 2 and 1", highlights, selectedHighlights)
	}

	// Navigate and verify live output updates preserve selection.
	term.SearchNext()
	app.Settle()
	if st := term.SearchStatus(); st.Selected != 2 {
		t.Fatalf("after SearchNext: %+v, want Selected=2", st)
	}
	term.Feed([]byte("Err400\r\n"))
	app.WaitUntil(time.Second, func() bool { return term.SearchStatus().Total == 3 })
	app.Settle()
	if st := term.SearchStatus(); st.Total != 3 || st.Selected != 3 {
		t.Fatalf("after live Feed: %+v, want Total=3 Selected=3 (previous match preserved)", st)
	}

	// EndSearch removes highlights and notifies OnSearch.
	term.EndSearch()
	app.Settle()
	if len(ref.v.matches) != 0 || term.SearchStatus() != (SearchStatus{}) {
		t.Fatalf("after EndSearch: matches=%d status=%+v", len(ref.v.matches), term.SearchStatus())
	}
	mu.Lock()
	gotStatuses := append([]SearchStatus(nil), statuses...)
	mu.Unlock()
	if len(gotStatuses) < 3 || gotStatuses[len(gotStatuses)-1] != (SearchStatus{}) {
		t.Fatalf("OnSearch statuses = %+v", gotStatuses)
	}
}

func TestSearchWithScrollbackRevealsInSameFrame(t *testing.T) {
	term, ref, app := graphicsView(t, Options{}, nil)
	term.Feed([]byte("Anchor_42\r\n" + strings.Repeat("later\r\n", 50)))
	if err := term.SearchWith(`Anchor_[0-9]+`, SearchOptions{Regex: true, CaseSensitive: true}); err != nil {
		t.Fatal(err)
	}
	app.WaitUntil(time.Second, func() bool {
		st := term.SearchStatus()
		return st.Total == 1 && st.Selected == 1 && !st.Searching
	})
	app.Settle()
	if len(ref.v.matches) != 1 {
		t.Fatalf("viewport matches = %d, want 1", len(ref.v.matches))
	}
	found := false
	for _, op := range canvasOps(t, app) {
		if op.Kind == driver.DrawFillText && strings.Contains(op.Text, "Anchor_42") {
			found = true
		}
	}
	if !found {
		t.Fatal("regex search highlight did not reveal scrollback row in the same frame")
	}
}

func TestSearchWithConcurrentRace(t *testing.T) {
	term := searchTerminal(t, 80, 12)
	term.Feed([]byte("Error 1\r\nerror 2\r\n"))

	var wg sync.WaitGroup
	wg.Add(4)
	go func() {
		defer wg.Done()
		for i := range 30 {
			term.Feed([]byte(fmt.Sprintf("Error %d error %d\r\n", i, i)))
		}
	}()
	go func() {
		defer wg.Done()
		opts := []SearchOptions{
			{},
			{CaseSensitive: true},
			{Regex: true},
			{Regex: true, CaseSensitive: true},
			{WholeWord: true},
			{WholeWord: true, CaseSensitive: true},
			{Regex: true, WholeWord: true},
		}
		for i := range 30 {
			o := opts[i%len(opts)]
			_ = term.SearchWith("Error", o)
			_ = term.SearchWith("[bad", SearchOptions{Regex: true})
		}
	}()
	go func() {
		defer wg.Done()
		for range 40 {
			term.SearchNext()
			term.SearchPrevious()
			_ = term.SearchStatus()
		}
	}()
	go func() {
		defer wg.Done()
		for i := range 20 {
			if i%5 == 0 {
				term.EndSearch()
			} else {
				term.Search("error")
			}
		}
	}()
	wg.Wait()
	term.EndSearch()
}

func TestSearchWithRegexWholeWordAdvancesPastRejectedMatch(t *testing.T) {
	term := searchTerminal(t, 80, 12)
	term.Feed([]byte("xfoo bar\r\n"))
	if err := term.SearchWith("foo bar|bar", SearchOptions{Regex: true, WholeWord: true}); err != nil {
		t.Fatal(err)
	}
	st := term.SearchStatus()
	if st.Total != 1 {
		t.Fatalf("SearchStatus().Total = %d, want 1 (match for whole word 'bar')", st.Total)
	}
}
