package editsink

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

func TestDiffAnchorsAtCaretAndAlignsRunes(t *testing.T) {
	// Duplicate character insertion anchors at caretUTF16 rather than end.
	d := Diff("aa", "aaa", 1)
	if d.Start != 1 || d.End != 1 || d.Removed != "" || d.Added != "a" || d.Caret != 2 {
		t.Fatalf("duplicate insert = %+v, want start=1 end=1 removed='' added='a' caret=2", d)
	}

	// Surrogate pair (😀 = 2 UTF-16 units) followed by ASCII insertion.
	d = Diff("😀ok", "😀!ok", 2)
	if d.Removed != "" || d.Added != "!" || d.Caret != 3 {
		t.Fatalf("emoji insert = %+v, want added='!' caret=3", d)
	}

	// Replacing a multi-byte UTF-8 rune sharing trailing bytes with another rune.
	d = Diff("你", "他", 1)
	if d.Removed != "你" || d.Added != "他" || d.Caret != 1 {
		t.Fatalf("cjk replace = %+v, want removed='你' added='他' caret=1", d)
	}

	// Deleting a middle range.
	d = Diff("hello world", "ho world", 1)
	if d.Removed != "ell" || d.Added != "" || d.Caret != 1 {
		t.Fatalf("middle delete = %+v, want removed='ell' added='' caret=1", d)
	}
}

func TestShouldForwardBackspace(t *testing.T) {
	if !ShouldForwardBackspace("Backspace", "", core.TextRange{}) {
		t.Fatal("expected Backspace at empty start selection without composition to forward")
	}
	if ShouldForwardBackspace("Backspace", "ni", core.TextRange{}) {
		t.Fatal("Backspace must not forward during composition")
	}
	if ShouldForwardBackspace("Backspace", "", core.TextRange{Start: 0, End: 2}) {
		t.Fatal("Backspace must not forward with non-empty selection")
	}
	if ShouldForwardBackspace("Backspace", "", core.TextRange{Start: 2, End: 2}) {
		t.Fatal("Backspace must not forward when caret is past start")
	}
	if ShouldForwardBackspace("Enter", "", core.TextRange{}) {
		t.Fatal("non-Backspace key must not forward")
	}
}

func TestSanitizePreservesUTF16Length(t *testing.T) {
	src := "a\nb\rc\ufffcd"
	for _, os := range []core.OS{core.OSMacOS, core.OSWindows, core.OSLinux, core.OSIOS, core.OSAndroid, core.OSWeb} {
		got := Sanitize(src, os)
		if core.UTF16Len(got) != core.UTF16Len(src) {
			t.Fatalf("OS %v: UTF16Len(%q) = %d, want %d", os, got, core.UTF16Len(got), core.UTF16Len(src))
		}
	}
	if got := Sanitize("a\nb\u2029c", core.OSWindows); got != "a b c" {
		t.Fatalf("Windows Sanitize = %q, want %q", got, "a b c")
	}
}
