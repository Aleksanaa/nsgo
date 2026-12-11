package ui

import (
	"slices"

	"github.com/nsgo-dev/nsgo/base/locales"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
	"github.com/nsgo-dev/nsgo/mobile"
)

// navEdgeTail is how far a soft edge's blur runs past its bars.
const navEdgeTail core.Points = 24

// systemHeader reports whether a page shows the platform's header, iOS's navigation bar or Android's toolbar, rather than NavHeader, which a watch and a web build that runs as them show: where mobile's system components show.
func systemHeader(cx *core.Scope) bool { return mobile.IsAvailable(cx) }

// nativeHeaderSearch reports whether the platform hosts a screen's Search field
// natively (UISearchController on iOS, expandable SearchView on Android, or
// NSSearchToolbarItem in the window toolbar on macOS) instead of drawing an
// inline search field in NavHeader.
func nativeHeaderSearch(cx *core.Scope) bool {
	if systemHeader(cx) {
		return true
	}
	return cx.Env().OS() == core.OSMacOS && !cx.Env().Simulated()
}

// transparentHeader reports whether the system's header lies over the page's content without a background, which scrolls under it with a progressive blur: iOS's and Android's.
func transparentHeader(cx *core.Scope) bool {
	return systemHeader(cx)
}

// NavInset is the room to leave at the top of a page's content that does not scroll for a NavPage's system header, and 0 where the header takes room of its own. Scroll views under the header are inset already. It is tracked as the safe area changes.
func NavInset(cx *core.Scope) core.Points {
	if !transparentHeader(cx) {
		return 0
	}
	return core.Insets(cx).Top
}

// NavHeader is the bar at the top of a page: a back button named BackLabel while OnBack is set, the title, an optional Search field, and the app's views at either end. On iOS and Android NavPage gives the title, Search and views to the system's header, whose own back button pops the page, so OnBack and BackLabel go unused there. On macOS NavPage hosts Search in the window toolbar via NSSearchToolbarItem.
type NavHeader struct {
	Title string
	// TitleFunc replaces Title as the graph changes.
	TitleFunc func() string
	OnBack    func()
	BackLabel string
	Leading   []core.Node
	Trailing  []core.Node
	// Search puts a search field in the header: native on iOS, Android, and
	// macOS, and an inline search input in the drawn header elsewhere.
	Search *core.HeaderSearch
	// Scroll is the page's scroll view, ScrollFunc when it changes: under iOS's and Android's system headers it blurs progressively toward the top.
	Scroll     *core.Ref
	ScrollFunc func() *core.Ref
	// Symbols has iOS's system header show its own buttons for what takes presses in Trailing, one each in order, as the back button is drawn.
	Symbols func() []core.HeaderSymbol
	TestID  string
}

// Render implements core.Node.
func (h NavHeader) Render(cx *core.Scope) core.Node {
	colors := ColorsOf(cx)
	var children []core.Node
	if h.OnBack != nil {
		children = append(children, IconButton{Icon: lucide.ChevronLeft, Label: h.BackLabel, Size: 32, OnPress: h.OnBack})
	}
	children = append(children, h.Leading...)
	children = append(children, core.Text{Content: h.Title, ContentFunc: h.TitleFunc, MaxLines: 1, Role: core.RoleHeader,
		Style: TypeTitle.Merge(core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1)}), StyleFunc: Colored(colors.Text)})
	var scopeRow core.Node
	if h.Search != nil {
		fieldNode, scopesNode := renderNavHeaderSearch(cx, colors, *h.Search)
		children = append(children, fieldNode)
		scopeRow = scopesNode
	}
	children = append(children, h.Trailing...)
	barRow := core.View{Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
		MinHeight: core.Pt(44), Padding: core.Symmetric(0, 12), PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}},
		Children: children}
	if scopeRow == nil {
		return core.View{TestID: h.TestID, Style: core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8,
			MinHeight: core.Pt(44), Padding: core.Symmetric(0, 12), PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}, Borders: core.Edges{Bottom: 1}},
			StyleFunc: func() core.Style {
				return core.Style{Background: colors.Surface(), BorderColors: core.EdgeColors{Bottom: colors.Line()}}
			}, Children: children}
	}
	return core.View{TestID: h.TestID, Style: core.Style{Direction: core.Column, Borders: core.Edges{Bottom: 1}},
		StyleFunc: func() core.Style {
			return core.Style{Background: colors.Surface(), BorderColors: core.EdgeColors{Bottom: colors.Line()}}
		}, Children: []core.Node{barRow, scopeRow}}
}

func renderNavHeaderSearch(cx *core.Scope, colors Colors, hs core.HeaderSearch) (core.Node, core.Node) {
	hs.Scopes = slices.Clone(hs.Scopes)
	localText := core.NewSignal(cx, hs.Text)
	localScope := core.NewSignal(cx, hs.SelectedScope)
	focused := core.NewSignal(cx, false)
	fieldRef := &core.Ref{}

	getText := hs.TextFunc
	if getText == nil {
		getText = localText.Get
	}
	getPlaceholder := func() string {
		if hs.PlaceholderFunc != nil {
			if p := hs.PlaceholderFunc(); p != "" {
				return p
			}
		} else if hs.Placeholder != "" {
			return hs.Placeholder
		}
		return locales.ListSearch(cx)
	}
	getScopes := hs.ScopesFunc
	if getScopes == nil {
		getScopes = func() []string { return hs.Scopes }
	}
	getScope := hs.SelectedScopeFunc
	if getScope == nil {
		getScope = localScope.Get
	}

	onChange := func(s string) {
		if hs.TextFunc == nil {
			localText.Set(s)
		}
		if hs.OnChange != nil {
			hs.OnChange(s)
		}
	}
	onCancel := func() {
		had := core.Untracked(cx, getText) != ""
		if hs.TextFunc == nil {
			localText.Set("")
		}
		if had && hs.OnChange != nil {
			hs.OnChange("")
		}
		if hs.OnCancel != nil {
			hs.OnCancel()
		}
		fieldRef.Blur()
	}

	escapeKey := core.Show{When: focused.Get, Then: func(cx *core.Scope) core.Node {
		cx.OnKeyWith("escape", core.KeyOptions{When: core.KeyAlways}, onCancel)
		return nil
	}}

	searchBox := core.View{
		Style: core.Style{
			Direction:  core.Row,
			AlignItems: core.AlignCenter,
			Gap:        6,
			Height:     core.Pt(fieldHeight(cx)),
			MinWidth:   core.Pt(140),
			Width:      core.Pt(220),
			FlexShrink: core.Shrink(1),
			Padding:    core.Symmetric(0, 8),
		},
		StyleFunc: func() core.Style {
			s := core.Style{
				Background:   colors.Field(),
				BorderWidth:  1,
				BorderColor:  colors.FieldBorder(),
				CornerRadius: RadiusControl,
				Hover:        &core.Style{BorderColor: Mix(colors.FieldBorder(), colors.Text(), 0.25)},
			}
			if focused.Get() {
				s.BorderColor, s.Hover = colors.Accent(), nil
			}
			return s
		},
		Children: []core.Node{
			escapeKey,
			Icon(lucide.Search, 14, colors.Muted),
			core.Input{
				Ref:             fieldRef,
				Value:           getText,
				PlaceholderFunc: getPlaceholder,
				LabelFunc:       getPlaceholder,
				Role:            core.RoleSearchField,
				ReturnKeyType:   core.ReturnKeySearch,
				SubmitBehavior:  core.SubmitBehaviorSubmit,
				TestID:          hs.TestID,
				OnChange:        onChange,
				OnSubmit:        hs.OnSubmit,
				OnFocus:         func() { focused.Set(true) },
				OnBlur:          func() { focused.Set(false) },
				Style:           core.Style{FlexGrow: 1, FlexShrink: core.Shrink(1), Height: core.Pt(fieldHeight(cx) - 2), FontSize: 13},
				StyleFunc: func() core.Style {
					return core.Style{
						Color:            colors.Text(),
						PlaceholderColor: colors.Faint(),
						SelectionColor:   cx.Palette().Selection,
						CaretColor:       colors.Accent(),
					}
				},
			},
			core.Show{When: func() bool { return getText() != "" }, Then: func(cx *core.Scope) core.Node {
				return IconButton{
					Icon:    lucide.X,
					Label:   locales.ListClear(cx),
					Size:    22,
					Variant: IconButtonGhost,
					OnPress: onCancel,
				}
			}},
		},
	}

	var scopesNode core.Node
	if hs.ScopesFunc != nil || len(hs.Scopes) > 0 {
		scopesNode = core.Show{
			When: func() bool { return len(getScopes()) > 0 },
			Then: func(cx *core.Scope) core.Node {
				return core.Dynamic(func(cx *core.Scope) core.Node {
					scopes := getScopes()
					tabs := make([]core.Node, 0, len(scopes))
					for i, title := range scopes {
						idx := i
						lbl := title
						tabs = append(tabs, core.View{
							Role:     core.RoleTab,
							Label:    lbl,
							Selected: func() bool { return getScope() == idx },
							OnPress: func(core.PressEvent) {
								if hs.SelectedScopeFunc == nil {
									localScope.Set(idx)
								}
								if hs.OnScopeChange != nil {
									hs.OnScopeChange(idx)
								}
							},
							Style: core.Style{
								Padding:        core.Symmetric(4, 10),
								CornerRadius:   RadiusControl,
								AlignItems:     core.AlignCenter,
								JustifyContent: core.JustifyCenter,
							},
							StyleFunc: func() core.Style {
								if getScope() == idx {
									return core.Style{Background: colors.AccentFill()}
								}
								return core.Style{Background: colors.Field()}
							},
							Children: []core.Node{
								core.Text{
									Content: lbl,
									Style:   TypeCaption,
									StyleFunc: func() core.Style {
										if getScope() == idx {
											return core.Style{Color: colors.OnAccent()}
										}
										return core.Style{Color: colors.Text()}
									},
								},
							},
						})
					}
					return core.View{
						Role:     core.RoleTabList,
						Style:    core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 6, Padding: core.Edges{Left: 12, Right: 12, Bottom: 8}, PaddingEnv: core.EnvEdges{Left: core.EnvSafeArea, Right: core.EnvSafeArea}},
						Children: tabs,
					}
				})
			},
		}
	}
	return searchBox, scopesNode
}
