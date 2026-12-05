package ios

import (
	"slices"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestResolveIOSTextCommandsEmacsChords(t *testing.T) {
	cfg := driver.InputConfig{ReportTextCommands: true}
	cases := []struct {
		name  string
		chars string
		code  int
		flags uint
		want  []string
	}{
		{name: "ctrl+a", chars: "a", flags: textCmdModControl, want: []string{"moveToBeginningOfParagraph:"}},
		{name: "ctrl+e", chars: "e", flags: textCmdModControl, want: []string{"moveToEndOfParagraph:"}},
		{name: "ctrl+f", chars: "f", flags: textCmdModControl, want: []string{"moveForward:"}},
		{name: "ctrl+b", chars: "b", flags: textCmdModControl, want: []string{"moveBackward:"}},
		{name: "ctrl+n", chars: "n", flags: textCmdModControl, want: []string{"moveDown:"}},
		{name: "ctrl+p", chars: "p", flags: textCmdModControl, want: []string{"moveUp:"}},
		{name: "ctrl+k", chars: "k", flags: textCmdModControl, want: []string{"deleteToEndOfParagraph:"}},
		{name: "ctrl+y", chars: "y", flags: textCmdModControl, want: []string{"yank:"}},
		{name: "ctrl+d", chars: "d", flags: textCmdModControl, want: []string{"deleteForward:"}},
		{name: "ctrl+h", chars: "h", flags: textCmdModControl, want: []string{"deleteBackward:"}},
		{name: "ctrl+t", chars: "t", flags: textCmdModControl, want: []string{"transpose:"}},
		{name: "ctrl+o", chars: "o", flags: textCmdModControl, want: []string{"insertNewlineIgnoringFieldEditor:", "moveBackward:"}},
		{name: "ctrl+v", chars: "v", flags: textCmdModControl, want: []string{"pageDown:"}},
		{name: "ctrl+l", chars: "l", flags: textCmdModControl, want: []string{"centerSelectionInVisibleArea:"}},
		{name: "ctrl+j", chars: "j", flags: textCmdModControl, want: []string{"insertNewlineIgnoringFieldEditor:"}},
		{name: "ctrl+shift+a", chars: "A", flags: textCmdModControl | textCmdModShift, want: []string{"moveToBeginningOfParagraphAndModifySelection:"}},
		{name: "ctrl+shift+e", chars: "e", flags: textCmdModControl | textCmdModShift, want: []string{"moveToEndOfParagraphAndModifySelection:"}},
		{name: "ctrl+shift+f", chars: "f", flags: textCmdModControl | textCmdModShift, want: []string{"moveForwardAndModifySelection:"}},
		{name: "ctrl+shift+b", chars: "b", flags: textCmdModControl | textCmdModShift, want: []string{"moveBackwardAndModifySelection:"}},
		{name: "ctrl+shift+n", chars: "n", flags: textCmdModControl | textCmdModShift, want: []string{"moveDownAndModifySelection:"}},
		{name: "ctrl+shift+p", chars: "p", flags: textCmdModControl | textCmdModShift, want: []string{"moveUpAndModifySelection:"}},
		{name: "caps-lock ignored", chars: "A", flags: (1 << 16) | textCmdModControl, want: []string{"moveToBeginningOfParagraph:"}},
		{name: "hid fallback for control byte", chars: "\x01", code: 4, flags: textCmdModControl, want: []string{"moveToBeginningOfParagraph:"}},
		{name: "logical layout beats physical hid", chars: "a", code: 8, flags: textCmdModControl, want: []string{"moveToBeginningOfParagraph:"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := resolveIOSTextCommands(cfg, false, nil, tc.chars, tc.code, tc.flags)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("resolveIOSTextCommands(%q, %d, %#x) = %v, want %v", tc.chars, tc.code, tc.flags, got, tc.want)
			}
		})
	}
}

func TestResolveIOSTextCommandsGuardsAndPrecedence(t *testing.T) {
	cfg := driver.InputConfig{ReportTextCommands: true}

	if got := resolveIOSTextCommands(driver.InputConfig{ReportTextCommands: false}, false, nil, "a", 4, textCmdModControl); got != nil {
		t.Fatalf("normal input got %v, want nil", got)
	}
	if got := resolveIOSTextCommands(driver.InputConfig{ReportTextCommands: true, Disabled: true}, false, nil, "a", 4, textCmdModControl); got != nil {
		t.Fatalf("disabled input got %v, want nil", got)
	}
	if got := resolveIOSTextCommands(driver.InputConfig{ReportTextCommands: true, Readonly: true}, false, nil, "a", 4, textCmdModControl); !slices.Equal(got, []string{"moveToBeginningOfParagraph:"}) {
		t.Fatalf("readonly input got %v, want moveToBeginningOfParagraph:", got)
	}
	if got := resolveIOSTextCommands(cfg, true, nil, "a", 4, textCmdModControl); got != nil {
		t.Fatalf("composing input got %v, want nil", got)
	}

	nonMatching := []struct {
		name  string
		chars string
		code  int
		flags uint
	}{
		{name: "plain a", chars: "a", code: 4, flags: 0},
		{name: "cmd+a", chars: "a", code: 4, flags: textCmdModCommand},
		{name: "alt+a", chars: "a", code: 4, flags: textCmdModOption},
		{name: "ctrl+alt+a", chars: "a", code: 4, flags: textCmdModControl | textCmdModOption},
		{name: "ctrl+cmd+a", chars: "a", code: 4, flags: textCmdModControl | textCmdModCommand},
		{name: "ctrl+cmd+s", chars: "s", code: 22, flags: textCmdModControl | textCmdModCommand},
		{name: "ctrl+shift+k", chars: "k", code: 14, flags: textCmdModControl | textCmdModShift},
		{name: "ctrl+1", chars: "1", code: 30, flags: textCmdModControl},
		{name: "ctrl+space", chars: " ", code: 44, flags: textCmdModControl},
		{name: "ctrl+c", chars: "c", code: 6, flags: textCmdModControl},
	}
	for _, tc := range nonMatching {
		if got := resolveIOSTextCommands(cfg, false, nil, tc.chars, tc.code, tc.flags); got != nil {
			t.Errorf("%s: got %v, want nil", tc.name, got)
		}
	}

	alwaysBinding := []driver.KeyBinding{{ID: 1, Key: "ctrl+a", InText: true}}
	if got := resolveIOSTextCommands(cfg, false, alwaysBinding, "a", 4, textCmdModControl); got != nil {
		t.Fatalf("InText ctrl+a binding should override text command, got %v", got)
	}
	notEditingBinding := []driver.KeyBinding{{ID: 2, Key: "ctrl+a", InText: false}}
	if got := resolveIOSTextCommands(cfg, false, notEditingBinding, "a", 4, textCmdModControl); !slices.Equal(got, []string{"moveToBeginningOfParagraph:"}) {
		t.Fatalf("non-InText ctrl+a binding should yield to text command, got %v", got)
	}
}
