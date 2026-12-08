package core

import "testing"

func TestSuggestionRange(t *testing.T) {
	for _, tc := range []struct {
		name, value, want string
		caret, from, to   int
		ok                bool
	}{
		{name: "start", value: "@re", caret: 3, from: 0, to: 3, want: "re", ok: true},
		{name: "after emoji", value: "😀 @re", caret: 6, from: 3, to: 6, want: "re", ok: true},
		{name: "word prefix", value: "mail@re", caret: 7, ok: false},
		{name: "space closes", value: "@read me", caret: 8, ok: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, to, query, _, ok := suggestionRange(tc.value, tc.caret, nil)
			if from != tc.from || to != tc.to || query != tc.want || ok != tc.ok {
				t.Fatalf("got (%d, %d, %q, %v), want (%d, %d, %q, %v)", from, to, query, ok, tc.from, tc.to, tc.want, tc.ok)
			}
		})
	}
}

func TestSuggestionRangeAllowsSpaces(t *testing.T) {
	from, to, query, _, ok := suggestionRange("@release notes", UTF16Len("@release notes"), []SuggestTrigger{{AllowSpaces: true}})
	if !ok || from != 0 || to != UTF16Len("@release notes") || query != "release notes" {
		t.Fatalf("got (%d, %d, %q, %v)", from, to, query, ok)
	}
}

func TestMapOffset(t *testing.T) {
	for _, tc := range []struct {
		name, old, next string
		at, want        int
	}{
		{name: "edit after", old: "hi @al", next: "hi @alx", at: 3, want: 3},
		{name: "insert before", old: "hi @al", next: "oh hi @al", at: 3, want: 6},
		{name: "insert at", old: "@al", next: "x@al", at: 0, want: 1},
		{name: "trigger deleted", old: "hi @al", next: "hi al", at: 3, want: -1},
		{name: "emoji before", old: "😀 @al", next: "😀😀 @al", at: 3, want: 5},
		{name: "emoji changed before", old: "😀 @al", next: "😁 @al", at: 3, want: 3},
		{name: "none", old: "@al", next: "x@al", at: -1, want: -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := mapOffset(tc.at, tc.old, tc.next); got != tc.want {
				t.Fatalf("mapOffset(%d, %q, %q) = %d, want %d", tc.at, tc.old, tc.next, got, tc.want)
			}
		})
	}
}

func TestSuggestionRangeAllowedPrefixes(t *testing.T) {
	o := []SuggestTrigger{{AllowedPrefixes: []string{"("}}}
	if _, _, query, _, ok := suggestionRange("(@re", 4, o); !ok || query != "re" {
		t.Fatalf("after (: %q, %v", query, ok)
	}
	if _, _, _, _, ok := suggestionRange("hi @re", 6, o); ok {
		t.Fatal("a space opened a query its prefixes leave out")
	}
	for _, value := range []string{"@re", "hi\n@re"} {
		if _, _, query, _, ok := suggestionRange(value, UTF16Len(value), o); !ok || query != "re" {
			t.Fatalf("at a line's start of %q: %q, %v", value, query, ok)
		}
	}
}

// TestSuggestionRangeTriggers opens the trigger nearest the caret, each by its own rules, and a trigger AtStart only where it starts the text.
func TestSuggestionRangeTriggers(t *testing.T) {
	triggers := []SuggestTrigger{{Text: "/", AtStart: true}, {Text: "@"}, {Text: "$"}, {Text: "#", AllowSpaces: true}}
	for _, tc := range []struct {
		name, value, trigger, query string
		from                        int
		ok                          bool
	}{
		{name: "command", value: "/rev", trigger: "/", query: "rev", ok: true},
		{name: "command with a slash", value: "/open/a", trigger: "/", query: "open/a", ok: true},
		{name: "command after a space", value: "hi /rev", ok: false},
		{name: "command on a later line", value: "hi\n/rev", ok: false},
		{name: "command with an argument", value: "/rev main", ok: false},
		{name: "file", value: "see @rea", trigger: "@", query: "rea", from: 4, ok: true},
		{name: "skill", value: "$sk", trigger: "$", query: "sk", ok: true},
		{name: "issue with spaces", value: "fix #crash on", trigger: "#", query: "crash on", from: 4, ok: true},
		{name: "file after a command", value: "/rev @ma", trigger: "@", query: "ma", from: 5, ok: true},
		{name: "nearest", value: "#bug $sk", trigger: "$", query: "sk", from: 5, ok: true},
		{name: "a closed nearer one leaves the other", value: "#bug x@y", trigger: "#", query: "bug x@y", from: 0, ok: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			from, to, query, trigger, ok := suggestionRange(tc.value, UTF16Len(tc.value), triggers)
			if ok != tc.ok || ok && (from != tc.from || to != UTF16Len(tc.value) || query != tc.query || trigger != tc.trigger) {
				t.Fatalf("got (%d, %d, %q, %q, %v), want (%d, %q, %q, %v)", from, to, query, trigger, ok, tc.from, tc.query, tc.trigger, tc.ok)
			}
		})
	}
}

func TestSuggestCustomEditor(t *testing.T) {
	var s *Suggest
	var acceptedFrom, acceptedTo int
	var acceptedText string
	var accepts int
	h := newHost(t, Size{Width: 200, Height: 100}, func(cx *Scope) Node {
		s = NewSuggest(cx, SuggestOptions{
			Triggers: []SuggestTrigger{{Text: "@"}},
			OnAccept: func(from, to int, text string) {
				accepts++
				acceptedFrom, acceptedTo, acceptedText = from, to, text
			},
		})
		return View{}
	})
	h.commit()
	s.SetFocused(true)
	s.SetAnchor(Bounds{Origin: Point{X: 12, Y: 24}, Size: Size{Width: 1, Height: 18}})
	s.Feed("see @ma", TextRange{Start: 7, End: 7})
	if !s.Open() || s.Trigger() != "@" || s.Query() != "ma" {
		t.Fatalf("open=%v trigger=%q query=%q", s.Open(), s.Trigger(), s.Query())
	}
	if a := s.Anchor(); a.Origin.X != 12 || a.Origin.Y != 24 {
		t.Fatalf("anchor = %v", a)
	}
	s.SetComposing(true)
	if !s.Composing() {
		t.Fatal("composing did not set")
	}
	s.SetComposing(false)
	s.Accept("@main.go")
	if accepts != 1 || acceptedFrom != 4 || acceptedTo != 7 || acceptedText != "@main.go" {
		t.Fatalf("accepted (%d, %d, %q) x%d", acceptedFrom, acceptedTo, acceptedText, accepts)
	}
	if s.Open() {
		t.Fatal("suggest stayed open after Accept")
	}
	// Feeding back text starting with the same trigger at the dismissed offset stays closed.
	s.Feed("see @main.go", TextRange{Start: 12, End: 12})
	if s.Open() {
		t.Fatal("suggest reopened on dismissed trigger")
	}
	// A new trigger elsewhere opens again, and Sync closes any open query.
	s.Feed("see @main.go @x", TextRange{Start: 15, End: 15})
	if !s.Open() || s.Query() != "x" {
		t.Fatalf("new query did not open: open=%v query=%q", s.Open(), s.Query())
	}
	s.Sync("")
	if s.Open() {
		t.Fatal("Sync left suggest open")
	}
}
