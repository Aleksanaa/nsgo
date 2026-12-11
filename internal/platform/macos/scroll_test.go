//go:build darwin && !ios

package macos

import (
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
	"github.com/nsgo-dev/nsgo/internal/platform/apple"
)

func TestALongScrollCommitsOnlyWhenItEnds(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	var rested time.Duration
	// Ten seconds of input or glide: never mid-scroll.
	for at := 1; at < 10_000; at += 16 {
		if commitDue(ms(at), ms(at)+commitDelay, false, true, &rested) {
			t.Fatalf("committed mid-scroll at %d ms", at)
		}
	}
	if commitDue(ms(10_000), ms(10_100), true, false, &rested) {
		t.Fatal("committed while the offset still moved")
	}
	if !commitDue(ms(10_200), ms(10_100), true, false, &rested) {
		t.Fatal("did not commit at rest")
	}
}

func TestARunningAnimationHoldsACommitOnlyBriefly(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	var rested time.Duration
	if commitDue(ms(1000), ms(900), true, true, &rested) {
		t.Fatal("committed while the frame clock runs")
	}
	if commitDue(ms(1000)+restWait-ms(32), ms(900), true, true, &rested) {
		t.Fatal("committed before the wait ran out")
	}
	if !commitDue(ms(1000)+restWait, ms(900), true, true, &rested) {
		t.Fatal("an endless animation held the commit back")
	}
	// Input again starts the wait over.
	rested = ms(1)
	if commitDue(ms(5000), ms(4900), false, true, &rested) || rested != 0 {
		t.Fatal("input did not start the wait over")
	}
}

func TestAScrollPutsThePickOffUntilItSettles(t *testing.T) {
	ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
	// Ten seconds of steps, each pushing the deadline on: never mid-scroll.
	for at := 0; at < 10_000; at += 16 {
		if repickIn(ms(at+16), ms(at)+repickDelay, false) == 0 {
			t.Fatalf("picked mid-scroll at %d ms", at)
		}
	}
	last := ms(10_000) + repickDelay
	if got := repickIn(ms(10_050), last, false); got != ms(70) {
		t.Fatalf("waits %v 50 ms after the last step, want 70ms", got)
	}
	if repickIn(last, last, false) != 0 {
		t.Fatal("did not pick when the scroll settled")
	}
	if repickIn(last, last, true) == 0 {
		t.Fatal("picked while a batch applied")
	}
}

func TestAScrollUnderWayNeedsNoRouting(t *testing.T) {
	v := &view{id: 1, sc: &scrollState{}}
	s := &surface{views: []*view{nil, v}}
	gone := &view{id: 1, sc: &scrollState{}}
	check := func(name string, phase, momentum uint, want bool) {
		t.Helper()
		if got := s.wheelContinues(phase, momentum); got != want {
			t.Errorf("%s: wheelContinues = %v, want %v", name, got, want)
		}
	}
	check("a change with no gesture", phaseChanged, 0, false)
	check("momentum with no view", 0, phaseChanged, false)

	s.wheels.gesture = &wheelGesture{}
	check("a gesture before it finds its view", phaseChanged, 0, false)
	check("a beginning", phaseBegan, 0, false)
	check("the end of a gesture without a view", 0|phaseEnded, 0, true)

	s.wheels.gesture = &wheelGesture{view: v, held: true}
	check("resting fingers choose their view", phaseChanged, 0, false)
	check("fingers lifted without scrolling", phaseCancelled, 0, true)

	s.wheels.gesture = &wheelGesture{view: v}
	check("a change", phaseChanged, 0, true)
	check("an end", phaseEnded, 0, true)
	s.wheels.gesture = &wheelGesture{view: gone}
	check("a change on an unmounted view", phaseChanged, 0, false)

	s.wheels.gesture, s.wheels.momentum = nil, v
	check("momentum", 0, phaseChanged, true)
	check("the end of momentum", 0, phaseEnded, true)
	s.wheels.momentum = gone
	check("momentum on an unmounted view", 0, phaseChanged, false)
}

// The indicator shows while the user scrolls, as AppKit's overlay scrollers do, and stays hidden while the app scrolls (#343).
func TestTheIndicatorShowsOnlyForTheUsersScrolls(t *testing.T) {
	onMain(func() {
		loadAppKit()
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		defer func() { s.closed = true }() // what the moves put off stays undone
		v := s.create(driver.KindScroll, 1)
		defer v.native.Send(selRelease)
		defer delete(views, v.native)
		s.views = []*view{nil, v}
		v.frame = driver.Bounds{Size: driver.Size{Width: 100, Height: 200}}
		v.sc.content = driver.Size{Width: 100, Height: 1000}
		v.sc.ticking = true // the test steps the frames
		check := func(what string, wantAt driver.Points, shown bool) {
			t.Helper()
			if v.pos() != wantAt {
				t.Fatalf("%s: offset %v, want %v", what, v.pos(), wantAt)
			}
			if got := v.sc.alpha > 0; got != shown {
				t.Errorf("%s: indicator shown %v, want %v", what, got, shown)
			}
		}
		ease := func() {
			p := v.sc.phase
			if p.kind != easing {
				t.Fatalf("phase %v, want easing", p.kind)
			}
			v.tickScroll(p.start + p.duration/2)
			if v.pos() == p.from {
				t.Fatal("the easing did not move")
			}
		}

		v.scrollTo(driver.Point{Y: 300}, false)
		check("ScrollTo", 300, false)
		v.scrollTo(driver.Point{Y: 600}, true)
		ease()
		check("an animated ScrollTo under way", v.pos(), false)
		v.tickScroll(v.sc.phase.start + v.sc.phase.duration)
		check("an animated ScrollTo", 600, false)
		v.scrollBy(driver.Point{Y: 20})
		check("ScrollBy", 620, false)

		s.wheels.chain = []*view{v}
		gesture := func(phase uint, dy driver.Points) { s.gestureEvent(0, phase, 0, dy, mediaTime()) }
		gesture(phaseMayBegin, 0)
		check("fingers resting on the trackpad", 620, false)
		v.scrollBy(driver.Point{Y: 25})
		check("ScrollBy during a pending gesture", 645, false)
		gesture(phaseBegan, 0)
		gesture(phaseChanged, 20)
		check("trackpad motion after compensation", 665, true)
		gesture(phaseCancelled, 0)

		v.wheelBy(0, -20, 0)
		check("a mouse wheel", 645, true)

		// A trackpad gesture pulled past the top springs back as the fingers lift.
		v.sc.phase, v.sc.alpha = scrollPhase{}, 0
		v.moveTo(-40)
		check("the test's own move", -40, false)
		v.sc.phase = scrollPhase{kind: wheeling, gesture: true, raw: -40}
		v.wheelEnd(0, 0)
		v.sc.alpha = 0
		ease()
		check("a spring back", v.pos(), true)
	})
}

func TestKeepScrollStartRetainsRefreshRoom(t *testing.T) {
	cfg := func(top, bottom, left, indicator driver.Points, horizontal bool) *driver.ScrollConfig {
		return &driver.ScrollConfig{
			Horizontal: horizontal,
			Behavior: driver.ScrollBehavior{
				ContentInset:     driver.Edges{Top: top, Bottom: bottom, Left: left},
				RefreshIndicator: indicator,
			},
		}
	}
	for _, tc := range []struct {
		name       string
		oldCfg     *driver.ScrollConfig
		newCfg     *driver.ScrollConfig
		refreshing bool
		at         driver.Point
		want       driver.Point
	}{
		{
			name:       "refreshing spinner keeps room on bottom inset change",
			oldCfg:     cfg(0, 0, 0, 0, false),
			newCfg:     cfg(0, 20, 0, 0, false),
			refreshing: true,
			at:         driver.Point{Y: -56},
			want:       driver.Point{Y: -56},
		},
		{
			name:       "refreshing spinner shifts with top inset increase",
			oldCfg:     cfg(0, 0, 0, 0, false),
			newCfg:     cfg(10, 0, 0, 0, false),
			refreshing: true,
			at:         driver.Point{Y: -56},
			want:       driver.Point{Y: -66},
		},
		{
			name:       "refreshing spinner shifts with top inset decrease",
			oldCfg:     cfg(10, 0, 0, 0, false),
			newCfg:     cfg(0, 0, 0, 0, false),
			refreshing: true,
			at:         driver.Point{Y: -66},
			want:       driver.Point{Y: -56},
		},
		{
			name:       "refreshing spinner keeps room on left inset change",
			oldCfg:     cfg(0, 0, 0, 0, false),
			newCfg:     cfg(0, 0, 12, 0, false),
			refreshing: true,
			at:         driver.Point{Y: -56},
			want:       driver.Point{X: -12, Y: -56},
		},
		{
			name:       "refreshing custom indicator keeps room on top inset change",
			oldCfg:     cfg(10, 0, 0, 80, false),
			newCfg:     cfg(24, 0, 0, 80, false),
			refreshing: true,
			at:         driver.Point{Y: -90},
			want:       driver.Point{Y: -104},
		},
		{
			name:       "simultaneous inset and indicator change keeps old room for easing",
			oldCfg:     cfg(0, 0, 0, 0, false),
			newCfg:     cfg(10, 0, 0, 80, false),
			refreshing: true,
			at:         driver.Point{Y: -56},
			want:       driver.Point{Y: -66},
		},
		{
			name:       "refreshing view scrolled away stays put on inset change",
			oldCfg:     cfg(10, 0, 0, 80, false),
			newCfg:     cfg(20, 30, 0, 80, false),
			refreshing: true,
			at:         driver.Point{Y: 0},
			want:       driver.Point{Y: 0},
		},
		{
			name:       "ordinary view at start follows top inset increase",
			oldCfg:     cfg(0, 0, 0, 0, false),
			newCfg:     cfg(15, 0, 0, 0, false),
			refreshing: false,
			at:         driver.Point{Y: 0},
			want:       driver.Point{Y: -15},
		},
		{
			name:       "ordinary view at start follows top inset decrease",
			oldCfg:     cfg(15, 0, 0, 0, false),
			newCfg:     cfg(0, 0, 0, 0, false),
			refreshing: false,
			at:         driver.Point{Y: -15},
			want:       driver.Point{Y: 0},
		},
		{
			name:       "ordinary view scrolled away stays put on inset change",
			oldCfg:     cfg(0, 0, 0, 0, false),
			newCfg:     cfg(15, 0, 0, 0, false),
			refreshing: false,
			at:         driver.Point{Y: 120},
			want:       driver.Point{Y: 120},
		},
		{
			name:       "horizontal view follows left inset without vertical refresh room",
			oldCfg:     cfg(0, 0, 0, 0, true),
			newCfg:     cfg(0, 0, 12, 0, true),
			refreshing: true,
			at:         driver.Point{},
			want:       driver.Point{X: -12},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := keepScrollStart(tc.oldCfg, tc.newCfg, tc.refreshing, tc.at); got != tc.want {
				t.Fatalf("keepScrollStart() = %v, want %v", got, tc.want)
			}
		})
	}
}

// Changing ContentInset while a macOS scroll view rests at its refresh indicator must retain the refresh room (#1546), as on Windows and Linux.
func TestRefreshingKeepsRoomAcrossInsetChanges(t *testing.T) {
	onMain(func() {
		loadAppKit()
		s := &surface{native: objc.ID(classView).Send(selNew), animator: driver.NewAnimator(nil)}
		defer s.native.Send(selRelease)
		defer func() { s.closed = true }()
		v := s.create(driver.KindScroll, 1)
		defer v.native.Send(selRelease)
		defer delete(views, v.native)
		s.views = []*view{nil, v}
		v.frame = driver.Bounds{Size: driver.Size{Width: 200, Height: 300}}
		v.sc.content = driver.Size{Width: 200, Height: 1000}

		settleEase := func(what string) {
			t.Helper()
			p := v.sc.phase
			if p.kind != easing {
				t.Fatalf("%s: phase %v, want easing", what, p.kind)
			}
			v.sc.ticking = v.tickScroll(p.start + p.duration)
		}
		checkAt := func(what string, wantAt, wantReported driver.Point) {
			t.Helper()
			if v.sc.at != wantAt {
				t.Fatalf("%s: offset = %v, want %v", what, v.sc.at, wantAt)
			}
			if got := v.reported(); got != wantReported {
				t.Fatalf("%s: reported = %v, want %v", what, got, wantReported)
			}
		}

		// Start refreshing with the built-in spinner (56 pt room).
		cfg := driver.ScrollConfig{Refreshable: true, Refreshing: true}
		v.configureScroll(&cfg)
		settleEase("start refresh")
		checkAt("rest at spinner", driver.Point{Y: -56}, driver.Point{Y: 0})

		// Non-top inset changes and layout changes retain the refresh room.
		cfg.Behavior.ContentInset.Bottom = 20
		v.configureScroll(&cfg)
		checkAt("bottom inset change", driver.Point{Y: -56}, driver.Point{Y: 0})

		v.setContent(driver.Size{Width: 200, Height: 1200})
		v.frame.Size.Height = 280
		v.sizeScroll()
		checkAt("content and viewport change", driver.Point{Y: -56}, driver.Point{Y: 0})

		// Top and left inset changes keep the refresh room above the new inset.
		cfg.Behavior.ContentInset.Top = 10
		v.configureScroll(&cfg)
		checkAt("top inset increase", driver.Point{Y: -66}, driver.Point{Y: -10})

		cfg.Behavior.ContentInset.Left = 8
		v.configureScroll(&cfg)
		checkAt("left inset change", driver.Point{X: -8, Y: -66}, driver.Point{X: -8, Y: -10})

		// Simultaneous ContentInset and RefreshIndicator changes keep the previous room and ease to the new indicator height.
		cfg.Behavior.ContentInset.Top = 14
		cfg.Behavior.RefreshIndicator = 80
		v.configureScroll(&cfg)
		checkAt("before custom indicator ease", driver.Point{X: -8, Y: -70}, driver.Point{X: -8, Y: -14})
		settleEase("custom indicator height change")
		checkAt("rest at custom indicator", driver.Point{X: -8, Y: -94}, driver.Point{X: -8, Y: -14})

		// Decreasing the top inset while resting at a custom indicator keeps the custom room and commits it when idle.
		cfg.Behavior.ContentInset.Top = 10
		v.configureScroll(&cfg)
		checkAt("top inset decrease at custom indicator", driver.Point{X: -8, Y: -90}, driver.Point{X: -8, Y: -10})
		if v.sc.committed != (driver.Point{X: -8, Y: -90}) {
			t.Fatalf("committed = %v, want {-8 -90}", v.sc.committed)
		}

		// Ending refresh eases back to the ordinary top inset.
		cfg.Refreshing = false
		v.configureScroll(&cfg)
		settleEase("end refresh")
		checkAt("after refresh ends", driver.Point{X: -8, Y: -10}, driver.Point{X: -8, Y: -10})

		// Ordinary inset updates still keep a non-refreshing view at its start and leave scrolled views alone.
		cfg.Behavior.ContentInset.Top = 24
		v.configureScroll(&cfg)
		checkAt("ordinary start inset change", driver.Point{X: -8, Y: -24}, driver.Point{X: -8, Y: -24})

		v.scrollTo(driver.Point{Y: 120}, false)
		cfg.Behavior.ContentInset.Top = 30
		v.configureScroll(&cfg)
		checkAt("ordinary scrolled inset change", driver.Point{X: -8, Y: 120}, driver.Point{X: -8, Y: 120})

		// Explicitly scrolling away while refreshing does not snap back to the refresh room on inset changes.
		v.scrollTo(driver.Point{Y: -30}, false)
		cfg.Refreshing = true
		v.configureScroll(&cfg)
		settleEase("restart refresh")
		checkAt("rest at restarted custom indicator", driver.Point{X: -8, Y: -110}, driver.Point{X: -8, Y: -30})

		v.scrollTo(driver.Point{Y: 0}, false)
		cfg.Behavior.ContentInset.Bottom = 40
		v.configureScroll(&cfg)
		checkAt("scrolled away during refresh", driver.Point{X: -8, Y: 0}, driver.Point{X: -8, Y: 0})

		// A pull-to-refresh confirmed after its spring-back settles also retains its room across inset changes.
		cfg = driver.ScrollConfig{Refreshable: true}
		v.sc.refreshing = false
		v.sc.at = driver.Point{}
		v.sc.committed = driver.Point{}
		v.configureScroll(&cfg)
		v.sc.phase = scrollPhase{kind: wheeling, gesture: true, raw: -80}
		v.moveTo(-80)
		v.wheelEnd(0, 0)
		if !v.sc.refreshing {
			t.Fatal("pull past threshold did not enter refreshing")
		}
		settleEase("pull-to-refresh spring back")
		checkAt("local refresh rest", driver.Point{Y: -56}, driver.Point{Y: 0})

		cfg.Refreshing = true
		cfg.Behavior.ContentInset = driver.Edges{Top: 12, Bottom: 20}
		v.configureScroll(&cfg)
		checkAt("confirming commit with inset change", driver.Point{Y: -68}, driver.Point{Y: -12})
	})
}

func TestMouseWheelLinesScrollAsBrowsersDo(t *testing.T) {
	// A slow notch reports a fraction of a line; a mouse's lines are 40 points, as in Safari and Chrome and on the web target.
	for _, c := range []struct {
		dx, dy, wantX, wantY driver.Points
		precise              bool
	}{
		{0, 1, 0, 40, false},
		{0, 0.1, 0, 4, false},
		{-2, 0, -80, 0, false},
		{3, -7.5, 3, -7.5, true},
	} {
		if x, y := wheelPoints(c.dx, c.dy, c.precise); abs(x-c.wantX) > 1e-9 || abs(y-c.wantY) > 1e-9 {
			t.Errorf("wheelPoints(%v, %v, %v) = (%v, %v), want (%v, %v)", c.dx, c.dy, c.precise, x, y, c.wantX, c.wantY)
		}
	}
}

func TestVirtualScrollbarThumbDragSurvivesScrollTo(t *testing.T) {
	got := make(chan driver.Event, 4)
	eng := engine.Start(actionEngine{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, e driver.Event) {
			if e.Kind == driver.EventVirtualScroll {
				got <- e
			}
		},
	})
	defer eng.Close()

	nextEvent := func(what string) driver.Event {
		t.Helper()
		select {
		case ev := <-got:
			return ev
		case <-time.After(2 * time.Second):
			t.Fatalf("%s: timed out waiting for EventVirtualScroll", what)
			return driver.Event{}
		}
	}

	onMain(func() {
		loadAppKit()
		s := &surface{native: objc.ID(classView).Send(selNew), engine: eng, animator: driver.NewAnimator(func(driver.Event) {})}
		defer s.native.Send(selRelease)
		defer func() { s.closed = true }()
		v := s.create(driver.KindScroll, 1)
		defer v.native.Send(selRelease)
		defer delete(views, v.native)
		s.views = []*view{nil, v}
		v.frame = driver.Bounds{Size: driver.Size{Width: 400, Height: 600}}

		v.setContent(driver.Size{Width: 400, Height: 1_000_000})
		v.configureScroll(&driver.ScrollConfig{VirtualTotal: 28_000_000, VirtualOrigin: 0})
		v.sizeScroll()

		// AXScrollBar reflects the virtual fraction (50% at 13.5M origin + 0.5M offset).
		v.configureScroll(&driver.ScrollConfig{VirtualTotal: 28_000_000, VirtualOrigin: 13_500_000})
		v.scrollTo(driver.Point{Y: 500_000}, false)
		if scrolled := v.axScrolled(); scrolled < 0.499 || scrolled > 0.501 {
			t.Fatalf("axScrolled = %v, want ~0.5", scrolled)
		}

		// Dragging the virtual thumb emits EventVirtualScroll and keeps the drag active across ItemScrollTo.
		v.thumbBegin()
		_, travel, ok := v.thumbRect()
		if !ok || travel <= 0 {
			t.Fatalf("thumbRect = travel %v ok %v", travel, ok)
		}
		v.thumbMove(driver.Point{Y: travel / 4})
		first := nextEvent("first virtual thumb move")
		if first.VirtualOffset < 20_500_000 || first.VirtualOffset > 21_500_000 {
			t.Fatalf("first virtual target = %v, want ~21,000,000", first.VirtualOffset)
		}

		// Simulate engine answering with a window jump (ItemScrollConfig + ItemScrollTo) mid-drag.
		v.configureScroll(&driver.ScrollConfig{VirtualTotal: 28_000_000, VirtualOrigin: 20_500_000})
		v.scrollTo(driver.Point{Y: 500_000}, false)
		if v.sc.phase.kind != onThumb || !v.sc.phase.virtual {
			t.Fatalf("scrollTo cancelled active virtual thumb drag: phase = %+v", v.sc.phase)
		}

		v.thumbMove(driver.Point{Y: travel / 2})
		second := nextEvent("second virtual thumb move")
		if second.VirtualOffset <= first.VirtualOffset {
			t.Fatalf("second virtual target = %v, want > %v", second.VirtualOffset, first.VirtualOffset)
		}
		v.thumbEnd()
		if v.sc.phase.kind != atRest {
			t.Fatalf("after thumbEnd: phase = %+v, want atRest", v.sc.phase)
		}
	})
}

// TestThumbMoveReportsScrollImmediatelyInWindow checks that dragging the
// scrollbar thumb of a scroll view mounted in a window dispatches EventScroll
// immediately instead of deferring it to the next CADisplayLink tick, without
// duplicating the report when the display link later ticks (#4096).
func TestThumbMoveReportsScrollImmediatelyInWindow(t *testing.T) {
	got := make(chan driver.Event, 8)
	eng := engine.Start(actionEngine{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, e driver.Event) {
			switch e.Kind {
			case driver.EventScroll, driver.EventScrollDragStart, driver.EventScrollDragEnd:
				got <- e
			}
		},
	})
	defer eng.Close()

	nextEvent := func(what string) driver.Event {
		t.Helper()
		select {
		case ev := <-got:
			return ev
		case <-time.After(2 * time.Second):
			t.Fatalf("%s: timed out waiting for event", what)
			return driver.Event{}
		}
	}

	onMain(func() {
		loadAppKit()
		pool := objc.ID(apple.Class("NSAutoreleasePool")).Send(selNew)
		defer pool.Send(sel("drain"))

		window := objc.ID(apple.Class("NSWindow")).Send(selAlloc).Send(sel("initWithContentRect:styleMask:backing:defer:"),
			apple.Rect(0, 0, 200, 200), uint(0), uint(2), false)
		window.Send(sel("setReleasedWhenClosed:"), false)
		defer window.Send(selRelease)

		s := newSurface(Options{Width: 200, Height: 200}, false)
		s.window = window
		s.engine = eng
		window.Send(sel("setContentView:"), s.native)

		v := s.create(driver.KindScroll, 1)
		v.events = driver.EventMask(1<<driver.EventScroll | 1<<driver.EventScrollDragStart | 1<<driver.EventScrollDragEnd)
		v.frame = driver.Bounds{Size: driver.Size{Width: 200, Height: 200}}
		v.sc.content = driver.Size{Width: 200, Height: 1000}
		s.views = []*view{nil, v}
		s.native.Send(selAddSubview, v.native)
		defer func() {
			s.stopTicking()
			s.live = nil
			s.delete(v, false)
			s.views = nil
			s.close()
			window.Send(sel("setContentView:"), objc.ID(0))
			delete(views, s.native)
			s.native.Send(selRelease)
		}()

		if apple.Msg(v.native, selWindow) == 0 {
			t.Fatal("scroll view is not mounted in a window")
		}

		v.thumbBegin()
		if ev := nextEvent("thumbBegin"); ev.Kind != driver.EventScrollDragStart {
			t.Fatalf("thumbBegin event = %v, want EventScrollDragStart", ev.Kind)
		}

		_, travel, ok := v.thumbRect()
		if !ok || travel <= 0 {
			t.Fatalf("thumbRect = travel %v ok %v", travel, ok)
		}

		// Dragging the thumb reports EventScroll right away without a tick, even
		// though the view is mounted in a window and registered in s.live.
		v.thumbMove(driver.Point{Y: travel / 4})
		if !s.live[v] {
			t.Fatal("thumbMove on windowed scroll view did not register view in s.live")
		}
		if s.holdsBatches() {
			t.Fatal("s.holdsBatches() = true after thumbMove, want false")
		}
		if v.sc.report {
			t.Fatal("thumbMove left scroll report deferred for display link")
		}
		ev := nextEvent("thumbMove")
		if ev.Kind != driver.EventScroll {
			t.Fatalf("thumbMove event = %v, want EventScroll", ev.Kind)
		}
		if abs(ev.Point.Y-200) > 1 {
			t.Fatalf("thumbMove offset = %+v, want Y ~200", ev.Point)
		}

		// A subsequent display-link tick must not emit a duplicate EventScroll.
		v.tickScroll(mediaTime())
		select {
		case dup := <-got:
			t.Fatalf("display-link tick emitted duplicate event after thumbMove: %+v", dup)
		default:
		}

		// Dragging past the bottom clamps and emits once; dragging further is a no-op.
		v.thumbMove(driver.Point{Y: travel * 2})
		ev = nextEvent("thumbMove clamped")
		if ev.Kind != driver.EventScroll || ev.Point.Y != 800 {
			t.Fatalf("clamped thumbMove event = %+v, want EventScroll at Y=800", ev)
		}
		v.thumbMove(driver.Point{Y: travel * 3})
		select {
		case extra := <-got:
			t.Fatalf("unchanged clamped thumbMove emitted extra event: %+v", extra)
		default:
		}

		// EventScroll arrives strictly before EventScrollDragEnd.
		v.thumbEnd()
		if ev := nextEvent("thumbEnd"); ev.Kind != driver.EventScrollDragEnd {
			t.Fatalf("thumbEnd event = %v, want EventScrollDragEnd", ev.Kind)
		}
	})
}
