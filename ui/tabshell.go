package ui

import (
	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/mobile"
	"github.com/nsgo-dev/nsgo/mobile/locales"
)

// ShellTabVariant is how a ShellTab draws in the drawn tab bar.
type ShellTabVariant uint8

const (
	// ShellTabDefault draws the item in the bar's regular muted/accent style. It is the default.
	ShellTabDefault ShellTabVariant = iota
	// ShellTabAccent draws the item filled with the accent, such as a compose "+" action button in the bar.
	ShellTabAccent
)

// ShellTab is a top-level section of a TabShell, or an action button in its bar when OnPress is set.
type ShellTab struct {
	Text     string
	TextFunc func() string
	// Label is what assistive technology reads for the tab or action button, Text when empty: give it to an icon-only item.
	Label     string
	LabelFunc func() string
	// Icon draws the tab's SVG, in the system tab bar on iOS and Android too wherever SystemIcon names no SF Symbol or drawable there.
	Icon func() *core.SVG
	// SystemIcon is the platform's name for the tab's icon on iOS and Android, as mobile.TabBarItem's Icon.
	SystemIcon string
	// Badge is the mark at the tab's icon corner, or beside a text-only tab's label, on the system and drawn bars. The zero value clears it.
	Badge func() mobile.TabBadge
	// Content is the section, such as a base.Nav's stack of pages. It is
	// built when the tab is first selected and kept while others show.
	// Ignored when OnPress is set.
	Content func(cx *core.Scope) core.Node
	// OnPress makes this item an action button in the bar instead of a
	// selectable section: pressing it runs OnPress without changing
	// Selected, it maps to an accessibility button rather than a tab, and
	// a TabShell with an action item draws its bar on every platform.
	OnPress func()
	// Variant chooses how the item draws in the drawn bar (ShellTabDefault or ShellTabAccent).
	Variant ShellTabVariant
	// TestID names the tab or action button in the drawn bar and the item's identifier on the system bars.
	TestID string
	// SectionTestID names the section's container view.
	SectionTestID string
}

// TabShell is an app's top-level sections beside a drawn tab bar, which keeps clear of its edge's safe area, or the system's where every tab is a section with a SystemIcon or an Icon, on any edge on iOS and on the bottom edge on Android. A tab with OnPress set is an action button rather than a section, so a shell with an action draws its bar on every platform. On the bottom edge iOS's floats over the sections, which keep what they must show clear of it with TabBarInset. Every other bar takes room of its own, and the safe area of the sections on the bar's edge (core.Insets, core.EnvSafeArea) is 0 while it shows. Set Edge (or EdgeFunc) to mobile.TabBarLeading or mobile.TabBarTrailing to draw the bar vertically along that edge, or mobile.TabBarAutomatic to follow core.Env.VerticalBarEdge. The Selected tab's content fills the rest; Selected is the app's, set from OnChange. The bar hides while the software keyboard shows, so content padded by core.EnvKeyboard meets the keyboard without an offset. It keeps this form at every window width.
type TabShell struct {
	Tabs     []ShellTab
	Selected func() int
	OnChange func(index int)
	// Edge places the tab bar along the bottom (the default), the leading
	// or trailing edge (drawn vertically), or lets the system choose via
	// core.Env.VerticalBarEdge (mobile.TabBarAutomatic). EdgeFunc binds it
	// reactively.
	Edge     mobile.TabBarEdge
	EdgeFunc func() mobile.TabBarEdge
	// BarHidden hides the system or drawn bar while it reports true, and restores the section's safe area and TabBarInset.
	BarHidden func() bool
	// Label names the bar for assistive technology.
	Label     string
	LabelFunc func() string
	TestID    string
}

// tabBarInsetKey provides a floating tab bar's inset to its sections.
var tabBarInsetKey = core.NewKey[func() core.Points]("tabBarInset", nil)

// TabBarInset is how much of a TabShell section's bottom the floating tab
// bar covers, read in a StyleFunc: 0 where the bar takes room of its own.
func TabBarInset(cx *core.Scope) core.Points {
	if inset := tabBarInsetKey.Use(cx); inset != nil {
		return inset()
	}
	return 0
}

// Render implements core.Node.
func (s TabShell) Render(cx *core.Scope) core.Node {
	colors := ColorsOf(cx)
	defaultSelected := 0
	for i, tab := range s.Tabs {
		if tab.OnPress == nil {
			defaultSelected = i
			break
		}
	}
	selected := func() int {
		if s.Selected == nil {
			return defaultSelected
		}
		return s.Selected()
	}
	change := func(i int) {
		if s.OnChange != nil {
			s.OnChange(i)
		}
	}
	env := cx.Env()
	resolvedEdge := func() mobile.TabBarEdge {
		edge := s.Edge
		if s.EdgeFunc != nil {
			edge = s.EdgeFunc()
		}
		return edge.Resolve(env)
	}
	hasSystem := s.hasSystemBar(cx)
	useNative := func() bool {
		if !hasSystem {
			return false
		}
		return env.OS() == core.OSIOS || resolvedEdge() == mobile.TabBarBottom
	}
	floating := func() bool {
		return env.OS() == core.OSIOS && hasSystem && resolvedEdge() == mobile.TabBarBottom
	}
	hidden := func() bool { return s.BarHidden != nil && s.BarHidden() }
	var sections []core.Node
	for i, tab := range s.Tabs {
		if tab.OnPress != nil {
			continue
		}
		// A section is built when first selected, then hidden while others
		// show, keeping its state.
		seen := false
		sections = append(sections, core.View{TestID: tab.SectionTestID, Children: []core.Node{core.Show{
			When: func() bool { seen = seen || selected() == i; return seen },
			Then: func(cx *core.Scope) core.Node {
				if tab.Content == nil {
					return nil
				}
				// A bar that takes room of its own keeps clear of its edge's safe area itself, so the section ends beside it; while floating, hidden, or covered by the keyboard, the section keeps its safe area.
				outer := core.InsetsFunc(cx)
				core.ProvideInsets(cx, func() core.Edges {
					in := outer()
					if floating() || env.KeyboardHeight() > 0 || hidden() {
						return in
					}
					switch resolvedEdge() {
					case mobile.TabBarLeading:
						if env.RTL() {
							in.Right = 0
						} else {
							in.Left = 0
						}
					case mobile.TabBarTrailing:
						if env.RTL() {
							in.Left = 0
						} else {
							in.Right = 0
						}
					default:
						in.Bottom = 0
					}
					return in
				})
				return tab.Content(cx)
			}}},
			StyleFunc: func() core.Style {
				s := FillRest
				if selected() != i {
					s.Display = core.DisplayNone
				}
				return s
			}})
	}
	height := core.NewSignal(cx, core.Points(0))
	tabBarInsetKey.Provide(cx, func() core.Points {
		if !floating() || env.KeyboardHeight() > 0 || hidden() {
			return 0
		}
		return height.Get()
	})
	return core.View{TestID: s.TestID, Style: FillRest, StyleFunc: func() core.Style {
		st := core.Style{Background: colors.Background(), Color: colors.Text()}
		switch resolvedEdge() {
		case mobile.TabBarLeading:
			st.Direction = core.RowReverse
		case mobile.TabBarTrailing:
			st.Direction = core.Row
		default:
			st.Direction = core.Column
		}
		return st
	}, Children: []core.Node{
		core.View{Style: FillRest, Children: sections},
		core.View{Children: []core.Node{s.bar(cx, selected, change, resolvedEdge, useNative)}, OnLayout: func(b core.Bounds) { height.Set(b.Size.Height) },
			StyleFunc: func() core.Style {
				var st core.Style
				if floating() {
					st = core.Style{Position: core.Absolute, Right: core.Pt(0), Bottom: core.Pt(0), Left: core.Pt(0)}
				} else if resolvedEdge() != mobile.TabBarBottom {
					st = core.Style{Direction: core.Column}
				}
				if env.KeyboardHeight() > 0 || hidden() {
					st.Display = core.DisplayNone
				}
				return st
			}},
	}}
}

// bar is the tab bar: the tabs' icons over their text, the selected
// one in the accent.
func (s TabShell) bar(cx *core.Scope, selected func() int, change func(int), resolvedEdge func() mobile.TabBarEdge, useNative func() bool) core.Node {
	label := s.Label
	if s.LabelFunc != nil {
		label = ""
	}
	nativeBar := func(*core.Scope) core.Node {
		return mobile.TabBar{ItemsFunc: s.systemItems,
			Selected: selected, OnChange: change, EdgeFunc: resolvedEdge, Label: label, LabelFunc: s.LabelFunc,
			Style: core.Style{FlexGrow: 1}, TestID: "tab-bar"}
	}
	drawnBar := func(cx *core.Scope) core.Node {
		colors := ColorsOf(cx)
		var tabs []core.Node
		for i, tab := range s.Tabs {
			text := tab.Text
			if tab.TextFunc != nil {
				text = ""
			}
			hasText := tab.Text != "" || tab.TextFunc != nil
			var content []core.Node
			if tab.Icon != nil {
				content = append(content, shellTabBadge(Icon(tab.Icon, 22, Inherited), tab.Badge, colors.Danger))
			}
			if hasText || tab.Icon == nil {
				caption := core.Text{Content: text, ContentFunc: tab.TextFunc,
					Style: TypeCaption.Merge(core.Style{FontWeight: Medium}), MaxLines: 1}
				if tab.TextFunc != nil && tab.Icon != nil {
					caption.StyleFunc = func() core.Style {
						if tab.TextFunc() == "" {
							return core.Style{Display: core.DisplayNone}
						}
						return core.Style{}
					}
				}
				var node core.Node = caption
				if tab.Icon == nil {
					node = shellTabBadge(node, tab.Badge, colors.Danger)
				}
				content = append(content, node)
			}
			itemLabel, itemLabelFunc := textBinding(tab.Label, tab.LabelFunc, tab.Text, tab.TextFunc)
			itemStyle := core.Style{AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter,
				Gap: 2, CornerRadius: RadiusControl, BorderCurve: core.BorderCurveContinuous, Transition: quick}
			styleFunc := func() core.Style {
				var st core.Style
				if tab.Variant == ShellTabAccent {
					p := cx.Palette()
					st = core.Style{Background: p.Accent, Color: colors.OnAccent(),
						Hover: &core.Style{Background: p.AccentHover}, Active: &core.Style{Background: p.AccentPressed},
						FocusVisible: FocusRing(cx, 2)}
				} else {
					st = core.Style{Color: colors.Muted(), Hover: &core.Style{Color: colors.Text()},
						Active: &core.Style{Background: colors.Pressed()}, FocusVisible: FocusRing(cx, -2)}
					if tab.OnPress == nil {
						st.Selected = &core.Style{Color: colors.Accent()}
					}
				}
				if resolvedEdge() == mobile.TabBarBottom {
					st.FlexGrow = 1
					st.FlexBasis = core.Pt(0)
					st.MinWidth = core.Pt(0)
					st.MinHeight = core.Pt(RowHeight + 4)
				} else {
					st.MinWidth = core.Pt(56)
					st.MinHeight = core.Pt(RowHeight + 12)
					st.Padding = core.Symmetric(6, 4)
				}
				return st
			}
			if tab.OnPress != nil {
				tabs = append(tabs, base.Button{
					Label: itemLabel, LabelFunc: itemLabelFunc, TestID: tab.TestID,
					OnPress:   func(core.PressEvent) { tab.OnPress() },
					Style:     itemStyle,
					StyleFunc: styleFunc,
					Children:  content,
				})
				continue
			}
			tabs = append(tabs, base.Tab{Label: itemLabel, LabelFunc: itemLabelFunc, TestID: tab.TestID,
				Selected: func() bool { return selected() == i },
				AccessibilityValue: func() core.AccessibilityValue {
					if tab.Badge == nil {
						return core.AccessibilityValue{}
					}
					badge := tab.Badge()
					if badge.Text == "" && badge.Dot {
						return core.AccessibilityValue{Text: locales.TabBadgeNew(cx)}
					}
					return core.AccessibilityValue{Text: badge.Text}
				},
				OnPress:   func(core.PressEvent) { change(i) },
				Style:     itemStyle,
				StyleFunc: styleFunc,
				Children:  content})
		}
		return core.View{
			StyleFunc: func() core.Style {
				st := core.Style{Background: colors.Surface()}
				switch resolvedEdge() {
				case mobile.TabBarLeading:
					st.Direction = core.Column
					st.FlexGrow = 1
					st.MinWidth = core.Pt(72)
					st.Padding = core.Symmetric(8, 6)
					st.Borders = core.Edges{Right: 1}
					st.BorderColors = core.EdgeColors{Right: colors.Line()}
					st.PaddingEnv = core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea, Left: core.EnvSafeArea}
				case mobile.TabBarTrailing:
					st.Direction = core.Column
					st.FlexGrow = 1
					st.MinWidth = core.Pt(72)
					st.Padding = core.Symmetric(8, 6)
					st.Borders = core.Edges{Left: 1}
					st.BorderColors = core.EdgeColors{Left: colors.Line()}
					st.PaddingEnv = core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea, Right: core.EnvSafeArea}
				default:
					st.Direction = core.Row
					st.Padding = core.Symmetric(4, 8)
					st.Borders = core.Edges{Top: 1}
					st.BorderColors = core.EdgeColors{Top: colors.Line()}
					st.PaddingEnv = core.EnvEdges{Right: core.EnvSafeArea, Bottom: core.EnvSafeArea, Left: core.EnvSafeArea}
				}
				return st
			}, Children: []core.Node{
				base.Tabs{Label: label, LabelFunc: s.LabelFunc, TestID: "tab-bar",
					StyleFunc: func() core.Style {
						if resolvedEdge() == mobile.TabBarBottom {
							return core.Style{Direction: core.Row, FlexGrow: 1, Gap: 4}
						}
						return core.Style{Direction: core.Column, FlexGrow: 1, JustifyContent: core.JustifyCenter, Gap: 4}
					}, Children: tabs},
			}}
	}
	return core.Show{When: useNative, Then: nativeBar, Else: drawnBar}
}

// shellTabBadge anchors the mark to the icon or, for a text-only tab, its label.
func shellTabBadge(face core.Node, badge func() mobile.TabBadge, color func() core.Color) core.Node {
	if badge == nil {
		return face
	}
	return core.View{Children: []core.Node{face, core.Show{
		When: func() bool { return badge() != (mobile.TabBadge{}) },
		Then: func(*core.Scope) core.Node {
			return core.View{
				Style: core.Style{Position: core.Absolute, Top: core.Pt(-2), Right: core.Pt(-8),
					AlignItems: core.AlignCenter, JustifyContent: core.JustifyCenter, MaxWidth: core.Pt(56)},
				StyleFunc: func() core.Style {
					size, padding := core.Points(16), core.Points(4)
					if badge().Text == "" {
						size, padding = 6, 0
					}
					return core.Style{Height: core.Pt(size), MinWidth: core.Pt(size), Padding: core.Symmetric(0, padding),
						CornerRadius: size / 2, Background: color()}
				},
				PointerEvents: core.PointerEventsNone, AccessibilityElementsHidden: func() bool { return true },
				Children: []core.Node{core.Text{ContentFunc: func() string { return badge().Text },
					Style: core.Style{FontSize: 10, LineHeight: 12, FontWeight: Medium, Color: core.RGB(0xffffff)}, MaxLines: 1}},
			}
		},
	}}}
}

// hasSystemBar says whether the system's tab bar shows the tabs, checking action items and icon sources without reading reactive values.
func (s TabShell) hasSystemBar(cx *core.Scope) bool {
	if !mobile.IsAvailable(cx) {
		return false
	}
	for _, tab := range s.Tabs {
		if tab.OnPress != nil {
			return false
		}
		if tab.SystemIcon == "" && tab.Icon == nil {
			return false
		}
	}
	return true
}

// systemItems are the tabs for the system's tab bar. Each also carries its SVG, which the bar shows where SystemIcon names no SF Symbol on iOS or drawable on Android.
func (s TabShell) systemItems() []mobile.TabBarItem {
	items := make([]mobile.TabBarItem, len(s.Tabs))
	for i, tab := range s.Tabs {
		title := tab.Text
		if tab.TextFunc != nil {
			title = tab.TextFunc()
		}
		items[i] = mobile.TabBarItem{Title: title, Icon: tab.SystemIcon, TestID: tab.TestID}
		if tab.Badge != nil {
			items[i].Badge = tab.Badge()
		}
		if tab.Icon != nil {
			items[i].SVG = tab.Icon()
		}
	}
	return items
}
