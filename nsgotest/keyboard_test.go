package nsgotest_test

import (
	"slices"
	"sync"
	"testing"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/keyboard"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestStartKeyboardPanelCompositionAndCandidateClick(t *testing.T) {
	factory := func(s *keyboard.Session) keyboard.Instance {
		var (
			mu       sync.Mutex
			buffer   string
			setCands func([]string)
		)
		dict := map[string][]string{
			"ni":   {"你", "泥", "拟"},
			"niha": {"你好"},
		}
		update := func() {
			mu.Lock()
			buf := buffer
			cands := append([]string(nil), dict[buf]...)
			mu.Unlock()
			if buf == "" {
				s.SetMarkedText("", 0, 0)
				s.HidePanel()
			} else {
				s.SetMarkedText(buf, -1, -1)
				s.ShowPanel(core.Size{Width: 280, Height: 44})
			}
			s.Post(func() {
				if setCands != nil {
					setCands(cands)
				}
			})
		}
		commit := func(text string) {
			mu.Lock()
			buffer = ""
			mu.Unlock()
			s.InsertText(text)
			s.HidePanel()
			s.Post(func() {
				if setCands != nil {
					setCands(nil)
				}
			})
		}
		return keyboard.Instance{
			View: func(cx *core.Scope) core.Node {
				list := core.NewSignalFunc[[]string](cx, nil, slices.Equal)
				setCands = list.Set
				return core.View{
					Style: core.Style{Direction: core.Row, Gap: 8},
					Children: []core.Node{
						core.Each(list.Get, func(cand string) string { return cand }, func(_ *core.Scope, item func() string, _ func() int) core.Node {
							return base.Button{
								Label:    item(),
								Children: []core.Node{core.Text{Content: item()}},
								OnPress:  func(core.PressEvent) { commit(item()) },
							}
						}),
					},
				}
			},
			Handler: keyboard.Handler{
				OnKey: func(s *keyboard.Session, ev keyboard.KeyEvent) bool {
					if ev.Release || ev.Modifiers.Control || ev.Modifiers.Alt || ev.Modifiers.Platform {
						return false
					}
					if len(ev.Text) == 1 && ev.Text[0] >= 'a' && ev.Text[0] <= 'z' {
						mu.Lock()
						buffer += ev.Text
						mu.Unlock()
						update()
						return true
					}
					if ev.Key == "backspace" {
						mu.Lock()
						if len(buffer) > 0 {
							buffer = buffer[:len(buffer)-1]
							mu.Unlock()
							update()
							return true
						}
						mu.Unlock()
						return false
					}
					if ev.Key == "escape" {
						mu.Lock()
						if buffer != "" {
							buffer = ""
							mu.Unlock()
							update()
							return true
						}
						mu.Unlock()
						return false
					}
					return false
				},
				OnCommitComposition: func(s *keyboard.Session) {
					mu.Lock()
					buf := buffer
					buffer = ""
					mu.Unlock()
					if buf != "" {
						s.InsertText(buf)
						s.HidePanel()
					}
				},
			},
		}
	}

	h := nsgotest.StartKeyboard(t, factory, nsgotest.KeyboardMode(keyboard.ModePanel))
	if !h.TypeKey("n") || !h.TypeKey("i") {
		t.Fatal("IME should consume composing letters")
	}
	if got := h.MarkedText(); got != "ni" {
		t.Fatalf("MarkedText = %q, want ni", got)
	}
	if !h.PanelVisible() {
		t.Fatal("candidate panel should be visible while composing")
	}
	h.App().Find("role:button 你")
	h.App().Press("role:button 你")
	if got := h.Text(); got != "你" {
		t.Fatalf("Text = %q, want 你", got)
	}
	if h.MarkedText() != "" || h.PanelVisible() {
		t.Fatalf("expected composition cleared and panel hidden, marked=%q visible=%v", h.MarkedText(), h.PanelVisible())
	}
	// Backspace when not composing passes through to the host app.
	if h.TypeKey("backspace") {
		t.Fatal("backspace should pass through when buffer is empty")
	}
}

func TestStartKeyboardEmbeddedTouchActions(t *testing.T) {
	factory := func(s *keyboard.Session) keyboard.Instance {
		s.SetHeight(240)
		return keyboard.Instance{
			View: func(cx *core.Scope) core.Node {
				return core.View{
					Style: core.Style{Direction: core.Row, Gap: 4},
					Children: []core.Node{
						base.Button{Label: "A", Children: []core.Node{core.Text{Content: "A"}}, OnPress: func(core.PressEvent) { s.InsertText("a") }},
						base.Button{Label: "Del", Children: []core.Node{core.Text{Content: "Del"}}, OnPress: func(core.PressEvent) { s.DeleteBackward(1) }},
						base.Button{Label: "Next", Children: []core.Node{core.Text{Content: "Next"}}, OnPress: func(core.PressEvent) { s.NextInputMode() }},
						base.Button{Label: "Hide", Children: []core.Node{core.Text{Content: "Hide"}}, OnPress: func(core.PressEvent) { s.Dismiss() }},
					},
				}
			},
		}
	}

	h := nsgotest.StartKeyboard(t, factory,
		nsgotest.KeyboardMode(keyboard.ModeEmbedded),
		nsgotest.KeyboardInitialText("hi", "", "!"),
		nsgotest.KeyboardTraits(keyboard.Traits{
			Kind:                    keyboard.InputEmail,
			ReturnKey:               keyboard.ReturnSend,
			NeedsInputModeSwitchKey: true,
		}),
	)
	if h.Height() != 240 {
		t.Fatalf("Height = %v, want 240", h.Height())
	}
	h.App().Press("role:button A")
	if got := h.Context(); got.Before != "hia" || got.After != "!" {
		t.Fatalf("Context after insert = %+v", got)
	}
	h.App().Press("role:button Del")
	if got := h.Text(); got != "hi!" {
		t.Fatalf("Text after delete = %q, want hi!", got)
	}
	h.App().Press("role:button Next")
	h.App().Press("role:button Hide")
	if h.NextInputModeCount() != 1 || h.DismissCount() != 1 {
		t.Fatalf("next=%d dismiss=%d", h.NextInputModeCount(), h.DismissCount())
	}
}
