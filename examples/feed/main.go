// Command feed is an adaptive Material 3 community reader UI example inspired
// by MyGoolApk's layout and transition choreography:
//   - Responsive size classes: bottom bar (compact), navigation rail (medium),
//     and master-detail split with a draggable splitter (expanded).
//   - Material 3 destination fade-through (opacity + 0.96 scale) with an
//     expanding pill indicator.
//   - Horizontal swipable category tabs driven by PanValues + core.Resist +
//     critically damped spring on touch and paged Scroll on desktop, with the
//     tab indicator interpolated directly on the platform frame clock.
//   - Layered page-stack slide transitions with -22% parallax shift, scrim
//     dimming, input shielding, and Android predictive-back preview refs.
//   - Adaptive modal sheet (core.Presence{Wait: true}) that slides up with
//     interactive drag-to-dismiss on compact screens and scales as a centered
//     dialog on wide screens.
package main

import (
	"maps"

	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/icons/lucide"
)

func main() {
	nsgo.Run(Root, nsgo.WindowSize(1160, 780))
}

// App holds the UI state shared across destinations and pushed pages.
type App struct {
	cx         *core.Scope
	hoverable  bool
	tab        *core.Signal[int]
	homeTab    *core.Signal[int]
	size       *core.Memo[sizeClass]
	nav        *pageStack
	appearance *core.Signal[core.Appearance]
	liked      *core.Signal[map[string]bool]
	sheetPost  *core.Signal[*post]
}

// Root builds the feed example application.
func Root(cx *core.Scope) core.Node {
	cx.SetTheme(newTheme())

	a := &App{
		cx:         cx,
		hoverable:  cx.Env().Desktop(),
		tab:        core.NewSignal(cx, 0),
		homeTab:    core.NewSignal(cx, 0),
		appearance: core.NewSignal(cx, core.AppearanceSystem),
		liked:      core.NewSignalFunc(cx, map[string]bool{}, nil),
		sheetPost:  core.NewSignalFunc[*post](cx, nil, nil),
	}
	a.nav = a.newPageStack(cx)
	a.size = core.NewMemo(cx, func() sizeClass {
		if a.nav.native() {
			return compact
		}
		return classOf(cx.Env().Window().Width)
	})

	dests := []destination{
		{id: "home", title: "Home", icon: lucide.House(), content: a.homePage},
		{id: "devices", title: "Devices", icon: lucide.Smartphone(), content: a.devicesPage},
		{id: "explore", title: "Explore", icon: lucide.Compass(), content: a.explorePage},
		{id: "profile", title: "Profile", icon: lucide.User(), content: a.profilePage},
	}

	stack := a.nav.view(cx, func(cx *core.Scope) core.Node { return a.shell(cx, dests) }, a.page)
	body := row(fill, "bg-background",
		core.Show{When: a.wide, Then: func(*core.Scope) core.Node { return a.rail(dests) }},
		core.View{Style: fill.Merge(core.Style{Overflow: core.Hidden}), Children: []core.Node{stack}},
	)
	sheet := a.adaptiveSheet(
		func() bool { return a.sheetPost.Get() != nil },
		func() { a.sheetPost.Set(nil) },
		a.shareSheetContent,
	)

	return core.Group{a.rootBack(), body, sheet}
}

func (a *App) wide() bool { return a.size.Get() != compact }

func (a *App) setAppearance(mode core.Appearance) {
	a.appearance.Set(mode)
	a.cx.SetAppearance(mode)
}

func (a *App) toggleLike(id string) {
	next := maps.Clone(a.liked.GetUntracked())
	if next[id] {
		delete(next, id)
	} else {
		next[id] = true
	}
	a.liked.Set(next)
}

func (a *App) rootBack() core.Node {
	return core.Show{
		When: func() bool { return !a.nav.native() || a.nav.Depth() == 0 },
		Then: func(cx *core.Scope) core.Node {
			cx.OnBackPressWith(a.backFromRoot, core.BackOptions{
				Preview:   a.nav.preview,
				Previewed: a.nav.dropTop,
				Takes:     a.takesBack,
			})
			return core.Group{}
		},
	}
}

func (a *App) takesBack() bool {
	return a.nav.Depth() > 0 || a.tab.Get() != 0 || a.homeTab.Get() != 0
}

func (a *App) backFromRoot() bool {
	if a.nav.Depth() > 0 {
		return a.nav.Pop()
	}
	if a.tab.GetUntracked() != 0 {
		a.tab.Set(0)
		return true
	}
	if a.homeTab.GetUntracked() != 0 {
		a.homeTab.Set(0)
		return true
	}
	return false
}
