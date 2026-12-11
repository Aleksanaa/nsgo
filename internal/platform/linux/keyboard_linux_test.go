//go:build linux && !android

package linux

import (
	"slices"
	"testing"
)

func TestLinuxKeyboardProxyAdjustCursor(t *testing.T) {
	var got []ibusForwardKey
	p := &linuxKeyboardProxy{
		emitForwardKey: func(ev ibusForwardKey) {
			got = append(got, ev)
		},
	}

	p.AdjustCursor(0)
	if len(got) != 0 {
		t.Fatalf("AdjustCursor(0) emitted %v, want empty", got)
	}

	p.AdjustCursor(-2)
	wantLeft := []ibusForwardKey{
		{keyval: ibusKeyLeft},
		{keyval: ibusKeyLeft},
	}
	if !slices.Equal(got, wantLeft) {
		t.Fatalf("AdjustCursor(-2) = %+v, want %+v", got, wantLeft)
	}

	got = nil
	p.AdjustCursor(3)
	wantRight := []ibusForwardKey{
		{keyval: ibusKeyRight},
		{keyval: ibusKeyRight},
		{keyval: ibusKeyRight},
	}
	if !slices.Equal(got, wantRight) {
		t.Fatalf("AdjustCursor(3) = %+v, want %+v", got, wantRight)
	}
}

func TestLinuxKeyboardProxySetMarkedText(t *testing.T) {
	type call struct {
		text      string
		cursorPos uint32
		visible   bool
	}
	var got []call
	p := &linuxKeyboardProxy{
		emitPreedit: func(text string, cursorPos uint32, visible bool) {
			got = append(got, call{text: text, cursorPos: cursorPos, visible: visible})
		},
	}

	p.SetMarkedText("😀ni", 2, 0)
	p.SetMarkedText("😀ni", -1, 0)
	p.SetMarkedText("", 0, 0)

	want := []call{
		{text: "😀ni", cursorPos: 1, visible: true},
		{text: "😀ni", cursorPos: 3, visible: true},
		{text: "", cursorPos: 0, visible: false},
	}
	if !slices.Equal(got, want) {
		t.Fatalf("SetMarkedText calls = %+v, want %+v", got, want)
	}
}
