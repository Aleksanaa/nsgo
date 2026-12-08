package main

import (
	"testing"

	"github.com/nsgo-dev/nsgo/keyboard"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestDemoIMEPanelFlow(t *testing.T) {
	h := nsgotest.StartKeyboard(t, newDemoIME, nsgotest.KeyboardMode(keyboard.ModePanel))

	for _, ch := range []string{"n", "i", "h", "a", "o"} {
		if !h.TypeKey(ch) {
			t.Fatalf("key %q was not consumed", ch)
		}
	}
	if h.MarkedText() != "nihao" {
		t.Fatalf("MarkedText = %q, want nihao", h.MarkedText())
	}
	if !h.PanelVisible() {
		t.Fatal("expected candidate panel visible")
	}
	h.App().Find("role:button 你好")

	// Select first candidate with Space.
	if !h.TypeKey("space") {
		t.Fatal("space should commit top candidate")
	}
	if h.Text() != "你好" {
		t.Fatalf("Text = %q, want 你好", h.Text())
	}
	if h.PanelVisible() || h.MarkedText() != "" {
		t.Fatalf("expected clean state after commit, panel=%v marked=%q", h.PanelVisible(), h.MarkedText())
	}
}

func TestDemoIMEEmbeddedTouchFlow(t *testing.T) {
	h := nsgotest.StartKeyboard(t, newDemoIME, nsgotest.KeyboardMode(keyboard.ModeEmbedded))
	if h.Height() != 252 {
		t.Fatalf("Height = %v, want 252", h.Height())
	}

	h.App().Press("id:key-n")
	h.App().Press("id:key-i")
	if h.MarkedText() != "ni" {
		t.Fatalf("MarkedText = %q, want ni", h.MarkedText())
	}
	h.App().Press("role:button 你")
	if h.Text() != "你" {
		t.Fatalf("Text = %q, want 你", h.Text())
	}

	h.App().Press("role:button Globe")
	h.App().Press("role:button Hide")
	if h.NextInputModeCount() != 1 || h.DismissCount() != 1 {
		t.Fatalf("next=%d dismiss=%d", h.NextInputModeCount(), h.DismissCount())
	}
}
