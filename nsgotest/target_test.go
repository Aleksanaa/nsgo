package nsgotest

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

type settlingSurface struct {
	noSurface
	sync      func()
	animating func() bool
}

// Native edits precede the app's controlled value; applying the two in separate groups used to put the old native text back over that value.
func TestTargetModelKeepsEventsAndCommitsInOrder(t *testing.T) {
	a := Start(t, func(*core.Scope) core.Node { return core.Input{TestID: "field"} })
	v := a.Find("id:field")
	tg := &target{a: a}
	tg.event(driver.Event{Kind: driver.EventChangeText, ID: v.ID, Text: "loud", Count: 1})
	tg.observe(0, &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemInputValue, ID: v.ID, Value: "LOUD", Count: 1}}})
	tg.drain()
	if v.Text != "LOUD" {
		t.Fatalf("controlled text = %q, want LOUD", v.Text)
	}
	// A subsequent native edit wins over a preceding commit.
	tg.observe(0, &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemInputValue, ID: v.ID, Value: "OTHER", Count: 1}}})
	tg.event(driver.Event{Kind: driver.EventChangeText, ID: v.ID, Text: "OTHER!", Count: 2})
	tg.drain()
	if v.Text != "OTHER!" {
		t.Fatalf("subsequent edit = %q, want OTHER!", v.Text)
	}
	// A slow response to an earlier edit must be rejected just as the native field rejects an ItemInputValue with an old edit count.
	tg.event(driver.Event{Kind: driver.EventChangeText, ID: v.ID, Text: "OTHER!!", Count: 3})
	tg.observe(0, &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemInputValue, ID: v.ID, Value: "STALE", Count: 2}}})
	tg.drain()
	if v.Text != "OTHER!!" {
		t.Fatalf("a stale controlled value replaced the latest edit with %q", v.Text)
	}
	// An old view's focus must not reach a new view reusing its ID.
	tg.event(driver.Event{Kind: driver.EventFocus, ID: v.ID})
	tg.observe(0, &driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemDelete, ID: v.ID},
		{Kind: driver.ItemCreate, ID: v.ID, View: driver.KindInput},
	}})
	tg.drain()
	if a.views[v.ID].Focused {
		t.Fatal("a focus event for the deleted field reached its replacement")
	}
}

func (s settlingSurface) Sync() { s.sync() }
func (s settlingSurface) Animating() bool {
	return s.animating != nil && s.animating()
}

func settleFixture(t *testing.T) (*target, *View, *driver.MountBatch) {
	t.Helper()
	a := Start(t, func(*core.Scope) core.Node { return core.Text{Content: "before"} })
	v := a.Find("text:before")
	batch := &driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemText, ID: v.ID,
		Text: &driver.TextContent{Text: "after"}}}}
	return &target{a: a}, v, batch
}

func TestTargetSettleWaitsForThePendingCommit(t *testing.T) {
	tg, view, batch := settleFixture(t)
	entered, release, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	var once sync.Once
	var calls int
	tg.surface = settlingSurface{sync: func() {
		calls++
		if calls == 1 {
			close(entered)
			<-release
			tg.observe(0, batch)
		}
	}}
	go func() { tg.settle(); close(done) }()
	t.Cleanup(func() { once.Do(func() { close(release) }); <-done })
	select {
	case <-entered:
	case <-done:
		t.Fatal("Settle returned without waiting for the engine")
	case <-time.After(5 * time.Second):
		t.Fatal("Settle did not synchronize with the engine")
	}
	select {
	case <-done:
		t.Fatal("Settle treated the pending commit as a quiet app")
	case <-time.After(2 * quietFor):
	}
	once.Do(func() { close(release) })
	<-done
	if !tg.quiet || view.Text != "after" {
		t.Fatalf("quiet=%v, text=%q, want the completed commit", tg.quiet, view.Text)
	}
}

func TestTargetSettleChecksTheEngineBeforeReturningQuiet(t *testing.T) {
	tg, view, batch := settleFixture(t)
	calls := 0
	tg.surface = settlingSurface{sync: func() {
		calls++
		if calls == 2 {
			// A commit started after the first barrier but did not send its batch until the second barrier completed.
			tg.observe(0, batch)
		}
	}}
	tg.settle()
	if !tg.quiet || view.Text != "after" {
		t.Fatalf("quiet=%v, text=%q, want the commit that finished during the quiet interval", tg.quiet, view.Text)
	}
}

func TestTargetSettleTakesFocusReportedAtItsLastNativeCheck(t *testing.T) {
	a := Start(t, func(*core.Scope) core.Node { return core.Input{TestID: "field"} })
	field := a.Find("id:field")
	tg := &target{a: a, live: true}
	a.target = tg
	defer func() { a.target = nil }()
	tg.observe(0, &driver.MountBatch{Root: a.rootID, Items: []driver.MountItem{{Kind: driver.ItemFocus, ID: field.ID}}})
	tg.drain()
	if field.Focused {
		t.Fatal("the engine's focus request changed focus before the platform reported it")
	}
	syncs := 0
	reported := false
	tg.surface = settlingSurface{sync: func() { syncs++ }, animating: func() bool {
		if syncs == 2 && !reported {
			tg.event(driver.Event{Kind: driver.EventFocus, ID: field.ID})
			reported = true
		}
		return false
	}}
	tg.settle()
	if !tg.quiet || !field.Focused {
		t.Fatalf("quiet=%v, focused=%v, want the native focus in the returned model", tg.quiet, field.Focused)
	}
}

func TestTargetFocusFollowsReportedEventsOnEveryTarget(t *testing.T) {
	for _, targetName := range []string{"web", "ios_simulator", "tvos_simulator", "watchos_simulator", "android", "harmonyos"} {
		t.Run(targetName, func(t *testing.T) {
			a := Start(t, func(*core.Scope) core.Node {
				return core.View{Children: []core.Node{
					core.Input{TestID: "first"},
					core.Input{TestID: "second"},
				}}
			})
			t.Setenv("NSGO_TEST_TARGET", targetName)
			first, second := a.Find("id:first"), a.Find("id:second")
			tg := &target{a: a}
			a.target = tg
			defer func() { a.target = nil }()

			// Focus requests do not mutate the target model before native focus events arrive.
			tg.observe(0, &driver.MountBatch{Root: a.rootID, Items: []driver.MountItem{{Kind: driver.ItemFocus, ID: first.ID}}})
			tg.drain()
			if first.Focused || second.Focused {
				t.Fatalf("ItemFocus mutated focus on %s: first=%v second=%v", targetName, first.Focused, second.Focused)
			}

			// A reported focus event moves focus into first.
			tg.surfaceEvent(0, driver.Event{Kind: driver.EventFocus, ID: first.ID})
			tg.drain()
			if !first.Focused || second.Focused {
				t.Fatalf("EventFocus did not focus first on %s: first=%v second=%v", targetName, first.Focused, second.Focused)
			}

			// Blur requests also wait for the platform's reported EventBlur.
			tg.observe(0, &driver.MountBatch{Root: a.rootID, Items: []driver.MountItem{{Kind: driver.ItemBlur, ID: first.ID}}})
			tg.drain()
			if !first.Focused {
				t.Fatalf("ItemBlur cleared focus on %s before EventBlur", targetName)
			}

			// A settle waits for animating() to finish queued mounts and takes the focus/blur events reported there.
			tg.observe(0, &driver.MountBatch{Root: a.rootID, Items: []driver.MountItem{{Kind: driver.ItemFocus, ID: second.ID}}})
			applied := false
			tg.surface = settlingSurface{sync: func() {}, animating: func() bool {
				if !applied {
					applied = true
					tg.surfaceEvent(0, driver.Event{Kind: driver.EventBlur, ID: first.ID})
					tg.surfaceEvent(0, driver.Event{Kind: driver.EventFocus, ID: second.ID})
					return true
				}
				return false
			}}
			tg.settle()
			if !tg.quiet || first.Focused || !second.Focused {
				t.Fatalf("settle on %s: quiet=%v first=%v second=%v", targetName, tg.quiet, first.Focused, second.Focused)
			}
		})
	}
}

func TestTargetSettleBoundsABlockedEngineAndReusesItsWaiter(t *testing.T) {
	tg, _, _ := settleFixture(t)
	release := make(chan struct{})
	var calls atomic.Int32
	tg.surface = settlingSurface{sync: func() { calls.Add(1); <-release }}
	t.Cleanup(func() { close(release); <-tg.syncing })
	for range 3 {
		start := time.Now()
		tg.settleUntil(start.Add(20 * time.Millisecond))
		if tg.quiet || time.Since(start) > time.Second {
			t.Fatalf("quiet=%v after %s with a blocked engine", tg.quiet, time.Since(start))
		}
	}
	if got := calls.Load(); got != 1 {
		t.Fatalf("started %d engine waiters, want one across timed-out steps", got)
	}
}

func TestTargetSettleBoundsChangingAppsAndPreservesMeasure(t *testing.T) {
	for _, measure := range []bool{false, true} {
		t.Run(map[bool]string{false: "normal", true: "measure"}[measure], func(t *testing.T) {
			tg, _, batch := settleFixture(t)
			tg.a.measure = measure
			tg.surface = settlingSurface{sync: func() {}, animating: func() bool {
				tg.observe(0, batch) // The app keeps committing between polls.
				return false
			}}
			start := time.Now()
			tg.settleUntil(start.Add(500 * time.Millisecond))
			if tg.quiet != measure {
				t.Fatalf("quiet=%v, want %v for an app that keeps committing", tg.quiet, measure)
			}
			if time.Since(start) > 2*time.Second {
				t.Fatal("Settle outlasted its deadline")
			}
		})
	}
}

// engineFixture is a target whose engine runs posts and barriers in order on a goroutine of its own, which owns the app's graph, as a platform's does.
func engineFixture(t *testing.T) (tg *target, count *core.Signal[int], ranOnEngine func() bool) {
	t.Helper()
	tg, _, _ = settleFixture(t)
	tg.a.target = tg
	queue := make(chan func(), 1024)
	stop := make(chan struct{})
	ready := make(chan *core.Scope)
	var engine atomic.Uint64
	go func() {
		engine.Store(currentGoroutineForTest())
		root := core.NewRoot(core.RootOptions{CheckCommits: true, Post: func(fn func()) { queue <- fn }})
		count = core.NewSignal(root, 0)
		ready <- root
		for {
			select {
			case fn := <-queue:
				fn()
			case <-stop:
				return
			}
		}
	}()
	tg.appScope = <-ready
	t.Cleanup(func() { close(stop) })
	tg.surface = settlingSurface{sync: func() {
		done := make(chan struct{})
		queue <- func() { close(done) }
		<-done
	}}
	return tg, count, func() bool { return engine.Load() == currentGoroutineForTest() }
}

func TestTargetPostsRunOnTheEngineAndSettleWhatTheyPost(t *testing.T) {
	tg, count, onEngine := engineFixture(t)
	var off atomic.Int32
	var hop func(left int)
	hop = func(left int) {
		if !onEngine() {
			off.Add(1)
		}
		count.Update(func(n int) int { return n + 1 })
		if left > 0 {
			tg.a.Post(func() { hop(left - 1) })
		}
	}
	tg.a.Post(func() { hop(40) })
	tg.settle()
	if !tg.quiet {
		t.Fatal("Settle did not find the app quiet after the posts")
	}
	if off.Load() != 0 {
		t.Fatalf("%d posted functions ran off the engine's goroutine", off.Load())
	}
	var got int
	tg.a.Post(func() { got = count.Get() })
	tg.settle()
	if got != 41 {
		t.Fatalf("the step ran %d of 41 chained posts", got)
	}
}

func currentGoroutineForTest() uint64 {
	var buf [64]byte
	fields := strings.Fields(string(buf[:runtime.Stack(buf[:], false)]))
	id, _ := strconv.ParseUint(fields[1], 10, 64)
	return id
}

type recordingSurface struct {
	noSurface
	presses []driver.Point
	drags   [][]driver.Point
}

func (s *recordingSurface) Press(at driver.Point, _ time.Duration, _ driver.Modifiers) error {
	s.presses = append(s.presses, at)
	return nil
}

func (s *recordingSurface) Drag(path []driver.Point) error {
	s.drags = append(s.drags, slices.Clone(path))
	return nil
}

func (s *recordingSurface) Sync() {}

type pinchRecordingSurface struct {
	recordingSurface
	pinchAt     driver.Point
	pinchScales []float32
}

func (s *pinchRecordingSurface) Pinch(at driver.Point, scales []float32) error {
	s.pinchAt = at
	s.pinchScales = slices.Clone(scales)
	return nil
}

type skipCaptureTB struct {
	testing.TB
	skipped string
}

func (s *skipCaptureTB) Helper() {}
func (s *skipCaptureTB) Skipf(format string, args ...any) {
	s.skipped = fmt.Sprintf(format, args...)
	runtime.Goexit()
}

func TestTargetDoublePressPanAndPinch(t *testing.T) {
	stage := func(*core.Scope) core.Node {
		return core.View{Style: core.Style{Padding: core.All(40)}, Children: []core.Node{
			core.View{
				TestID:  "stage",
				Style:   core.Style{Width: core.Pt(80), Height: core.Pt(60)},
				OnPress: func(core.PressEvent) {},
				OnPan:   func(core.PanEvent) {},
				OnPinch: func(core.GestureEvent) {},
			},
		}}
	}

	t.Run("supported pinch host", func(t *testing.T) {
		a := Start(t, stage, Size(240, 200))
		surf := &pinchRecordingSurface{}
		a.target = &target{a: a, surface: surf}
		defer func() { a.target = nil }()

		a.DoublePress("id:stage")
		wantCenter := driver.Point{X: 80, Y: 70}
		if len(surf.presses) != 2 || surf.presses[0] != wantCenter || surf.presses[1] != wantCenter {
			t.Fatalf("DoublePress presses = %v, want two presses at %v", surf.presses, wantCenter)
		}

		a.Pan("id:stage", core.Point{X: 15, Y: 10}, core.Point{X: 30, Y: 20})
		wantDrag := []driver.Point{wantCenter, {X: 95, Y: 80}, {X: 110, Y: 90}}
		if len(surf.drags) != 1 || !slices.Equal(surf.drags[0], wantDrag) {
			t.Fatalf("Pan drags = %v, want [%v]", surf.drags, wantDrag)
		}

		a.Pinch("id:stage", 1, 1.5, 2)
		if surf.pinchAt != wantCenter || !slices.Equal(surf.pinchScales, []float32{1, 1.5, 2}) {
			t.Fatalf("Pinch at=%v scales=%v, want at=%v scales=[1 1.5 2]", surf.pinchAt, surf.pinchScales, wantCenter)
		}
	})

	t.Run("unsupported pinch host runs prior steps then skips at pinch", func(t *testing.T) {
		a := Start(t, stage, Size(240, 200))
		t.Setenv("NSGO_TEST_TARGET", "watchos_simulator")
		surf := &recordingSurface{}
		capTB := &skipCaptureTB{TB: t}
		a.t = capTB
		a.target = &target{a: a, surface: surf}
		defer func() { a.target = nil; a.t = t }()

		reachedAfterPinch := false
		done := make(chan struct{})
		go func() {
			defer close(done)
			a.DoublePress("id:stage")
			a.Pan("id:stage", core.Point{X: 20, Y: 0})
			a.Pinch("id:stage", 1.5, 2)
			reachedAfterPinch = true
		}()
		<-done

		if len(surf.presses) != 2 || len(surf.drags) != 1 {
			t.Fatalf("prior steps did not run before pinch skip: presses=%d drags=%d", len(surf.presses), len(surf.drags))
		}
		if reachedAfterPinch {
			t.Fatal("execution continued past unsupported Pinch step")
		}
		if !strings.Contains(capTB.skipped, "pinch(id:stage, [1.5 2])") || !strings.Contains(capTB.skipped, "watchos_simulator") {
			t.Fatalf("skip reason = %q, want step name and target", capTB.skipped)
		}
	})
}

// Reproduces the target-mode sprite animation race: the engine commits pooled
// canvas drawings at frame rate, the platform immediately releases each
// superseded drawing, and target.drain applies queued batches concurrently on
// the test goroutine.
func TestTargetObserveRetainsPooledCanvasDrawingsUnderConcurrentDrain(t *testing.T) {
	clock := core.NewManualClock(time.Unix(0, 0))
	root := core.NewRoot(core.RootOptions{Post: func(func()) {}, Clock: clock})
	defer root.Dispose()
	tree := core.NewTree(root, core.ApproxTextEngine{})
	tree.Resize(core.Size{Width: 400, Height: 300}, core.Geometry{})

	atlas := core.Src("asset:perf/sprite-atlas.png")
	sprites := []core.AtlasSprite{{
		Rect:      core.Bounds{Size: core.Size{Width: 32, Height: 32}},
		Transform: core.AtlasTransform{A: 1, D: 1, TX: 8, TY: 8},
	}}
	var frame *core.Signal[int]
	tree.Mount(func(cx *core.Scope) core.Node {
		frame = core.NewSignal(cx, 0)
		return core.Canvas{
			TestID: "sprites",
			Style:  core.Style{Width: core.Pt(400), Height: core.Pt(300)},
			Draw: func(d *core.Drawing, _ core.Size) {
				v := frame.Get()
				for i := range 64 {
					d.DrawImageFrom(atlas, 0, 0, 32, 32, float32((i*17+v)%300), float32((i*13+v)%200), 16, 16)
				}
				d.DrawAtlas(atlas, sprites)
			},
		}
	})

	a := &App{
		t:     t,
		Clock: clock,
		start: clock.Now(),
		views: map[driver.NodeID]*View{},
		edits: map[driver.NodeID]uint32{},
		anim:  driver.NewAnimator(func(driver.Event) {}),
	}
	tg := &target{a: a}
	a.target = tg

	// Initial commit populates the canvas view and starts the platform lease.
	first := tree.Commit()
	if first == nil {
		t.Fatal("initial commit returned nil batch")
	}
	tg.observe(0, first)
	driver.RetainBatchDrawings(first)
	var platformDrawing *driver.Drawing
	for _, it := range first.Items {
		if it.Kind == driver.ItemCanvas {
			platformDrawing = it.Drawing
		}
	}
	tg.drain()
	before := a.Find("id:sprites").Drawing
	beforeOps := before.Ops

	var done atomic.Bool
	var wg sync.WaitGroup
	wg.Go(func() {
		for !done.Load() {
			tg.drain()
			runtime.Gosched()
		}
		tg.drain()
	})

	seen := []*driver.Drawing{platformDrawing}
	for i := 1; i <= 250; i++ {
		frame.Set(i)
		b := tree.Commit()
		if b == nil {
			continue
		}
		// Order matches engine.observed.Mount: observe queues for the test
		// goroutine, then the platform retains the new drawing and releases the
		// previous one before target.drain necessarily runs.
		tg.observe(0, b)
		driver.RetainBatchDrawings(b)
		for _, it := range b.Items {
			if it.Kind == driver.ItemCanvas {
				seen = append(seen, it.Drawing)
				was := platformDrawing
				platformDrawing = it.Drawing
				was.Release()
			}
		}
		if i%5 == 0 {
			runtime.Gosched()
		}
	}

	done.Store(true)
	wg.Wait()

	v := a.Find("id:sprites")
	if v == nil || v.Drawing == nil {
		t.Fatal("canvas view missing drawing after concurrent drain")
	}
	if len(v.Drawing.Ops) != 65 || v.Drawing.Ops[0].X != 250 {
		t.Fatalf("latest drawing = %d ops, want 65 with first image at x=250", len(v.Drawing.Ops))
	}

	// The platform and the model release their leases independently; the
	// snapshots kept by the test do not hold any of the recording pool.
	platformDrawing.Release()
	if !platformDrawing.InUse() {
		t.Fatal("the active model released its source before the surface closed")
	}
	tg.mainClosed()
	tg.releaseUpdates()
	for i, d := range seen {
		if d.InUse() {
			t.Fatalf("drawing %d still InUse after platform and model release", i)
		}
	}
	if len(before.Ops) != 65 || before.Ops[0].X != 0 || beforeOps[0].X != 0 {
		t.Fatal("initial drawing changed after later commits and surface close")
	}
}

type detailedScreenshotSurface struct {
	noSurface
	png      []byte
	fallback bool
}

func (s detailedScreenshotSurface) Sync() {}
func (s detailedScreenshotSurface) ScreenshotDetailed() (testhost.ScreenshotResult, error) {
	return testhost.ScreenshotResult{PNG: s.png, Fallback: s.fallback}, nil
}

func TestScreenshotMarksFallbackSurface(t *testing.T) {
	captureStdout := func(fn func()) string {
		t.Helper()
		old := os.Stdout
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		os.Stdout = w
		var buf bytes.Buffer
		done := make(chan struct{})
		go func() {
			_, _ = io.Copy(&buf, r)
			close(done)
		}()
		fn()
		w.Close()
		os.Stdout = old
		<-done
		r.Close()
		return buf.String()
	}

	root := func(*core.Scope) core.Node { return core.View{TestID: "root"} }
	pngBytes := []byte("\x89PNG\r\n\x1a\n")

	a := Start(t, root, Size(100, 100))
	a.target = &target{a: a, surface: detailedScreenshotSurface{png: pngBytes, fallback: false}}
	normalOut := captureStdout(func() { a.Screenshot("composite") })
	if strings.Contains(normalOut, ":fallback") || !strings.Contains(normalOut, "nsgo-screenshot ") {
		t.Errorf("composite screenshot stdout = %q, want nsgo-screenshot without :fallback", normalOut)
	}

	a.target = &target{a: a, surface: detailedScreenshotSurface{png: pngBytes, fallback: true}}
	fallbackOut := captureStdout(func() { a.Screenshot("degraded") })
	if !strings.Contains(fallbackOut, ":fallback ") {
		t.Errorf("fallback screenshot stdout = %q, want :fallback marker on nsgo-screenshot line", fallbackOut)
	}
	a.target = nil
}

// A target answers the permission requests the test answers, through the dispatch of the surface asking, and leaves the others to the platform, whose prompt may wait for a user (#3090).
func TestTargetAnswersOnlyThePermissionsTheTestAnswers(t *testing.T) {
	a := Start(t, func(*core.Scope) core.Node { return core.View{} })
	tg := &target{a: a}
	camera := driver.MountItem{Kind: driver.ItemPermission, Count: 7, Payload: &driver.PermissionRequest{Command: driver.PermissionAsk, Name: string(core.PermissionCamera)}}
	notify := driver.MountItem{Kind: driver.ItemNotificationPermission, Count: 8, On: true}
	var got []driver.Event
	dispatch := func(ev driver.Event) { got = append(got, ev) }
	tg.syncAnswers()
	if tg.take(0, &camera, dispatch) {
		t.Fatal("the target took a request the test does not answer")
	}
	a.PermissionAnswers[core.PermissionCamera] = core.PermissionDenied
	tg.syncAnswers()
	if !tg.take(0, &camera, dispatch) || tg.take(0, &notify, dispatch) {
		t.Fatal("the target took other requests than the camera's, the one the test answers")
	}
	a.target = tg
	defer func() { a.target = nil }()
	tg.observe(0, &driver.MountBatch{Items: []driver.MountItem{camera, notify}})
	tg.drain()
	if len(got) != 1 || got[0].Kind != driver.EventPermission || got[0].Count != 7 || core.PermissionStatus(got[0].Index) != core.PermissionDenied {
		t.Fatalf("answers = %+v, want the camera's, denied", got)
	}
	if len(tg.taken) != 0 {
		t.Fatalf("taken = %v, want none left once applied", tg.taken)
	}
}

func TestAdvanceDeterministicFramesMatchHeadlessAndTarget(t *testing.T) {
	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	spring := core.LayoutTransition{Curve: core.LayoutSpring, Response: 250 * time.Millisecond, DampingRatio: 0.7}

	type result struct {
		rafTimes    []time.Time
		tweenValues []float64
		shownX      core.Points
	}

	buildView := func(out *result, moveOut **core.Signal[bool], scopeOut **core.Scope) func(*core.Scope) core.Node {
		return func(cx *core.Scope) core.Node {
			*scopeOut = cx
			moved := core.NewSignal(cx, false)
			*moveOut = moved

			var raf func(time.Time)
			raf = func(at time.Time) {
				out.rafTimes = append(out.rafTimes, at)
				cx.RequestAnimationFrame(raf)
			}
			cx.RequestAnimationFrame(raf)

			cx.Tween(0, 100, core.TimingConfig{Duration: 400 * time.Millisecond}, func(v float64) {
				out.tweenValues = append(out.tweenValues, v)
			}, nil)

			return core.View{
				Style: core.Style{Width: core.Pt(400), Height: core.Pt(200)},
				Children: []core.Node{
					core.View{
						TestID: "box",
						StyleFunc: func() core.Style {
							left := core.Pt(0)
							if moved.Get() {
								left = core.Pt(200)
							}
							return core.Style{
								Position: core.Absolute,
								Left:     left,
								Top:      core.Pt(0),
								Width:    core.Pt(40),
								Height:   core.Pt(40),
							}
						},
					},
				},
			}
		}
	}

	// 1. Run headless baseline.
	var headless result
	var hMove *core.Signal[bool]
	var hScope *core.Scope
	hApp := Start(t, buildView(&headless, &hMove, &hScope), Clock(core.NewManualClock(t0)), Size(400, 200), ManualFrames())
	hScope.AnimateLayout(core.LayoutAnimation{Update: &spring})
	hMove.Set(true)
	hApp.Settle()
	hApp.Advance(300 * time.Millisecond)
	headless.shownX = hApp.Find("id:box").ShownFrame.Origin.X

	// 2. Run target-advance path driven by a separate engine goroutine with
	// ManualClock + StepFrame + Observe (matching engine.Start + testhost).
	var targeted result
	var tMove *core.Signal[bool]
	var tScope *core.Scope
	tClock := core.NewManualClock(t0)

	tApp := &App{
		t:     t,
		Clock: tClock,
		start: tClock.Now(),
		size:  driver.Size{Width: 400, Height: 200},
		views: map[driver.NodeID]*View{},
		edits: map[driver.NodeID]uint32{},
		anim:  driver.NewAnimator(func(driver.Event) {}),
	}
	tg := &target{a: tApp}
	tApp.target = tg

	type engineCmd struct {
		fn        func()
		stepFrame chan bool
		syncDone  chan struct{}
	}
	queue := make(chan engineCmd, 128)
	stop := make(chan struct{})
	mounted := make(chan struct{})
	go func() {
		var frameWanted bool
		root := core.NewRoot(core.RootOptions{
			CheckCommits: true,
			Clock:        tClock,
			Post:         func(fn func()) { queue <- engineCmd{fn: fn} },
			RequestFrame: func() { frameWanted = true },
		})
		defer root.Dispose()
		tree := core.NewTree(root, core.ApproxTextEngine{})
		tree.SetViewPacing(false)
		tree.Resize(driver.Size{Width: 400, Height: 200}, driver.Geometry{})
		tree.Mount(buildView(&targeted, &tMove, &tScope))
		if b := tree.Commit(); b != nil {
			tg.observe(0, b)
		}
		close(mounted)
		for {
			select {
			case cmd := <-queue:
				switch {
				case cmd.fn != nil:
					cmd.fn()
					if b := tree.Commit(); b != nil {
						tg.observe(0, b)
					}
				case cmd.stepFrame != nil:
					ran := false
					if frameWanted {
						frameWanted = false
						root.RunFrame()
						ran = true
					}
					if b := tree.Commit(); b != nil {
						tg.observe(0, b)
					}
					cmd.stepFrame <- ran
				case cmd.syncDone != nil:
					if b := tree.Commit(); b != nil {
						tg.observe(0, b)
					}
					close(cmd.syncDone)
				}
			case <-stop:
				return
			}
		}
	}()
	t.Cleanup(func() { close(stop) })
	<-mounted

	syncEngine := func() {
		done := make(chan struct{})
		queue <- engineCmd{syncDone: done}
		<-done
	}
	tg.surface = settlingSurface{sync: syncEngine}
	tg.source = tg.surface
	tg.stepFrames = func() bool {
		done := make(chan bool, 1)
		queue <- engineCmd{stepFrame: done}
		return <-done
	}
	tg.drain()

	queue <- engineCmd{fn: func() {
		tScope.AnimateLayout(core.LayoutAnimation{Update: &spring})
		tMove.Set(true)
	}}
	syncEngine()
	tg.drain()

	tApp.Advance(300 * time.Millisecond)
	targeted.shownX = tApp.Find("id:box").ShownFrame.Origin.X

	if len(headless.rafTimes) != 18 {
		t.Fatalf("headless RAF frame count = %d, want 18 for 300ms at 60Hz", len(headless.rafTimes))
	}
	if !slices.Equal(targeted.rafTimes, headless.rafTimes) {
		t.Fatalf("target RAF timestamps (%d) != headless (%d):\ntarget:   %v\nheadless: %v",
			len(targeted.rafTimes), len(headless.rafTimes), targeted.rafTimes, headless.rafTimes)
	}
	if !slices.Equal(targeted.tweenValues, headless.tweenValues) {
		t.Fatalf("target tween values != headless:\ntarget:   %v\nheadless: %v",
			targeted.tweenValues, headless.tweenValues)
	}
	if last := targeted.tweenValues[len(targeted.tweenValues)-1]; last != 75 {
		t.Fatalf("tween after 300ms of 400ms = %v, want 75", last)
	}
	if targeted.shownX != headless.shownX {
		t.Fatalf("target AnimateLayout ShownFrame.X = %v, want headless %v", targeted.shownX, headless.shownX)
	}
}

func TestHeadlessWaitUntilDecouplesVirtualTimeFromCPULoad(t *testing.T) {
	if onTarget() {
		t.Skip("checks headless WaitUntil virtual-time budgeting")
	}

	runScenario := func(t *testing.T, name string, frameDelay time.Duration) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			startApp := func(t *testing.T) (*App, *atomic.Bool, *atomic.Bool, *atomic.Int32) {
				t.Helper()
				var timerDone, animDone atomic.Bool
				var frames atomic.Int32
				app := Start(t, func(cx *core.Scope) core.Node {
					cx.AfterFunc(200*time.Millisecond, func() { timerDone.Store(true) })
					var tick func(time.Time)
					tick = func(at time.Time) {
						frames.Add(1)
						if frameDelay > 0 {
							time.Sleep(frameDelay)
						}
						if !animDone.Load() {
							cx.RequestAnimationFrame(tick)
						}
					}
					cx.RequestAnimationFrame(tick)
					cx.Animate(200*time.Millisecond, core.Linear, func(p float64) {
						if p >= 1 {
							animDone.Store(true)
						}
					})
					return core.View{}
				})
				return app, &timerDone, &animDone, &frames
			}

			// 100ms timeout waiting on a 200ms virtual timer/animation must fail
			// after advancing exactly 100ms of virtual time, even under 25ms/frame load.
			app100, timerDone100, animDone100, _ := startApp(t)
			t0 := app100.Clock.Now()
			if app100.waitUntil(100*time.Millisecond, func() bool { return timerDone100.Load() && animDone100.Load() }) {
				t.Fatalf("waitUntil(100ms) succeeded for a 200ms timer/animation (virtual elapsed %v)", app100.Clock.Now().Sub(t0))
			}
			if got := app100.Clock.Now().Sub(t0); got != 100*time.Millisecond {
				t.Fatalf("waitUntil(100ms) advanced virtual clock by %v, want 100ms", got)
			}

			// 250ms timeout waiting on the same 200ms virtual timer/animation must
			// succeed at 200ms virtual time even when 12 * 25ms = 300ms > 250ms wall time.
			app250, timerDone250, animDone250, frames250 := startApp(t)
			t1 := app250.Clock.Now()
			if !app250.waitUntil(250*time.Millisecond, func() bool { return timerDone250.Load() && animDone250.Load() }) {
				t.Fatalf("waitUntil(250ms) timed out for a 200ms timer/animation (virtual elapsed %v, frames=%d)", app250.Clock.Now().Sub(t1), frames250.Load())
			}
			if elapsed := app250.Clock.Now().Sub(t1); elapsed < 200*time.Millisecond || elapsed > 200*time.Millisecond+driver.FrameInterval {
				t.Fatalf("waitUntil(250ms) virtual elapsed = %v, want ~200ms", elapsed)
			}
		})
	}

	runScenario(t, "fast_cpu", 0)
	runScenario(t, "injected_25ms_per_frame_delay", 25*time.Millisecond)

	// A background goroutine that completes after real time and then schedules a
	// virtual timer must still retain virtual budget to finish that timer.
	t.Run("async_goroutine_then_virtual_timer", func(t *testing.T) {
		var done atomic.Bool
		var scope *core.Scope
		app := Start(t, func(cx *core.Scope) core.Node {
			scope = cx
			return core.View{}
		})
		go func() {
			time.Sleep(60 * time.Millisecond)
			scope.Post(func() {
				scope.AfterFunc(200*time.Millisecond, func() { done.Store(true) })
			})
		}()
		app.WaitUntil(time.Second, done.Load)
	})
}

type pressHoldRecordingSurface struct {
	noSurface
	order []string
}

func (s *pressHoldRecordingSurface) Sync() {
	s.order = append(s.order, "sync")
}

func (s *pressHoldRecordingSurface) PressWhile(_ driver.Point, _ time.Duration, _ driver.Modifiers, during func()) error {
	s.order = append(s.order, "down")
	s.Sync()
	if during != nil {
		during()
	}
	s.order = append(s.order, "up")
	return nil
}

type delayedPressSurface struct {
	noSurface
	press func(at driver.Point, hold time.Duration, mods driver.Modifiers) error
	sync  func()
}

func (s *delayedPressSurface) Press(at driver.Point, hold time.Duration, mods driver.Modifiers) error {
	return s.press(at, hold, mods)
}

func (s *delayedPressSurface) Sync() {
	if s.sync != nil {
		s.sync()
	}
}

func TestTargetPressWhileSynchronizesOnPressDownWithoutSleeping(t *testing.T) {
	t.Run("PressHoldSurface", func(t *testing.T) {
		a := Start(t, func(*core.Scope) core.Node { return core.View{} })
		surf := &pressHoldRecordingSurface{}
		tg := &target{a: a, surface: surf}

		start := time.Now()
		tg.pressWhile(driver.Point{X: 10, Y: 10}, 2*time.Second, func() {
			surf.order = append(surf.order, "during")
		})
		if elapsed := time.Since(start); elapsed >= 500*time.Millisecond {
			t.Fatalf("PressHoldSurface pressWhile slept for %v, want immediate sync", elapsed)
		}
		want := []string{"down", "sync", "during", "up"}
		if !slices.Equal(surf.order, want) {
			t.Fatalf("order = %v, want %v", surf.order, want)
		}
	})

	t.Run("fallback_waits_for_press_down_event_past_half_hold", func(t *testing.T) {
		a := Start(t, func(*core.Scope) core.Node { return core.View{} })
		tg := &target{a: a}
		var mu sync.Mutex
		var order []string
		record := func(step string) {
			mu.Lock()
			order = append(order, step)
			mu.Unlock()
		}
		duringRan := make(chan struct{})
		tg.surface = &delayedPressSurface{
			press: func(_ driver.Point, hold time.Duration, _ driver.Modifiers) error {
				// Delay press-down past hold/2 to prove pressWhile waits on the
				// readiness signal rather than a wall-clock sleep(hold/2).
				time.Sleep(hold/2 + 40*time.Millisecond)
				record("down")
				tg.surfaceEvent(0, driver.Event{Kind: driver.EventPressDown})
				<-duringRan
				record("up")
				return nil
			},
			sync: func() { record("sync") },
		}

		tg.pressWhile(driver.Point{X: 10, Y: 10}, 60*time.Millisecond, func() {
			record("during")
			close(duringRan)
		})
		want := []string{"down", "sync", "during", "up"}
		if !slices.Equal(order, want) {
			t.Fatalf("order = %v, want %v", order, want)
		}
	})

	t.Run("fallback_immediate_press_does_not_sleep", func(t *testing.T) {
		a := Start(t, func(*core.Scope) core.Node { return core.View{} })
		surf := &recordingSurface{}
		tg := &target{a: a, surface: surf}

		ran := false
		start := time.Now()
		tg.pressWhile(driver.Point{X: 5, Y: 5}, 2*time.Second, func() { ran = true })
		if !ran {
			t.Fatal("during did not run")
		}
		if elapsed := time.Since(start); elapsed >= 500*time.Millisecond {
			t.Fatalf("fallback pressWhile slept for %v on immediate Press", elapsed)
		}
	})
}
