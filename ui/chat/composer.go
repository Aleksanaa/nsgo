package chat

import (
	"cmp"
	"strings"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/ui"
)

// Composer is a multiline editor card with send and stop and a row of
// the app's controls. Return sends on desktops and Shift+Return inserts a
// line; phones keep Return for lines. While Running, Stop shows, and a
// nonempty draft shows Send instead so the app can interrupt the run with
// the new message. Labels are the app's; it clears the draft in OnSend and
// owns cancelling in OnStop.
type Composer struct {
	Draft                             func() string
	OnDraftChange                     func(string)
	Label                             string
	Placeholder, SendLabel, StopLabel string
	// PlaceholderFunc replaces Placeholder and may change.
	PlaceholderFunc func() string
	Running         func() bool
	OnSend, OnStop  func()
	// Suggest offers rows for the query typed after "@" at the caret, as a Trigger of "@" that SuggestLabel names. Choosing a row replaces the "@" and the query with its Insert, or its Label when Insert is empty.
	Suggest func(query string) []Suggestion
	// SuggestLabel names Suggest's list for screen readers, such as "Mentions", apart from the editor's Label.
	SuggestLabel string
	// Triggers open lists of their own after Suggest's "@", such as commands after "/" at the draft's start, skills after "$" or issues after "#"; their texts are distinct, Suggest's among them. With no rows for a query nothing shows, and Return sends the draft, a command's included.
	Triggers []Trigger
	// Accessory holds controls in the card's bottom row, such as chips, and
	// shrinks; Trailing compact ones just before Send or Stop, which do not.
	Accessory, Trailing View
	// Attachments shows above the editor while HasAttachments is true.
	Attachments    View
	HasAttachments func() bool
	// Footer shows below the card while the software keyboard is hidden.
	Footer View
	// OnDropFiles makes the card take files dropped from other apps. It gets their URLs, which core.FileFromURL opens; reading them is the app's.
	OnDropFiles func(uris []string)
	// OnPaste hears what the user pastes, images and files included.
	OnPaste func(core.PasteEvent)
	// PasteBehavior is the editor's, as core.Input's: core.PasteReport keeps pasted text out of the draft, for OnPaste to handle, such as by attaching a large paste as a file.
	PasteBehavior core.PasteBehavior
	// AutoFocus focuses the editor as the composer mounts, as core.Input's.
	AutoFocus bool
	// Ref is the editor's, so Ref.Focus focuses it and core.FocusedRef returns it while it has the focus.
	Ref *core.Ref
	// OnFocus, OnBlur, OnSelectionChange and OnCaretMove are the editor's, as core.Input's; the card's border still follows the focus.
	OnFocus, OnBlur   func()
	OnSelectionChange func(core.TextRange)
	OnCaretMove       func(core.CaretEvent)
	// SendDisabled holds Send while attachments are prepared, and
	// StopDisabled keeps Stop shown but inactive. Editing stays on.
	SendDisabled, StopDisabled func() bool
	// Glass puts the card on glass, for a FloatingConversation; its
	// State measures it, for the edge's blur. The footer stays off the glass
	// so the card stays light.
	Glass bool
	State *ConversationState
	// TestID names the composer; its editor is TestID+"-input" and its suggestions TestID+"-suggestions", or "composer" and "composer-suggestions" when TestID is empty.
	TestID string
}

// Suggestion is a Composer's row: a SuggestItem and the icon drawn before it.
type Suggestion struct {
	base.SuggestItem
	Icon func() *core.SVG
}

// Trigger is a text that opens a Composer's list of suggestions of its own.
type Trigger struct {
	// Text starts the query, such as "/", "@" when empty.
	Text string
	// AtStart opens the list only on the Text that starts the draft, as for commands.
	AtStart bool
	// Label names the list for screen readers, such as "Commands", apart from the editor's Label.
	Label string
	// Suggest offers rows for the query typed after Text at the caret.
	Suggest func(query string) []Suggestion
	// OnAccept hears a row chosen and returns the text that replaces Text and the query: row.Text() inserts the row as when OnAccept is nil, and "" removes them, for a row that attaches an item or runs a command instead.
	OnAccept func(row Suggestion, index int) string
}

// Render implements core.Node.
func (m Composer) Render(cx *core.Scope) core.Node {
	colors := tonesOf(cx)
	draft := func() string {
		if m.Draft == nil {
			return ""
		}
		return m.Draft()
	}
	empty := func() bool { return strings.TrimSpace(draft()) == "" }
	running := func() bool { return is(m.Running) }
	canSend := func() bool { return !empty() && !is(m.SendDisabled) }
	send := func() {
		if m.OnSend != nil && core.Untracked(cx, canSend) {
			m.OnSend()
		}
	}
	focused, dragging := core.NewSignal(cx, false), core.NewSignal(cx, false)
	height := core.NewSignal(cx, core.Points(chatEditorLine))
	// Suggest is the first trigger, "@".
	var triggers []Trigger
	if m.Suggest != nil {
		triggers = append(triggers, Trigger{Text: "@", Label: m.SuggestLabel, Suggest: m.Suggest})
	}
	triggers = append(triggers, m.Triggers...)
	// listed follows the rows showing, for the editor's Expanded, and shown is what the open trigger's Suggest last returned.
	var suggest *core.Suggest
	var listed *core.Signal[bool]
	var shown []Suggestion
	if len(triggers) > 0 {
		opts := make([]core.SuggestTrigger, len(triggers))
		for i, t := range triggers {
			triggers[i].Text = cmp.Or(t.Text, "@")
			opts[i] = core.SuggestTrigger{Text: triggers[i].Text, AtStart: t.AtStart}
		}
		suggest, listed = core.NewSuggest(cx, core.SuggestOptions{Triggers: opts}), core.NewSignal(cx, false)
	}
	// opened is the trigger the open query follows.
	opened := func() Trigger {
		text := suggest.Trigger()
		for _, t := range triggers {
			if t.Text == text {
				return t
			}
		}
		return Trigger{}
	}
	submit := core.SubmitBehaviorNewline
	if cx.Env().Desktop() {
		submit = core.SubmitBehaviorSubmit
	}
	// Parts are named after the composer's TestID, so two composers' editors differ.
	editorID, suggestionsID := "composer", "composer-suggestions"
	if m.TestID != "" {
		editorID, suggestionsID = m.TestID+"-input", m.TestID+"-suggestions"
	}
	editor := base.Input{Value: draft, OnChange: m.OnDraftChange, Multiline: true, SubmitBehavior: submit, Label: m.Label, Placeholder: m.Placeholder, PlaceholderFunc: m.PlaceholderFunc, TestID: editorID, Suggest: suggest, AutoFocus: m.AutoFocus, Ref: m.Ref,
		OnSubmit:      func(string) { send() },
		OnPaste:       m.OnPaste,
		PasteBehavior: m.PasteBehavior,
		OnFocus: func() {
			focused.Set(true)
			if m.OnFocus != nil {
				m.OnFocus()
			}
		},
		OnBlur: func() {
			focused.Set(false)
			if m.OnBlur != nil {
				m.OnBlur()
			}
		},
		OnSelectionChange:   m.OnSelectionChange,
		OnCaretMove:         m.OnCaretMove,
		OnContentSizeChange: func(s core.Size) { height.Set(min(10*chatEditorLine, max(chatEditorLine, s.Height))) },
		Style:               core.Style{Padding: core.Edges{Top: 2, Right: 14, Left: 14}, MinHeight: core.Pt(40), FontSize: 13.5, LineHeight: chatEditorLine, TextAlignVertical: core.TextAlignVerticalTop},
		StyleFunc: func() core.Style {
			return core.Style{Height: core.Pt(height.Get() + 2), Color: colors.Text(), PlaceholderColor: colors.Faint(), SelectionColor: cx.Palette().Selection, CaretColor: colors.Accent()}
		}}
	if suggest != nil {
		// A combobox while it suggests, as base.Combobox's field is.
		editor.Role, editor.Expanded = core.RoleCombobox, listed.Get
	}
	var row []core.Node
	var accessory []core.Node
	if m.Accessory != nil {
		accessory = append(accessory, core.Func(m.Accessory))
	}
	row = append(row, core.View{Style: core.Style{Direction: core.Row, FlexGrow: 1, FlexShrink: core.Shrink(1), MinWidth: core.Pt(0), AlignItems: core.AlignCenter, Gap: 4}, Children: accessory})
	if m.Trailing != nil {
		row = append(row, core.View{Style: core.Style{Direction: core.Row, FlexShrink: core.NoShrink, AlignItems: core.AlignCenter, Gap: 8}, Children: []core.Node{core.Func(m.Trailing)}})
	}
	row = append(row, core.Dynamic(func(cx *core.Scope) core.Node {
		if running() && empty() {
			return chatPill{Label: m.StopLabel, Disabled: m.StopDisabled, OnPress: m.OnStop, Background: func() core.Color {
				if is(m.StopDisabled) {
					return colors.chatOverlayStrong()
				}
				return ui.Alpha(colors.Danger(), 0.14)
			}, Foreground: func() core.Color {
				if is(m.StopDisabled) {
					return colors.Muted()
				}
				return colors.Danger()
			}}
		}
		return chatPill{Label: m.SendLabel, Disabled: func() bool { return !canSend() }, OnPress: send, Background: func() core.Color {
			if canSend() {
				return colors.AccentFill()
			}
			return colors.chatOverlayStrong()
		}, Foreground: func() core.Color {
			if canSend() {
				return colors.OnAccent()
			}
			return colors.Muted()
		}}
	}))
	var body []core.Node
	if m.Attachments != nil {
		body = append(body, core.Show{When: func() bool { return is(m.HasAttachments) }, Then: func(*core.Scope) core.Node {
			return core.View{Style: core.Style{Direction: core.Row, Wrap: core.Wrap, Gap: 6, Padding: core.Edges{Right: 10, Bottom: 6, Left: 10}}, Children: []core.Node{core.Func(m.Attachments)}}
		}})
	}
	body = append(body, editor)
	if suggest != nil {
		// With no rows nothing shows, and Return sends. A phone's keyboard sends no arrow keys, so there a row is chosen by tapping it, which leaves the keyboard up and the field focused.
		body = append(body, ui.SuggestList{Suggest: suggest, Placement: core.PlaceTop, LabelFunc: func() string { return opened().Label }, TestID: suggestionsID,
			Items: func(query string) []base.SuggestItem {
				shown = nil
				if t := opened(); t.Suggest != nil {
					shown = t.Suggest(query)
				}
				out := make([]base.SuggestItem, len(shown))
				for i, row := range shown {
					out[i] = row.SuggestItem
				}
				return out
			},
			Leading: func(_ base.SuggestItem, i int) core.Node {
				if i < len(shown) && shown[i].Icon != nil {
					return ui.IconOf(shown[i].Icon, 15, colors.Muted)
				}
				return nil
			},
			OnAccept: func(_ base.SuggestItem, i int) string {
				if t := opened(); t.OnAccept != nil {
					return t.OnAccept(shown[i], i)
				}
				return shown[i].Text()
			},
			OnOpen: func() { listed.Set(true) }, OnClose: func() { listed.Set(false) }})
	}
	body = append(body, core.View{Style: core.Style{Direction: core.Row, MinWidth: core.Pt(0), Margin: core.Edges{Top: 8}, Padding: core.Symmetric(0, 10), AlignItems: core.AlignCenter, Gap: 8}, Children: row})
	card := core.View{Style: core.Style{MinWidth: core.Pt(0), Padding: core.Symmetric(10, 0), CornerRadius: 13, BorderWidth: 1, FlexShrink: core.NoShrink},
		StyleFunc: func() core.Style {
			surface := colors.Surface()
			if dragging.Get() {
				surface = ui.Mix(surface, colors.Text(), 0.09)
			}
			border := colors.Border()
			switch {
			case dragging.Get():
				border = ui.Alpha(colors.Accent(), 0.7)
			case focused.Get():
				border = colors.chatStrongBorder()
			}
			s := core.Style{Background: surface, BorderColor: border, Shadows: []core.BoxShadow{ui.Shadow(0, 2, 8, 0, ui.Black(0.04))}}
			if m.Glass {
				s = s.Merge(chatGlass(ui.Alpha(surface, 0.6)))
				// A dragged file still lights the edge the glass otherwise draws.
				if !dragging.Get() {
					s.BorderColor = chatGlassEdge(cx, border)
				}
			}
			return s
		}, Children: body}
	if m.State != nil {
		// The transcript's edge blurs only while a composer stands over it.
		composers := m.State.composers
		composers.Update(func(n int) int { return n + 1 })
		cx.Cleanup(func() { composers.Update(func(n int) int { return n - 1 }) })
		// Only a single empty line with no attachments shows the card at rest.
		card.OnLayout = func(b core.Bounds) {
			if core.Untracked(cx, func() bool { return draft() == "" && !is(m.HasAttachments) }) {
				m.State.card.Set(b.Size.Height)
			}
		}
		if m.Footer != nil {
			m.State.footer.Set(FooterHeight)
		} else {
			m.State.footer.Set(0)
		}
	}
	if m.OnDropFiles != nil {
		card.OnFileDragEnter = func() { dragging.Set(true) }
		card.OnFileDragLeave = func() { dragging.Set(false) }
		card.OnFileDrop = func(uris []string) { dragging.Set(false); m.OnDropFiles(uris) }
	}
	children := []core.Node{card}
	if m.Footer != nil {
		children = append(children, core.Show{When: func() bool { return cx.Env().KeyboardHeight() == 0 }, Then: func(*core.Scope) core.Node {
			return core.View{Style: core.Style{Direction: core.Row, MinWidth: core.Pt(0), Height: core.Pt(FooterHeight), Padding: core.Edges{Top: 4, Right: 10, Left: 10}, AlignItems: core.AlignCenter, Gap: 2},
				Children: []core.Node{core.Func(m.Footer)}}
		}})
	}
	return core.View{TestID: m.TestID, Style: core.Style{MinWidth: core.Pt(0), FlexShrink: core.NoShrink}, Children: children}
}

// FooterHeight is the height of a composer's Footer.
const FooterHeight core.Points = 28

// chatEditorLine is a line of the composer's editor.
const chatEditorLine core.Points = 20

// chatPill is Send or Stop: a capsule of text.
type chatPill struct {
	Label                  string
	Disabled               func() bool
	OnPress                func()
	Background, Foreground func() core.Color
}

// Render implements core.Node.
func (p chatPill) Render(cx *core.Scope) core.Node {
	return base.Button{Label: p.Label, Disabled: p.Disabled, OnPress: func(core.PressEvent) {
		if p.OnPress != nil {
			p.OnPress()
		}
	},
		Style: core.Style{Height: core.Pt(26), Padding: core.Symmetric(0, 12), FlexShrink: core.NoShrink, CornerRadius: 13, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Disabled: &core.Style{Cursor: core.CursorDefault}},
		StyleFunc: func() core.Style {
			return core.Style{Background: p.Background(), Hover: &core.Style{Opacity: core.Alpha(0.9)}, Active: &core.Style{Opacity: core.Alpha(0.8)}, FocusVisible: ui.FocusRing(cx, 2)}
		},
		Children: []core.Node{ui.Text(p.Label, 12.5, ui.Semibold, p.Foreground)}}
}

// IconAction is a named icon button with a tooltip, for a turn's
// actions or the composer's slots. Active marks a choice in Tint, such as
// a rating; Label and Icon may follow it through LabelFunc and IconFunc.
type IconAction struct {
	Label     string
	LabelFunc func() string
	Icon      func() *core.SVG
	IconFunc  func() *core.SVG
	Active    func() bool
	Tint      func() core.Color
	Disabled  func() bool
	OnPress   func()
	TestID    string
}

// Render implements core.Node.
func (a IconAction) Render(cx *core.Scope) core.Node {
	colors := tonesOf(cx)
	name := a.IconFunc
	if name == nil {
		name = a.Icon
	}
	tint := func() core.Color {
		if is(a.Active) && a.Tint != nil {
			return a.Tint()
		}
		return colors.Muted()
	}
	button := base.Button{Label: a.Label, LabelFunc: a.LabelFunc, Selected: a.Active, Disabled: a.Disabled, TestID: a.TestID, OnPress: func(core.PressEvent) {
		if a.OnPress != nil {
			a.OnPress()
		}
	},
		Style: core.Style{Group: "chat-action", Width: core.Pt(26), Height: core.Pt(26), FlexShrink: core.NoShrink, CornerRadius: 6, AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
			Disabled: ui.Dimmed()},
		StyleFunc: func() core.Style {
			return core.Style{Hover: &core.Style{Background: colors.chatOverlay()}, FocusVisible: ui.FocusRing(cx, 2)}
		},
		Children: []core.Node{core.View{StyleFunc: func() core.Style {
			return core.Style{Color: tint(), GroupStyle: &core.GroupStyle{Name: "chat-action", Hover: &core.Style{Color: colors.Text()}}}
		}, Children: []core.Node{ui.IconOf(name, 14, ui.Inherited)}}}}
	return ui.Tooltip{Text: a.Label, TextFunc: a.LabelFunc, Trigger: button}
}
