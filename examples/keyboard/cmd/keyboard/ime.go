package main

import (
	"slices"
	"strings"
	"sync"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/keyboard"
)

var demoLexicon = map[string][]string{
	"ni":     {"你", "泥", "拟", "逆"},
	"hao":    {"好", "号", "豪", "浩"},
	"nihao":  {"你好", "拟好"},
	"zhong":  {"中", "重", "种", "钟"},
	"wen":    {"文", "问", "闻", "温"},
	"shijie": {"世界"},
	"nsgo":   {"NSGo"},
}

type demoState struct {
	buffer     string
	candidates []string
	shifted    bool
}

func demoStateEqual(a, b demoState) bool {
	return a.buffer == b.buffer && a.shifted == b.shifted && slices.Equal(a.candidates, b.candidates)
}

func lookupDemoCandidates(buf string) []string {
	if buf == "" {
		return nil
	}
	if exact := demoLexicon[buf]; len(exact) > 0 {
		return append([]string(nil), exact...)
	}
	var out []string
	for k, vals := range demoLexicon {
		if strings.HasPrefix(k, buf) {
			out = append(out, vals[0])
			if len(out) >= 5 {
				break
			}
		}
	}
	if len(out) == 0 {
		return []string{buf}
	}
	return out
}

func newDemoIME(s *keyboard.Session) keyboard.Instance {
	var (
		mu       sync.Mutex
		st       demoState
		setState func(demoState)
	)

	syncUI := func() {
		mu.Lock()
		snap := demoState{
			buffer:     st.buffer,
			candidates: append([]string(nil), st.candidates...),
			shifted:    st.shifted,
		}
		mu.Unlock()

		if s.Mode() == keyboard.ModePanel {
			if snap.buffer == "" {
				s.SetMarkedText("", 0, 0)
				s.HidePanel()
			} else {
				s.SetMarkedText(snap.buffer, -1, -1)
				s.ShowPanel(core.Size{Width: 340, Height: 48})
			}
		} else {
			s.SetMarkedText(snap.buffer, -1, -1)
		}

		s.Post(func() {
			if setState != nil {
				setState(snap)
			}
		})
	}

	commit := func(text string) {
		mu.Lock()
		st.buffer = ""
		st.candidates = nil
		mu.Unlock()
		if text != "" {
			s.InsertText(text)
		}
		if s.Mode() == keyboard.ModePanel {
			s.HidePanel()
		}
		syncUI()
	}

	appendLetter := func(ch string) {
		mu.Lock()
		if s.Mode() == keyboard.ModeEmbedded && st.shifted {
			st.shifted = false
			mu.Unlock()
			commit(strings.ToUpper(ch))
			return
		}
		st.buffer += ch
		st.candidates = lookupDemoCandidates(st.buffer)
		mu.Unlock()
		syncUI()
	}

	backspace := func() bool {
		mu.Lock()
		if len(st.buffer) > 0 {
			st.buffer = st.buffer[:len(st.buffer)-1]
			st.candidates = lookupDemoCandidates(st.buffer)
			mu.Unlock()
			syncUI()
			return true
		}
		mu.Unlock()
		if s.Mode() == keyboard.ModeEmbedded {
			s.DeleteBackward(1)
			return true
		}
		return false
	}

	chooseIndex := func(idx int) bool {
		mu.Lock()
		if idx < 0 || idx >= len(st.candidates) {
			mu.Unlock()
			return false
		}
		chosen := st.candidates[idx]
		mu.Unlock()
		commit(chosen)
		return true
	}

	view := func(cx *core.Scope) core.Node {
		sig := core.NewSignalFunc(cx, demoState{}, demoStateEqual)
		setState = sig.Set
		if s.Mode() == keyboard.ModePanel {
			return renderPanelView(cx, sig, chooseIndex)
		}
		s.SetHeight(252)
		return renderEmbeddedView(cx, s, sig, appendLetter, func() { backspace() }, chooseIndex, commit, func() {
			mu.Lock()
			st.shifted = !st.shifted
			mu.Unlock()
			syncUI()
		})
	}

	handler := keyboard.Handler{
		OnKey: func(s *keyboard.Session, ev keyboard.KeyEvent) bool {
			if ev.Release || ev.Modifiers.Control || ev.Modifiers.Alt || ev.Modifiers.Platform {
				return false
			}
			if len(ev.Text) == 1 && ev.Text[0] >= 'a' && ev.Text[0] <= 'z' && !ev.Modifiers.Shift {
				appendLetter(ev.Text)
				return true
			}
			mu.Lock()
			composing := st.buffer != ""
			buf := st.buffer
			mu.Unlock()
			if !composing {
				return false
			}
			switch ev.Key {
			case "backspace":
				return backspace()
			case "escape":
				mu.Lock()
				st.buffer = ""
				st.candidates = nil
				mu.Unlock()
				syncUI()
				return true
			case "space":
				if chooseIndex(0) {
					return true
				}
				commit(buf)
				return true
			case "enter":
				commit(buf)
				return true
			case "1", "2", "3", "4", "5":
				idx := int(ev.Key[0] - '1')
				return chooseIndex(idx)
			}
			return false
		},
		OnCommitComposition: func(s *keyboard.Session) {
			mu.Lock()
			buf := st.buffer
			mu.Unlock()
			if buf != "" {
				commit(buf)
			}
		},
		OnReset: func(s *keyboard.Session) {
			mu.Lock()
			st.buffer = ""
			st.candidates = nil
			mu.Unlock()
			syncUI()
		},
	}

	return keyboard.Instance{View: view, Handler: handler}
}

func renderPanelView(_ *core.Scope, sig *core.Signal[demoState], choose func(int) bool) core.Node {
	return core.View{
		Style: core.Style{
			Width:        core.Pct(100),
			Height:       core.Pct(100),
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Padding:      core.Symmetric(10, 6),
			Gap:          8,
			Background:   core.RGB(0xF8F9FA),
			CornerRadius: 10,
			BorderWidth:  1,
			BorderColor:  core.RGB(0xD8DEE4),
		},
		Children: []core.Node{
			core.Text{
				ContentFunc: func() string { return sig.Get().buffer },
				Style:       core.Style{Color: core.RGB(0x57606A), FontSize: 13},
			},
			core.Each(func() []string { return sig.Get().candidates }, func(c string) string { return c }, func(_ *core.Scope, item func() string, index func() int) core.Node {
				return base.Button{
					Label: item(),
					Style: core.Style{
						Padding:      core.Symmetric(8, 4),
						Background:   core.RGB(0xFFFFFF),
						CornerRadius: 6,
					},
					Children: []core.Node{core.Text{ContentFunc: item}},
					OnPress:  func(core.PressEvent) { choose(index()) },
				}
			}),
		},
	}
}

var qwertyRows = [][]string{
	{"q", "w", "e", "r", "t", "y", "u", "i", "o", "p"},
	{"a", "s", "d", "f", "g", "h", "j", "k", "l"},
	{"z", "x", "c", "v", "b", "n", "m"},
}

func renderEmbeddedView(
	_ *core.Scope,
	s *keyboard.Session,
	sig *core.Signal[demoState],
	onLetter func(string),
	onBackspace func(),
	choose func(int) bool,
	commit func(string),
	onShift func(),
) core.Node {
	keyBtn := func(label string, grow float32, onPress func()) core.Node {
		return base.Button{
			Label: label,
			Style: core.Style{
				FlexGrow:       grow,
				Height:         core.Pt(40),
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Background:     core.RGB(0xFFFFFF),
				CornerRadius:   6,
			},
			Children: []core.Node{core.Text{Content: label}},
			OnPress:  func(core.PressEvent) { onPress() },
		}
	}

	var rows []core.Node
	rows = append(rows, core.View{
		Style: core.Style{Direction: core.Row, Height: core.Pt(36), Gap: 6, AlignItems: core.AlignCenter},
		Children: []core.Node{
			core.Each(func() []string { return sig.Get().candidates }, func(c string) string { return c }, func(_ *core.Scope, item func() string, index func() int) core.Node {
				return base.Button{
					Label: item(),
					Style: core.Style{
						Padding:      core.Symmetric(10, 4),
						Background:   core.RGB(0xE8EEF5),
						CornerRadius: 6,
					},
					Children: []core.Node{core.Text{ContentFunc: item}},
					OnPress:  func(core.PressEvent) { choose(index()) },
				}
			}),
		},
	})

	for idx, row := range qwertyRows {
		var keys []core.Node
		if idx == 2 {
			keys = append(keys, keyBtn("Shift", 1.5, onShift))
		}
		for _, k := range row {
			letter := k
			textFn := func() string {
				if sig.Get().shifted {
					return strings.ToUpper(letter)
				}
				return letter
			}
			keys = append(keys, base.Button{
				TestID:    "key-" + letter,
				LabelFunc: textFn,
				Style: core.Style{
					FlexGrow:       1,
					Height:         core.Pt(40),
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Background:     core.RGB(0xFFFFFF),
					CornerRadius:   6,
				},
				Children: []core.Node{core.Text{ContentFunc: textFn}},
				OnPress:  func(core.PressEvent) { onLetter(letter) },
			})
		}
		if idx == 2 {
			keys = append(keys, keyBtn("⌫", 1.5, onBackspace))
		}
		rows = append(rows, core.View{
			Style:    core.Style{Direction: core.Row, Gap: 4},
			Children: keys,
		})
	}

	bottom := []core.Node{
		keyBtn("Globe", 1.2, s.NextInputMode),
		keyBtn("Space", 4, func() {
			if !choose(0) {
				commit(" ")
			}
		}),
		keyBtn("Return", 1.6, func() {
			if buf := sig.Get().buffer; buf != "" {
				commit(buf)
			} else {
				commit("\n")
			}
		}),
		keyBtn("Hide", 1.2, s.Dismiss),
	}
	rows = append(rows, core.View{
		Style:    core.Style{Direction: core.Row, Gap: 4},
		Children: bottom,
	})

	return core.View{
		Style: core.Style{
			Width:      core.Pct(100),
			Height:     core.Pct(100),
			Padding:    core.All(6),
			Gap:        6,
			Background: core.RGB(0xD1D5DB),
		},
		Children: rows,
	}
}
