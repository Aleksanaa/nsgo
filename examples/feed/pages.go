package main

import (
	"fmt"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

// topBar renders a Material 3 destination header.
func (a *App) topBar(title string, trailing ...core.Node) core.Node {
	children := []core.Node{
		label(title, textTitle, 600, "text-on-surface"),
		spacer,
	}
	children = append(children, trailing...)
	return row(
		core.Style{
			Height:     core.Pt(56),
			Padding:    core.Symmetric(0, 16),
			PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea},
			AlignItems: core.AlignCenter,
			Gap:        8,
			FlexShrink: core.NoShrink,
		},
		"bg-background",
		children...,
	)
}

// detailBar renders a pushed page's navigation bar with a back button.
func (a *App) detailBar(title string, trailing ...core.Node) core.Node {
	backBtn := pressable(core.View{
		TestID: "page-back",
		Role:   core.RoleButton,
		Label:  "Back",
		Style: core.Style{
			Width:          core.Pt(40),
			Height:         core.Pt(40),
			CornerRadius:   20,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Overflow:       core.Hidden,
		},
		OnPress:  func(core.PressEvent) { a.nav.Pop() },
		Children: []core.Node{icon(lucide.ArrowLeft(), 20, "text-on-surface")},
	}, a.hoverable)

	children := []core.Node{
		backBtn,
		core.Text{
			Content:  title,
			MaxLines: 1,
			Style:    textStyle(textHeading, 600).Merge(core.Style{FlexShrink: core.Shrink(1)}),
			Class:    "text-on-surface",
		},
		spacer,
	}
	children = append(children, trailing...)
	return column(core.Style{FlexShrink: core.NoShrink}, "bg-background",
		row(
			core.Style{
				Height:     core.Pt(56),
				Padding:    core.Edges{Left: 8, Right: 12},
				PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea},
				AlignItems: core.AlignCenter,
				Gap:        8,
			},
			"",
			children...,
		),
		core.View{Style: core.Style{Height: core.Pt(1)}, Class: "bg-outline-variant"},
	)
}

func (a *App) homePage(cx *core.Scope) core.Node {
	return column(fill, "bg-background",
		a.topBar("Feed"),
		a.tabPager(cx, "home", homeTabTitles, a.homeTab, func(cx *core.Scope, i int) core.Node {
			return a.postList(postsForCategory(i))
		}),
	)
}

func (a *App) devicesPage(*core.Scope) core.Node {
	cards := make([]core.Node, 0, len(topics))
	for _, t := range topics {
		cards = append(cards, pressable(core.View{
			TestID: "topic-card-" + t.id,
			Role:   core.RoleButton,
			Label:  t.name,
			Class:  "bg-surface-container-lowest border-outline-variant",
			Style: core.Style{
				CornerRadius: 16,
				Borders:      core.All(1),
				Padding:      core.All(16),
				Gap:          8,
				Overflow:     core.Hidden,
			},
			OnPress: func(core.PressEvent) { a.nav.Open(route{kind: routeTopic, id: t.id}) },
			Children: []core.Node{
				row(core.Style{AlignItems: core.AlignCenter, Gap: 8}, "",
					label(t.name, textHeading, 600, "text-on-surface"),
					spacer,
					row(core.Style{AlignItems: core.AlignCenter, Gap: 4, Padding: core.Symmetric(3, 8), CornerRadius: 10}, "bg-primary-container",
						icon(lucide.Star(), 13, "text-on-primary-container"),
						label(t.rating, textCaption, 600, "text-on-primary-container"),
					),
				),
				label(t.tagline, textSecondary, 400, "text-on-surface-variant"),
				row(core.Style{AlignItems: core.AlignCenter, Gap: 8}, "",
					label(t.category, textCaption, 500, "text-primary"),
					label(fmt.Sprintf("%d posts", t.posts), textCaption, 400, "text-on-surface-variant"),
				),
			},
		}, a.hoverable))
	}
	return column(fill, "bg-background",
		a.topBar("Devices"),
		core.Scroll{
			Style: fill,
			Children: []core.Node{
				column(core.Style{Padding: core.Edges{Left: 16, Right: 16, Top: 4, Bottom: 24}, Gap: 12}, "", cards...),
			},
		},
	)
}

func (a *App) explorePage(*core.Scope) core.Node {
	chips := make([]core.Node, 0, len(topics))
	for _, t := range topics {
		chips = append(chips, pressable(core.View{
			TestID: "explore-topic-" + t.id,
			Role:   core.RoleButton,
			Label:  t.name,
			Class:  "bg-secondary-container",
			Style: core.Style{
				Padding:      core.Symmetric(8, 14),
				CornerRadius: 20,
				Overflow:     core.Hidden,
			},
			OnPress:  func(core.PressEvent) { a.nav.Open(route{kind: routeTopic, id: t.id}) },
			Children: []core.Node{label("# "+t.name, textSecondary, 500, "text-on-secondary-container")},
		}, a.hoverable))
	}
	return column(fill, "bg-background",
		a.topBar("Explore"),
		core.Scroll{
			Style: fill,
			Children: []core.Node{
				column(core.Style{Padding: core.Edges{Left: 16, Right: 16, Top: 4, Bottom: 24}, Gap: 16}, "",
					row(core.Style{Wrap: core.Wrap, Gap: 8}, "", chips...),
					label("Popular Discussions", textSecondary, 600, "text-on-surface-variant"),
					column(core.Style{Gap: 12}, "", a.postCards(posts[:3], a.nav.Open)...),
				),
			},
		},
	)
}

func (a *App) profilePage(*core.Scope) core.Node {
	modes := []struct {
		id    string
		title string
		icon  *core.SVG
		mode  core.Appearance
	}{
		{id: "system", title: "System", icon: lucide.Monitor(), mode: core.AppearanceSystem},
		{id: "light", title: "Light", icon: lucide.Sun(), mode: core.AppearanceLight},
		{id: "dark", title: "Dark", icon: lucide.Moon(), mode: core.AppearanceDark},
	}
	modeButtons := make([]core.Node, len(modes))
	for i, m := range modes {
		on := func() bool { return a.appearance.Get() == m.mode }
		modeButtons[i] = pressable(core.View{
			TestID: "appearance-" + m.id,
			Role:   core.RoleButton,
			Label:  m.title,
			Style: core.Style{
				FlexGrow:       1,
				FlexBasis:      core.Pt(0),
				Height:         core.Pt(44),
				CornerRadius:   12,
				Direction:      core.Row,
				AlignItems:     core.AlignCenter,
				JustifyContent: core.JustifyCenter,
				Gap:            6,
				Overflow:       core.Hidden,
			},
			ClassFunc: func() string {
				if on() {
					return "bg-primary-container"
				}
				return "bg-surface-container-high"
			},
			OnPress: func(core.PressEvent) { a.setAppearance(m.mode) },
			Children: []core.Node{
				iconToggle(m.icon, 16, on, "text-on-primary-container", "text-on-surface-variant"),
				core.Text{
					Content: m.title,
					Style:   textStyle(textSecondary, 500),
					ClassFunc: func() string {
						if on() {
							return "text-on-primary-container"
						}
						return "text-on-surface-variant"
					},
				},
			},
		}, a.hoverable)
	}

	sheetBtn := pressable(core.View{
		TestID: "open-sheet",
		Role:   core.RoleButton,
		Label:  "Open Share Sheet",
		Class:  "bg-primary",
		Style: core.Style{
			Height:         core.Pt(44),
			CornerRadius:   22,
			Direction:      core.Row,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Gap:            8,
			Overflow:       core.Hidden,
		},
		OnPress: func(core.PressEvent) { a.sheetPost.Set(&posts[0]) },
		Children: []core.Node{
			icon(lucide.Share2(), 16, "text-on-primary"),
			label("Preview Bottom Sheet", textSecondary, 600, "text-on-primary"),
		},
	}, a.hoverable)

	me := authors[1]
	return column(fill, "bg-background",
		a.topBar("Profile"),
		core.Scroll{
			Style: fill,
			Children: []core.Node{
				column(core.Style{Padding: core.Edges{Left: 16, Right: 16, Top: 4, Bottom: 24}, Gap: 16}, "",
					column(core.Style{Padding: core.All(16), CornerRadius: 16, Gap: 6}, "bg-surface-container-lowest",
						row(core.Style{AlignItems: core.AlignCenter, Gap: 12}, "",
							avatarBadge(me.name, 44),
							column(core.Style{Gap: 2}, "",
								label(me.name, textHeading, 600, "text-on-surface"),
								label(me.handle, textCaption, 400, "text-on-surface-variant"),
							),
						),
						label(me.bio, textSecondary, 400, "text-on-surface-variant"),
					),
					column(core.Style{Padding: core.All(16), CornerRadius: 16, Gap: 12}, "bg-surface-container-lowest",
						label("Appearance", textSecondary, 600, "text-on-surface"),
						row(core.Style{Gap: 8}, "", modeButtons...),
					),
					sheetBtn,
				),
			},
		},
	)
}

func (a *App) postList(items []post) core.Node {
	return core.Scroll{
		Style: fill,
		Children: []core.Node{
			column(core.Style{Padding: core.Edges{Left: 16, Right: 16, Top: 12, Bottom: 24}, Gap: 12}, "", a.postCards(items, a.nav.Open)...),
		},
	}
}

func (a *App) postCards(items []post, open func(route)) []core.Node {
	nodes := make([]core.Node, 0, len(items))
	for _, p := range items {
		nodes = append(nodes, a.postCard(p, open))
	}
	return nodes
}

func (a *App) postCard(p post, open func(route)) core.Node {
	au := findAuthor(p.authorID)
	tp := findTopic(p.topicID)
	liked := func() bool { return a.liked.Get()[p.id] }
	likeCount := func() string {
		n := p.likes
		if liked() {
			n++
		}
		return fmt.Sprintf("%d", n)
	}
	return pressable(core.View{
		TestID: "post-card-" + p.id,
		Role:   core.RoleButton,
		Label:  p.title,
		Class:  "bg-surface-container-lowest border-outline-variant",
		Style: core.Style{
			CornerRadius: 16,
			Borders:      core.All(1),
			Padding:      core.All(16),
			Gap:          10,
			Overflow:     core.Hidden,
		},
		OnPress: func(core.PressEvent) { open(route{kind: routePost, id: p.id}) },
		Children: []core.Node{
			row(core.Style{AlignItems: core.AlignCenter, Gap: 10}, "",
				avatarBadge(au.name, 32),
				column(core.Style{FlexGrow: 1}, "",
					label(au.name, textSecondary, 600, "text-on-surface"),
					label(p.time, textCaption, 400, "text-on-surface-variant"),
				),
				core.View{
					Class: "bg-secondary-container",
					Style: core.Style{Padding: core.Symmetric(3, 10), CornerRadius: 12},
					Children: []core.Node{
						label(tp.name, textCaption, 500, "text-on-secondary-container"),
					},
				},
			),
			label(p.title, textBody, 600, "text-on-surface"),
			core.Text{
				Content:  p.body,
				MaxLines: 3,
				Style:    textStyle(textSecondary, 400),
				Class:    "text-on-surface-variant",
			},
			row(core.Style{AlignItems: core.AlignCenter, Gap: 16, Padding: core.Edges{Top: 2}}, "",
				row(core.Style{AlignItems: core.AlignCenter, Gap: 4}, "",
					iconToggle(lucide.Heart(), 15, liked, "text-primary", "text-on-surface-variant"),
					core.Text{
						ContentFunc: likeCount,
						Style:       textStyle(textCaption, 500),
						ClassFunc: func() string {
							if liked() {
								return "text-primary"
							}
							return "text-on-surface-variant"
						},
					},
				),
				row(core.Style{AlignItems: core.AlignCenter, Gap: 4}, "",
					icon(lucide.MessageCircle(), 15, "text-on-surface-variant"),
					label(fmt.Sprintf("%d", len(p.comments)), textCaption, 500, "text-on-surface-variant"),
				),
			),
		},
	}, a.hoverable)
}

func (a *App) page(cx *core.Scope, r route) core.Node {
	switch r.kind {
	case routePost:
		return a.postDetailPage(findPost(r.id))
	case routeTopic:
		return a.topicDetailPage(findTopic(r.id))
	case routeAuthor:
		return a.authorDetailPage(findAuthor(r.id))
	default:
		return emptyDetailPane()
	}
}

func (a *App) postDetailPage(p post) core.Node {
	au := findAuthor(p.authorID)
	tp := findTopic(p.topicID)
	liked := func() bool { return a.liked.Get()[p.id] }

	shareBtn := pressable(core.View{
		TestID: "detail-share",
		Role:   core.RoleButton,
		Label:  "Share",
		Style: core.Style{
			Width:          core.Pt(40),
			Height:         core.Pt(40),
			CornerRadius:   20,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			Overflow:       core.Hidden,
		},
		OnPress:  func(core.PressEvent) { a.sheetPost.Set(&p) },
		Children: []core.Node{icon(lucide.Share2(), 19, "text-on-surface")},
	}, a.hoverable)

	authorRow := pressable(core.View{
		TestID: "detail-author",
		Role:   core.RoleButton,
		Label:  au.name,
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          10,
			Padding:      core.Symmetric(8, 10),
			CornerRadius: 12,
			Overflow:     core.Hidden,
		},
		OnPress: func(core.PressEvent) { a.nav.Push(route{kind: routeAuthor, id: au.id}) },
		Children: []core.Node{
			avatarBadge(au.name, 38),
			column(core.Style{FlexGrow: 1}, "",
				label(au.name, textSecondary, 600, "text-on-surface"),
				label(au.handle+" · "+p.time, textCaption, 400, "text-on-surface-variant"),
			),
			icon(lucide.ChevronRight(), 18, "text-on-surface-variant"),
		},
	}, a.hoverable)

	topicChip := pressable(core.View{
		TestID: "detail-topic",
		Role:   core.RoleButton,
		Label:  tp.name,
		Class:  "bg-secondary-container",
		Style: core.Style{
			AlignSelf:    core.AlignStart,
			Padding:      core.Symmetric(6, 12),
			CornerRadius: 16,
			Overflow:     core.Hidden,
		},
		OnPress:  func(core.PressEvent) { a.nav.Push(route{kind: routeTopic, id: tp.id}) },
		Children: []core.Node{label("# "+tp.name, textCaption, 600, "text-on-secondary-container")},
	}, a.hoverable)

	likeBtn := pressable(core.View{
		TestID: "detail-like",
		Role:   core.RoleButton,
		Label:  "Like",
		Style: core.Style{
			Direction:    core.Row,
			AlignItems:   core.AlignCenter,
			Gap:          6,
			Padding:      core.Symmetric(8, 16),
			CornerRadius: 20,
			Overflow:     core.Hidden,
		},
		ClassFunc: func() string {
			if liked() {
				return "bg-primary-container"
			}
			return "bg-surface-container-high"
		},
		OnPress: func(core.PressEvent) { a.toggleLike(p.id) },
		Children: []core.Node{
			iconToggle(lucide.Heart(), 16, liked, "text-on-primary-container", "text-on-surface-variant"),
			core.Text{
				ContentFunc: func() string {
					n := p.likes
					if liked() {
						n++
					}
					return fmt.Sprintf("%d", n)
				},
				Style: textStyle(textSecondary, 600),
				ClassFunc: func() string {
					if liked() {
						return "text-on-primary-container"
					}
					return "text-on-surface-variant"
				},
			},
		},
	}, a.hoverable)

	commentNodes := make([]core.Node, 0, len(p.comments))
	for _, c := range p.comments {
		commentNodes = append(commentNodes, column(
			core.Style{Padding: core.All(14), CornerRadius: 14, Gap: 6},
			"bg-surface-container-low",
			row(core.Style{AlignItems: core.AlignCenter, Gap: 8}, "",
				avatarBadge(c.author, 26),
				label(c.author, textSecondary, 600, "text-on-surface"),
				spacer,
				label(c.time, textCaption, 400, "text-on-surface-variant"),
			),
			label(c.body, textSecondary, 400, "text-on-surface"),
		))
	}

	return column(fill, "bg-background",
		a.detailBar("Post", shareBtn),
		core.Scroll{
			Style: fill,
			Children: []core.Node{
				column(core.Style{Padding: core.Edges{Left: 16, Right: 16, Top: 12, Bottom: 32}, Gap: 14}, "",
					authorRow,
					label(p.title, textTitle, 600, "text-on-surface"),
					label(p.body, textBody, 400, "text-on-surface"),
					row(core.Style{AlignItems: core.AlignCenter, Gap: 10}, "", topicChip, spacer, likeBtn),
					core.View{Style: core.Style{Height: core.Pt(1)}, Class: "bg-outline-variant"},
					label(fmt.Sprintf("Comments (%d)", len(p.comments)), textSecondary, 600, "text-on-surface-variant"),
					column(core.Style{Gap: 10}, "", commentNodes...),
				),
			},
		},
	)
}

func (a *App) topicDetailPage(tp topic) core.Node {
	return column(fill, "bg-background",
		a.detailBar(tp.name),
		core.Scroll{
			Style: fill,
			Children: []core.Node{
				column(core.Style{Padding: core.Edges{Left: 16, Right: 16, Top: 16, Bottom: 32}, Gap: 14}, "",
					column(core.Style{Padding: core.All(16), CornerRadius: 16, Gap: 6}, "bg-surface-container-low",
						row(core.Style{AlignItems: core.AlignCenter, Gap: 8}, "",
							label(tp.name, textTitle, 600, "text-on-surface"),
							spacer,
							label("★ "+tp.rating, textSecondary, 600, "text-primary"),
						),
						label(tp.tagline, textSecondary, 400, "text-on-surface-variant"),
					),
					column(core.Style{Gap: 12}, "", a.postCards(postsForTopic(tp.id), a.nav.Push)...),
				),
			},
		},
	)
}

func (a *App) authorDetailPage(au author) core.Node {
	return column(fill, "bg-background",
		a.detailBar(au.name),
		core.Scroll{
			Style: fill,
			Children: []core.Node{
				column(core.Style{Padding: core.Edges{Left: 16, Right: 16, Top: 16, Bottom: 32}, Gap: 14}, "",
					column(core.Style{Padding: core.All(16), CornerRadius: 16, Gap: 8}, "bg-surface-container-low",
						row(core.Style{AlignItems: core.AlignCenter, Gap: 12}, "",
							avatarBadge(au.name, 48),
							column(core.Style{Gap: 2}, "",
								label(au.name, textHeading, 600, "text-on-surface"),
								label(au.handle, textCaption, 400, "text-on-surface-variant"),
							),
						),
						label(au.bio, textSecondary, 400, "text-on-surface-variant"),
						label(fmt.Sprintf("%s followers · %d posts", au.followers, au.posts), textCaption, 500, "text-primary"),
					),
					column(core.Style{Gap: 12}, "", a.postCards(postsForAuthor(au.id), a.nav.Push)...),
				),
			},
		},
	)
}

func (a *App) shareSheetContent(cx *core.Scope) core.Node {
	p := a.sheetPost.Get()
	title := ""
	if p != nil {
		title = p.title
	}
	actionRow := func(testID, name string, svg *core.SVG) core.Node {
		return pressable(core.View{
			TestID: testID,
			Role:   core.RoleButton,
			Label:  name,
			Style: core.Style{
				Direction:    core.Row,
				AlignItems:   core.AlignCenter,
				Gap:          12,
				Height:       core.Pt(46),
				Padding:      core.Symmetric(0, 12),
				CornerRadius: 12,
				Overflow:     core.Hidden,
			},
			OnPress: func(core.PressEvent) { a.sheetPost.Set(nil) },
			Children: []core.Node{
				icon(svg, 18, "text-primary"),
				label(name, textBody, 500, "text-on-surface"),
			},
		}, a.hoverable)
	}
	return column(core.Style{Gap: 10}, "",
		row(core.Style{AlignItems: core.AlignCenter, Gap: 8}, "",
			label("Share Post", textHeading, 600, "text-on-surface"),
			spacer,
			pressable(core.View{
				TestID: "sheet-close",
				Role:   core.RoleButton,
				Label:  "Close",
				Style: core.Style{
					Width:          core.Pt(36),
					Height:         core.Pt(36),
					CornerRadius:   18,
					AlignItems:     core.AlignCenter,
					JustifyContent: core.JustifyCenter,
					Overflow:       core.Hidden,
				},
				OnPress:  func(core.PressEvent) { a.sheetPost.Set(nil) },
				Children: []core.Node{icon(lucide.X(), 18, "text-on-surface-variant")},
			}, a.hoverable),
		),
		core.Text{Content: title, MaxLines: 2, Style: textStyle(textSecondary, 400), Class: "text-on-surface-variant"},
		actionRow("sheet-bookmark", "Save to Bookmarks", lucide.Bookmark()),
		actionRow("sheet-copy", "Copy Link", lucide.Share2()),
	)
}

func avatarBadge(name string, size core.Points) core.Node {
	initial := "?"
	if len(name) > 0 {
		initial = name[:1]
	}
	return core.View{
		Class: "bg-primary-container",
		Style: core.Style{
			Width:          core.Pt(size),
			Height:         core.Pt(size),
			CornerRadius:   size / 2,
			AlignItems:     core.AlignCenter,
			JustifyContent: core.JustifyCenter,
			FlexShrink:     core.NoShrink,
		},
		Children: []core.Node{
			label(initial, size*0.42, 600, "text-on-primary-container"),
		},
	}
}
