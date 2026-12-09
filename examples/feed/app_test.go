package main

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

func TestMain(m *testing.M) { nsgotest.Main(m) }

func startDesktop(t *testing.T, w, h core.Points) *nsgotest.App {
	t.Helper()
	return startDesktopWith(t, w, h, true)
}

func startDesktopWith(t *testing.T, w, h core.Points, reduceMotion bool, opts ...nsgotest.Option) *nsgotest.App {
	t.Helper()
	all := append([]nsgotest.Option{
		nsgotest.Size(w, h),
		nsgotest.Environment(core.Environment{
			OS:           core.OSMacOS,
			Idiom:        core.IdiomDesktop,
			Locale:       "en-US",
			ReduceMotion: reduceMotion,
		}),
	}, opts...)
	return nsgotest.Start(t, Root, all...)
}

func startCompact(t *testing.T) *nsgotest.App {
	t.Helper()
	return nsgotest.Start(t, Root,
		nsgotest.Size(390, 844),
		nsgotest.Environment(core.Environment{
			OS:           core.OSAndroid,
			Idiom:        core.IdiomPhone,
			Locale:       "en-US",
			ReduceMotion: true,
		}),
	)
}

func TestExpandedSplitLayoutAndMultiLevelStack(t *testing.T) {
	app := startDesktop(t, 1160, 780)

	if !app.Exists("id:nav-rail") {
		t.Fatalf("expected nav rail in expanded window:\n%s", app.Dump())
	}
	if app.Exists("id:bottom-nav") {
		t.Fatalf("bottom nav should be hidden in expanded window")
	}
	if !app.Exists("id:desktop-splitter") {
		t.Fatalf("expected desktop splitter in expanded window")
	}
	if !app.Exists("text:Select a post to read") {
		t.Fatalf("expected empty detail placeholder initially")
	}

	// Open a post into the detail pane.
	app.Press("id:post-card-p1")
	if !app.Exists("id:detail-author") {
		t.Fatalf("expected post detail after tapping card:\n%s", app.Dump())
	}

	// Toggle like on the post.
	if !app.Exists("text:284") {
		t.Fatalf("expected initial like count 284")
	}
	app.Press("id:detail-like")
	if !app.Exists("text:285") {
		t.Fatalf("expected incremented like count 285")
	}

	// Push author page on top of post detail.
	app.Press("id:detail-author")
	if !app.Exists("text:@mirasato") {
		t.Fatalf("expected author detail page:\n%s", app.Dump())
	}

	// Pop back to post detail, then back to empty pane.
	app.Press("id:page-back >> nth=1")
	if !app.Exists("id:detail-topic") {
		t.Fatalf("expected post detail after popping author")
	}
	app.Press("id:page-back")
	if !app.Exists("text:Select a post to read") {
		t.Fatalf("expected empty detail placeholder after popping post")
	}
}

func TestCompactLayoutNavigationAndSheet(t *testing.T) {
	app := startCompact(t)

	if !app.Exists("id:bottom-nav") {
		t.Fatalf("expected bottom nav on compact screen:\n%s", app.Dump())
	}
	if app.Exists("id:nav-rail") {
		t.Fatalf("nav rail should be hidden on compact screen")
	}

	// Switch to Reviews tab inside Home pager.
	app.Press("id:home-tab-3")
	if !app.Exists("id:post-card-p6") {
		t.Fatalf("expected review post p6 on Reviews tab:\n%s", app.Dump())
	}

	// Push post detail and open share bottom sheet.
	app.Press("id:post-card-p6")
	app.Press("id:detail-share")
	if !app.Exists("id:sheet-surface") {
		t.Fatalf("expected share sheet to open:\n%s", app.Dump())
	}
	app.Press("id:sheet-close")
	if app.Exists("id:sheet-surface") {
		t.Fatalf("expected share sheet to close")
	}

	// Pop back to shell and visit Profile destination.
	app.Press("id:page-back")
	app.Press("id:nav-profile")
	if !app.Exists("id:appearance-dark") {
		t.Fatalf("expected profile appearance controls:\n%s", app.Dump())
	}
	app.Press("id:appearance-dark")
}

func TestDestinationsSwitch(t *testing.T) {
	app := startDesktop(t, 1160, 780)

	app.Press("id:nav-devices")
	if !app.Exists("id:topic-card-pixel-9") {
		t.Fatalf("expected devices list:\n%s", app.Dump())
	}
	app.Press("id:topic-card-pixel-9")
	if !app.Exists("text:★ 9.1") {
		t.Fatalf("expected topic detail page:\n%s", app.Dump())
	}

	app.Press("id:nav-explore")
	if !app.Exists("id:explore-topic-motion-ui") {
		t.Fatalf("expected explore topic chips:\n%s", app.Dump())
	}
}

func TestPageSlideTarget(t *testing.T) {
	tests := []struct {
		name                    string
		from, current, velocity float64
		want                    int
	}{
		{"small drag stays", 0, -40, -100, 0},
		{"past half advances", 0, -210, 0, 1},
		{"quick flick advances", 0, -30, -500, 1},
		{"quick flick back", -400, -370, 500, 0},
		{"clamped at end", -1200, -1350, -900, 3},
	}
	for _, tc := range tests {
		if got := pageSlideTarget(tc.from, tc.current, tc.velocity, 400, 4, false); got != tc.want {
			t.Errorf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestExpandedListOpenReplacesDetailStack(t *testing.T) {
	app := startDesktop(t, 1160, 780)

	// Open post p1 from the list via app.Press (no mouse-down tracking needed)
	// and push its author page on top of it.
	app.Press("id:post-card-p1")
	app.Press("id:detail-author")
	if !app.Exists("text:@mirasato") {
		t.Fatalf("expected author detail page on top of post p1:\n%s", app.Dump())
	}

	// Opening another post from the list pane replaces the entire detail stack.
	app.Press("id:post-card-p2")
	if !app.Exists("text:One week with a compact flagship: battery & thermal notes") {
		t.Fatalf("expected post p2 in detail pane:\n%s", app.Dump())
	}
	if app.Exists("text:@mirasato") {
		t.Fatalf("expected prior author layer to be replaced when opening from list")
	}

	// A single back press clears p2 straight back to the empty detail pane.
	app.Press("id:page-back")
	if !app.Exists("text:Select a post to read") {
		t.Fatalf("expected single-level detail stack after replacing from list:\n%s", app.Dump())
	}

	// Opening a topic from Devices replaces the detail pane, while opening a post
	// from inside that topic detail page pushes on top of it.
	app.Press("id:nav-devices")
	app.Press("id:topic-card-pixel-9")
	if !app.Exists("text:★ 9.1") {
		t.Fatalf("expected topic detail for pixel-9:\n%s", app.Dump())
	}
	app.Press("id:detail-pane >> id:post-card-p2")
	if !app.Exists("id:detail-like") {
		t.Fatalf("expected post detail stacked over topic detail:\n%s", app.Dump())
	}
	app.Press("id:page-back >> nth=1")
	if !app.Exists("text:★ 9.1") {
		t.Fatalf("expected topic detail after popping stacked post:\n%s", app.Dump())
	}
	app.Press("id:page-back")
	if !app.Exists("text:Select a post to read") {
		t.Fatalf("expected empty detail placeholder after popping topic")
	}
}

func TestMediumLayout(t *testing.T) {
	app := startDesktop(t, 720, 800)

	if !app.Exists("id:nav-rail") {
		t.Fatalf("expected nav rail in medium window (600-839pt):\n%s", app.Dump())
	}
	if app.Exists("id:bottom-nav") {
		t.Fatalf("bottom nav should be hidden in medium window")
	}
	if app.Exists("id:desktop-splitter") {
		t.Fatalf("desktop splitter should not appear in medium window")
	}
	if app.Exists("text:Select a post to read") {
		t.Fatalf("empty split placeholder should not appear in medium window")
	}

	// Pushed pages cover the shell in medium layout, and selecting another rail
	// destination clears the pushed stack.
	app.Press("id:post-card-p1")
	if !app.Exists("id:detail-author") {
		t.Fatalf("expected post detail in medium layout:\n%s", app.Dump())
	}
	app.Press("id:nav-devices")
	if app.Exists("id:detail-author") {
		t.Fatalf("expected switching rail destination in medium layout to clear detail stack")
	}
	if !app.Exists("id:topic-card-pixel-9") {
		t.Fatalf("expected devices destination after rail switch:\n%s", app.Dump())
	}
}

func TestResizeAcrossSizeClasses(t *testing.T) {
	app := startDesktop(t, 1160, 780)

	app.Press("id:post-card-p1")
	if !app.Exists("id:detail-author") {
		t.Fatalf("expected post detail in expanded layout")
	}

	// Expanded -> Medium preserves the open post, drops the splitter.
	app.Resize(720, 780)
	if !app.Exists("id:nav-rail") || app.Exists("id:bottom-nav") || app.Exists("id:desktop-splitter") {
		t.Fatalf("unexpected chrome after resizing to medium:\n%s", app.Dump())
	}
	if !app.Exists("id:detail-author") {
		t.Fatalf("open post should survive resize from expanded to medium")
	}

	// Medium -> Compact swaps rail for bottom nav and preserves the open post.
	app.Resize(400, 780)
	if !app.Exists("id:bottom-nav") || app.Exists("id:nav-rail") {
		t.Fatalf("unexpected chrome after resizing to compact:\n%s", app.Dump())
	}
	if !app.Exists("id:detail-author") {
		t.Fatalf("open post should survive resize from medium to compact")
	}

	// Compact -> Expanded restores rail and splitter while keeping the post open.
	app.Resize(1080, 780)
	if !app.Exists("id:nav-rail") || !app.Exists("id:desktop-splitter") || app.Exists("id:bottom-nav") {
		t.Fatalf("unexpected chrome after resizing back to expanded:\n%s", app.Dump())
	}
	if !app.Exists("id:detail-author") {
		t.Fatalf("open post should survive resize from compact to expanded")
	}
}

func TestDesktopSplitterResize(t *testing.T) {
	app := startDesktop(t, 1160, 780)

	width := func() core.Points { return app.Find("id:list-pane").Bounds().Size.Width }
	if got := width(); got != desktopListWidth {
		t.Fatalf("initial list pane width = %v, want %v", got, desktopListWidth)
	}

	// Drag right by 80pt.
	app.Drag("id:desktop-splitter", core.Point{X: 80})
	if got := width(); absPoints(got-(desktopListWidth+80)) > 1 {
		t.Fatalf("list pane width after +80 drag = %v, want %v", got, desktopListWidth+80)
	}

	// Drag far left and verify clamp to minimum width (280pt).
	app.Drag("id:desktop-splitter", core.Point{X: -400})
	if got := width(); absPoints(got-280) > 1 {
		t.Fatalf("list pane width after left clamp = %v, want 280", got)
	}

	// Drag far right and verify clamp to max width (avail - 360 = 1160 - 80 - 360 = 720pt).
	app.Drag("id:desktop-splitter", core.Point{X: 900})
	if got := width(); absPoints(got-720) > 1 {
		t.Fatalf("list pane width after right clamp = %v, want 720", got)
	}
}

func TestRootBackNavigation(t *testing.T) {
	app := startCompact(t)

	// Switch Home pager tab -> Devices destination -> push topic detail.
	app.Press("id:home-tab-3")
	if !app.Exists("id:post-card-p6") {
		t.Fatalf("expected Reviews tab post p6")
	}
	app.Press("id:nav-devices")
	app.Press("id:topic-card-pixel-9")
	if !app.Exists("text:★ 9.1") {
		t.Fatalf("expected pushed topic detail")
	}

	// 1st back pops the pushed detail page back to Devices.
	app.Back()
	if app.Exists("id:page-back") {
		t.Fatalf("expected back to pop detail page")
	}
	if app.FindMounted("id:dest-devices").Props.ElementsHidden {
		t.Fatalf("expected Devices destination active after popping detail")
	}

	// 2nd back switches from Devices back to Home destination.
	app.Back()
	if app.FindMounted("id:dest-home").Props.ElementsHidden {
		t.Fatalf("expected Home destination active after 2nd back")
	}
	if !app.FindMounted("id:dest-devices").Props.ElementsHidden {
		t.Fatalf("expected Devices destination hidden after 2nd back")
	}

	// 3rd back resets Home category tab back to Featured (tab 0).
	app.Back()
	primary, _ := newTheme().Light.Color("primary")
	if got := tabTextColor(t, app, "id:home-tab-0"); got != primary {
		t.Fatalf("expected Featured tab 0 highlighted after 3rd back: got %v, want %v", got, primary)
	}

	// 4th back at root is unhandled and leaves the app intact.
	app.Back()
	if app.FindMounted("id:dest-home").Props.ElementsHidden {
		t.Fatalf("expected Home destination to remain active at root")
	}
}

func TestShellParkingAccessibilityAndReduceMotion(t *testing.T) {
	t.Run("reduce-motion parks immediately without transition", func(t *testing.T) {
		app := startDesktopWith(t, 1160, 780, true, nsgotest.ManualFrames())

		home := app.FindMounted("id:dest-home")
		devices := app.FindMounted("id:dest-devices")
		if home.Props.ElementsHidden || home.Frame.Origin.X != 0 {
			t.Fatalf("home should start active and unparked: hidden=%v x=%v", home.Props.ElementsHidden, home.Frame.Origin.X)
		}
		if home.Style.Transition.Duration != 0 {
			t.Fatalf("home transition duration = %v, want 0 under ReduceMotion", home.Style.Transition.Duration)
		}
		if !devices.Props.ElementsHidden || devices.Frame.Origin.X <= 0 {
			t.Fatalf("devices should start hidden and parked: hidden=%v x=%v", devices.Props.ElementsHidden, devices.Frame.Origin.X)
		}

		app.Press("id:nav-devices")
		home = app.FindMounted("id:dest-home")
		devices = app.FindMounted("id:dest-devices")
		if !home.Props.ElementsHidden || home.Frame.Origin.X <= 0 {
			t.Fatalf("home should park immediately under ReduceMotion: hidden=%v x=%v", home.Props.ElementsHidden, home.Frame.Origin.X)
		}
		if devices.Props.ElementsHidden || devices.Frame.Origin.X != 0 {
			t.Fatalf("devices should be active and unparked: hidden=%v x=%v", devices.Props.ElementsHidden, devices.Frame.Origin.X)
		}
		if devices.Style.Transition.Duration != 0 {
			t.Fatalf("devices transition duration = %v, want 0 under ReduceMotion", devices.Style.Transition.Duration)
		}
	})

	t.Run("rapid switch avoids mid-fade snap and parks after fade", func(t *testing.T) {
		app := startDesktopWith(t, 1160, 780, false, nsgotest.ManualFrames())

		app.Press("id:nav-devices")
		app.Advance(50 * time.Millisecond)

		home := app.FindMounted("id:dest-home")
		devices := app.FindMounted("id:dest-devices")
		if home.Frame.Origin.X != 0 || devices.Frame.Origin.X != 0 {
			t.Fatalf("mid-fade sections should remain unparked: home.x=%v devices.x=%v", home.Frame.Origin.X, devices.Frame.Origin.X)
		}
		if devices.Style.Transition.Duration != fadeThrough.Duration {
			t.Fatalf("devices transition duration = %v, want %v", devices.Style.Transition.Duration, fadeThrough.Duration)
		}

		// Switch back mid-fade: devices must stay unparked while fading out.
		app.Press("id:nav-home")
		app.Advance(50 * time.Millisecond)
		home = app.FindMounted("id:dest-home")
		devices = app.FindMounted("id:dest-devices")
		if home.Frame.Origin.X != 0 || devices.Frame.Origin.X != 0 {
			t.Fatalf("rapid switch snapped offscreen mid-fade: home.x=%v devices.x=%v", home.Frame.Origin.X, devices.Frame.Origin.X)
		}

		// After the fade duration elapses, inactive devices parks offscreen.
		app.Advance(fadeThrough.Duration + 40*time.Millisecond)
		home = app.FindMounted("id:dest-home")
		devices = app.FindMounted("id:dest-devices")
		if home.Frame.Origin.X != 0 || home.Props.ElementsHidden {
			t.Fatalf("active home should remain unparked and accessible: x=%v hidden=%v", home.Frame.Origin.X, home.Props.ElementsHidden)
		}
		if devices.Frame.Origin.X <= 0 || !devices.Props.ElementsHidden {
			t.Fatalf("inactive devices should park and hide after fade: x=%v hidden=%v", devices.Frame.Origin.X, devices.Props.ElementsHidden)
		}
	})
}

func TestPagerReduceMotionAndTabHighlight(t *testing.T) {
	primary, _ := newTheme().Light.Color("primary")
	muted, _ := newTheme().Light.Color("on-surface-variant")

	t.Run("desktop honors ReduceMotion on ScrollTo and updates highlight", func(t *testing.T) {
		app := startDesktopWith(t, 1160, 780, true)

		app.Press("id:home-tab-2")
		scrolls := app.Find("id:home-pager").Scrolls
		if len(scrolls) == 0 {
			t.Fatalf("expected ScrollTo command on pager")
		}
		if last := scrolls[len(scrolls)-1]; last.Animated {
			t.Fatalf("expected non-animated ScrollTo under ReduceMotion, got %+v", last)
		}
		if got := tabTextColor(t, app, "id:home-tab-2"); got != primary {
			t.Fatalf("tab 2 color = %v, want primary %v", got, primary)
		}
		if got := tabTextColor(t, app, "id:home-tab-0"); got != muted {
			t.Fatalf("tab 0 color = %v, want muted %v", got, muted)
		}
	})

	t.Run("animated desktop jump updates highlight before OnScroll fires", func(t *testing.T) {
		app := startDesktopWith(t, 1160, 780, false, nsgotest.ManualFrames())

		app.Press("id:home-tab-3")
		scrolls := app.Find("id:home-pager").Scrolls
		if len(scrolls) == 0 {
			t.Fatalf("expected ScrollTo command on pager")
		}
		if last := scrolls[len(scrolls)-1]; !last.Animated {
			t.Fatalf("expected animated ScrollTo when ReduceMotion is false, got %+v", last)
		}
		if got := tabTextColor(t, app, "id:home-tab-3"); got != primary {
			t.Fatalf("tab 3 color = %v, want primary %v immediately on jump", got, primary)
		}
		if got := tabTextColor(t, app, "id:home-tab-0"); got != muted {
			t.Fatalf("tab 0 color = %v, want muted %v", got, muted)
		}
	})
}

func TestStackInputBlockDurationAndDropTopTimers(t *testing.T) {
	var state *App
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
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
		a.size = core.NewMemo(cx, func() sizeClass { return classOf(cx.Env().Window().Width) })
		state = a
		return a.nav.view(cx, func(*core.Scope) core.Node { return core.View{Style: fill} }, a.page)
	},
		nsgotest.Size(1160, 780),
		nsgotest.Environment(core.Environment{
			OS:           core.OSMacOS,
			Idiom:        core.IdiomDesktop,
			Locale:       "en-US",
			ReduceMotion: false,
		}),
		nsgotest.ManualFrames(),
	)

	// Open p1 and let its entry transition settle.
	state.nav.Open(route{kind: routePost, id: "p1"})
	app.Advance(pageExitDelay + 20*time.Millisecond)
	if state.nav.transitioning.GetUntracked() {
		t.Fatalf("expected input block to clear after initial open")
	}

	// Replacing p1 with p2 in expanded mode calls Clear (330ms) then Push (316ms).
	// Push must not shorten Clear's longer exit delay.
	state.nav.Open(route{kind: routePost, id: "p2"})
	app.Advance(pageEntryDelay + pageMotion + 5*time.Millisecond)
	if !state.nav.transitioning.GetUntracked() {
		t.Fatalf("input block cleared at Push duration before Clear's exit delay elapsed")
	}
	app.Advance(pageExitDelay - (pageEntryDelay + pageMotion))
	if state.nav.transitioning.GetUntracked() {
		t.Fatalf("expected input block to clear once Clear's exit delay elapsed")
	}
	if got := len(state.nav.layers.GetUntracked()); got != 1 {
		t.Fatalf("layer count after replace = %d, want 1", got)
	}

	// Overlapping predictive-back dropTop calls must cancel the earlier settling timer.
	state.nav.Push(route{kind: routeAuthor, id: "mira"})
	app.Advance(pageExitDelay + 20*time.Millisecond)

	state.nav.dropTop()
	if !state.nav.settling.GetUntracked() {
		t.Fatalf("expected settling=true after first dropTop")
	}
	app.Advance(pageMotion / 2)
	state.nav.dropTop()

	// Past the first timer's deadline, still before the second timer's deadline.
	app.Advance(pageMotion/2 + 10*time.Millisecond)
	if !state.nav.settling.GetUntracked() {
		t.Fatalf("first dropTop timer cleared settling prematurely during second gesture")
	}
	app.Advance(pageMotion / 2)
	if state.nav.settling.GetUntracked() {
		t.Fatalf("expected settling=false after second dropTop timer elapsed")
	}
}

func tabTextColor(t *testing.T, app *nsgotest.App, tabSelector string) core.Color {
	t.Helper()
	tab := app.Find(tabSelector)
	for _, ch := range tab.Children {
		if ch.Kind == nsgotest.KindText {
			return ch.TextStyle.Color
		}
	}
	t.Fatalf("no text child found under %s", tabSelector)
	return 0
}
