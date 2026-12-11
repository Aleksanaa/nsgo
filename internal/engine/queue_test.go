package engine

import (
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCoalescingDoesNotCrossPostBarrier(t *testing.T) {
	// Queue-level check: resize A -> Post -> resize B must stay 3 messages so B
	// never overwrites A ahead of the Post callback.
	q := &Engine{runner: &runner{wake: make(chan struct{}, 1)}}
	sizeA := driver.Size{Width: 300, Height: 200}
	sizeB := driver.Size{Width: 600, Height: 400}
	q.Resize(sizeA, driver.Geometry{})
	q.enqueue(message{fn: func() {}})
	q.Resize(sizeB, driver.Geometry{})
	drained := q.take()
	if len(drained) != 3 {
		t.Fatalf("queued %d messages, want 3 (resize A, post, resize B)", len(drained))
	}
	if drained[0].resize == nil || *drained[0].resize != sizeA {
		t.Fatalf("slot 0 = %+v, want resize A", drained[0])
	}
	if drained[1].fn == nil {
		t.Fatalf("slot 1 = %+v, want Post callback", drained[1])
	}
	if drained[2].resize == nil || *drained[2].resize != sizeB {
		t.Fatalf("slot 2 = %+v, want resize B", drained[2])
	}

	// End-to-end check on a live engine: Post between resize A and resize B observes A.
	p := &recorder{mounted: make(chan struct{}, 1)}
	var scope *core.Scope
	var mu sync.Mutex
	var effectSizes []driver.Size
	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		cx.Effect(func() {
			sz := cx.Env().Window()
			mu.Lock()
			effectSizes = append(effectSizes, sz)
			mu.Unlock()
		})
		return core.View{}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	defer e.Close()
	e.Sync()

	hold, held := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(held); <-hold }})
	<-held

	var postSaw driver.Size
	waitA := e.ResizeAndWait(sizeA, driver.Geometry{})
	scope.Post(func() { postSaw = scope.Env().Window() })
	waitB := e.ResizeAndWait(sizeB, driver.Geometry{})
	close(hold)

	select {
	case <-waitA:
	case <-time.After(5 * time.Second):
		t.Fatal("ResizeAndWait(A) did not finish")
	}
	select {
	case <-waitB:
	case <-time.After(5 * time.Second):
		t.Fatal("ResizeAndWait(B) did not finish")
	}
	e.Sync()

	if postSaw != sizeA {
		t.Fatalf("Post between resizes saw %v, want %v (resize B jumped ahead of Post)", postSaw, sizeA)
	}
	mu.Lock()
	gotSizes := slices.Clone(effectSizes)
	mu.Unlock()
	if len(gotSizes) == 0 || gotSizes[len(gotSizes)-1] != sizeB {
		t.Fatalf("final observed window size = %v, want %v", gotSizes, sizeB)
	}
}

func TestCoalescingDoesNotCrossDiscreteEventBarrier(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 1)}
	var mu sync.Mutex
	var order []string
	e := Start(p, func(cx *core.Scope) core.Node {
		return core.View{
			TestID: "target",
			OnWheel: func(ev core.WheelEvent) {
				mu.Lock()
				order = append(order, "wheel:"+strconv.Itoa(int(ev.Delta.Y)))
				mu.Unlock()
			},
			OnPress: func(core.PressEvent) {
				mu.Lock()
				order = append(order, "press")
				mu.Unlock()
			},
		}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	defer e.Close()
	e.Sync()

	var target driver.NodeID
	p.mu.Lock()
	for _, b := range p.batches {
		for _, it := range b.Items {
			if it.Kind == driver.ItemViewProps && it.ViewProps.TestID == "target" {
				target = it.ID
			}
		}
	}
	p.mu.Unlock()
	if target == 0 {
		t.Fatal("target node not found")
	}

	hold, held := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(held); <-hold }})
	<-held

	// First two wheel turns coalesce to +15; EventPress acts as a causal barrier;
	// last two wheel turns coalesce to +27 after the press.
	e.Dispatch(driver.Event{Kind: driver.EventWheel, ID: target, Phase: driver.GestureChanged, Delta: driver.Point{Y: 10}})
	e.Dispatch(driver.Event{Kind: driver.EventWheel, ID: target, Phase: driver.GestureChanged, Delta: driver.Point{Y: 5}})
	e.Dispatch(driver.Event{Kind: driver.EventPress, ID: target})
	e.Dispatch(driver.Event{Kind: driver.EventWheel, ID: target, Phase: driver.GestureChanged, Delta: driver.Point{Y: 20}})
	e.Dispatch(driver.Event{Kind: driver.EventWheel, ID: target, Phase: driver.GestureChanged, Delta: driver.Point{Y: 7}})

	close(hold)
	e.Sync()

	mu.Lock()
	defer mu.Unlock()
	want := []string{"wheel:15", "press", "wheel:27"}
	if !slices.Equal(order, want) {
		t.Fatalf("event order = %v, want %v", order, want)
	}
}

func TestCoalescingDoesNotCrossSyncBarrier(t *testing.T) {
	// Queue-level check: frame 1 -> Sync -> frame 2 must not coalesce frame 2 into frame 1,
	// and take() cuts the first batch immediately after Sync.
	q := &Engine{runner: &runner{wake: make(chan struct{}, 1)}}
	t1 := time.Unix(1000, 0)
	t2 := time.Unix(2000, 0)
	syncCh := make(chan struct{})
	q.FrameAt(t1)
	q.enqueue(message{synced: syncCh})
	q.FrameAt(t2)

	first := q.take()
	if len(first) != 2 || !first[0].frame || !first[0].frameAt.Equal(t1) || first[1].synced != syncCh {
		t.Fatalf("first batch = %+v, want [frame(t1), sync]", first)
	}
	second := q.take()
	if len(second) != 1 || !second[0].frame || !second[0].frameAt.Equal(t2) {
		t.Fatalf("second batch = %+v, want [frame(t2)]", second)
	}

	// End-to-end check on a live engine: frame 1 -> Sync -> frame 2 runs both frames in order,
	// and Sync returns after frame 1 has run and committed.
	p := &recorder{mounted: make(chan struct{}, 4), frames: make(chan struct{}, 4)}
	var mu sync.Mutex
	var seen []time.Time
	e := Start(p, func(cx *core.Scope) core.Node {
		var tick func(time.Time)
		tick = func(at time.Time) {
			mu.Lock()
			seen = append(seen, at)
			mu.Unlock()
			cx.RequestAnimationFrame(tick)
		}
		cx.RequestAnimationFrame(tick)
		return core.View{}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	defer e.Close()
	<-p.mounted
	<-p.frames

	hold, held := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(held); <-hold }})
	<-held

	syncDone := make(chan struct{})
	e.FrameAt(t1)
	// Queue Sync directly via enqueue so ordering relative to FrameAt(t2) is deterministic
	// before releasing the engine goroutine.
	syncMarker := make(chan struct{})
	e.enqueue(message{synced: syncMarker})
	go func() {
		<-syncMarker
		close(syncDone)
	}()
	e.FrameAt(t2)

	close(hold)

	select {
	case <-syncDone:
	case <-time.After(5 * time.Second):
		t.Fatal("Sync between frames did not complete")
	}
	e.Sync()

	mu.Lock()
	defer mu.Unlock()
	if len(seen) != 2 || !seen[0].Equal(t1) || !seen[1].Equal(t2) {
		t.Fatalf("frames seen = %v, want [%v %v]", seen, t1, t2)
	}
}

func TestCoalescingDoesNotCrossLifecycleAndControlBarriers(t *testing.T) {
	barriers := []struct {
		name string
		push func(e *Engine)
	}{
		{"remount", func(e *Engine) { e.Remount(func() {}) }},
		{"attach", func(e *Engine) { e.Attach(2, &recorder{}) }},
		{"detach", func(e *Engine) { (&Engine{runner: e.runner, surface: 2}).Close() }},
		{"hidden", func(e *Engine) { e.enqueue(message{hidden: make(chan struct{})}) }},
		{"frameWindow", func(e *Engine) { e.SetFrameWindow(true, true) }},
		{"keyDown", func(e *Engine) {
			e.DispatchKeyDownAsync(driver.Event{Kind: driver.EventKeyDown, ID: 1, Text: "a"})
		}},
		{"pressAt", func(e *Engine) { e.PressAt(driver.Event{Kind: driver.EventPress, Page: driver.Point{X: 5, Y: 5}}) }},
		{"discreteEvent", func(e *Engine) { e.Dispatch(driver.Event{Kind: driver.EventKeyUp, ID: 1, Text: "a"}) }},
	}

	for _, tc := range barriers {
		t.Run(tc.name, func(t *testing.T) {
			e := &Engine{runner: &runner{wake: make(chan struct{}, 1)}}
			e.Dispatch(driver.Event{Kind: driver.EventScroll, ID: 9, Point: driver.Point{Y: 10}})
			tc.push(e)
			e.Dispatch(driver.Event{Kind: driver.EventScroll, ID: 9, Point: driver.Point{Y: 20}})
			q := e.take()
			if len(q) != 3 {
				t.Fatalf("barrier %s: got %d queued messages, want 3", tc.name, len(q))
			}
			if q[0].event.Point.Y != 10 || q[2].event.Point.Y != 20 {
				t.Fatalf("barrier %s: scroll events coalesced across barrier: %+v", tc.name, q)
			}
		})
	}
}

func TestAdjacentCoalescingAndPartialDrainIndexConsistency(t *testing.T) {
	e := &Engine{runner: &runner{
		wake: make(chan struct{}, 1),
		messageQueue: messageQueue{
			maxBatchMessages: 2,
		},
	}}

	// First segment: env + resize + resize coalesce into 1 slot, preserving both waiters.
	w1 := e.ResizeAndWait(driver.Size{Width: 200, Height: 100}, driver.Geometry{})
	e.SetEnvironment(driver.Environment{Dark: true})
	w2 := e.ResizeAndWait(driver.Size{Width: 400, Height: 300}, driver.Geometry{})

	// Barrier separates segment 0 from segment 1.
	e.enqueue(message{fn: func() {}})

	// Second segment: scroll + mouse move + tokens + fonts + frame.
	e.Dispatch(driver.Event{Kind: driver.EventScroll, ID: 3, Point: driver.Point{Y: 1}})
	e.Dispatch(driver.Event{Kind: driver.EventScroll, ID: 3, Point: driver.Point{Y: 5}})
	e.SetTokens(core.Tokens{Values: map[string]string{"a": "#010203"}})
	e.SetTokens(core.Tokens{Values: map[string]string{"a": "#040506"}})
	e.FontsChanged()
	e.FontsChanged()

	// Drain batch 1: ResizeAndWait acts as a fence, so takeBatch stops right
	// after slot 0 (merged resize+env with both waiters) before fn.
	b1, more := e.takeBatch(nil)
	if !more || len(b1) != 1 {
		t.Fatalf("batch 1 = len %d more=%v, want len 1 more=true", len(b1), more)
	}
	if b1[0].resize == nil || b1[0].resize.Width != 400 || b1[0].env == nil || !b1[0].env.Dark || len(b1[0].resized) != 2 {
		t.Fatalf("merged resize slot = %+v", b1[0])
	}
	if b1[0].resized[0] != w1 || b1[0].resized[1] != w2 {
		t.Fatal("resize waiters were not preserved in order")
	}

	// Enqueue another scroll for node 3 AFTER partial drain: must still coalesce into the
	// surviving scroll slot in segment 1 using headSeq indexing!
	e.Dispatch(driver.Event{Kind: driver.EventScroll, ID: 3, Point: driver.Point{Y: 99}})

	b2, more := e.takeBatch(nil)
	if !more || len(b2) != 2 {
		t.Fatalf("batch 2 = len %d more=%v, want len 2 more=true", len(b2), more)
	}
	if b2[0].fn == nil {
		t.Fatalf("batch 2 slot 0 = %+v, want Post barrier", b2[0])
	}
	if b2[1].event.Kind != driver.EventScroll || b2[1].event.Point.Y != 99 {
		t.Fatalf("post-partial-drain scroll did not coalesce: %+v", b2[1])
	}

	b3, more := e.takeBatch(nil)
	if more || len(b3) != 2 || b3[0].tokens == nil || b3[0].tokens.Values["a"] != "#040506" || !b3[1].fonts {
		t.Fatalf("batch 3 = %+v more=%v, want [tokens, fonts]", b3, more)
	}
}

func TestBatchBudgetSplitsLargeBurstAndSignalsBackpressure(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 16)}
	var bpCount atomic.Int32
	var lastBPDepth atomic.Int64
	var scope *core.Scope
	var counter *core.Signal[int]

	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		counter = core.NewSignal(cx, 0)
		return core.Text{ContentFunc: func() string { return strconv.Itoa(counter.Get()) }}
	}, Options{
		Size: driver.Size{Width: 100, Height: 100},
		Queue: QueueOptions{
			MaxBatchMessages: 16,
			SoftLimit:        32,
			OnBackpressure: func(stats QueueStats) {
				bpCount.Add(1)
				lastBPDepth.Store(int64(stats.Depth))
			},
		},
	})
	defer e.Close()
	e.Sync()

	hold, held := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(held); <-hold }})
	<-held

	const total = 100
	var mu sync.Mutex
	got := make([]int, 0, total)
	for i := range total {
		idx := i
		scope.Post(func() {
			mu.Lock()
			got = append(got, idx)
			mu.Unlock()
			counter.Set(idx + 1)
		})
	}

	mid := e.QueueStats()
	if !mid.BackpressureActive || mid.BackpressureEvents != 1 || mid.Depth < total || mid.PeakDepth < total {
		t.Fatalf("backpressure snapshot = %+v, want active with 1 event and depth >= %d", mid, total)
	}
	if bpCount.Load() != 1 || lastBPDepth.Load() < 32 {
		t.Fatalf("OnBackpressure calls=%d depth=%d, want 1 call at >=32", bpCount.Load(), lastBPDepth.Load())
	}

	close(hold)
	e.Sync()

	mu.Lock()
	if len(got) != total {
		t.Fatalf("ran %d callbacks, want %d (zero loss)", len(got), total)
	}
	for i, v := range got {
		if v != i {
			t.Fatalf("callback order[%d] = %d, want %d", i, v, i)
		}
	}
	mu.Unlock()

	after := e.QueueStats()
	if after.Depth != 0 {
		t.Fatalf("final depth = %d, want 0", after.Depth)
	}
	if after.BackpressureActive {
		t.Fatal("backpressure remained active after queue drained")
	}
	if after.Dropped != 0 {
		t.Fatalf("dropped = %d, want 0", after.Dropped)
	}
	if after.BudgetSplits == 0 {
		t.Fatalf("expected budget splits > 0 for %d callbacks with batch limit 16, got %+v", total, after)
	}
	if after.PeakBatchSize > 16 {
		t.Fatalf("peak batch size = %d, want <= 16", after.PeakBatchSize)
	}
	if after.ByClass.Callbacks < total {
		t.Fatalf("callback class count = %d, want >= %d", after.ByClass.Callbacks, total)
	}
	if after.WaitTime.Count == 0 || after.CommitLatency.Count == 0 {
		t.Fatalf("missing latency samples: wait=%+v commit=%+v", after.WaitTime, after.CommitLatency)
	}
}

func TestResizeAndWaitCompletesInItsOwnBoundedBatch(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 8)}
	var scope *core.Scope
	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, Options{
		Size: driver.Size{Width: 100, Height: 100},
		Queue: QueueOptions{
			MaxBatchMessages: 4,
		},
	})
	defer e.Close()
	e.Sync()

	hold1, held1 := make(chan struct{}), make(chan struct{})
	hold2, held2 := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(held1); <-hold1 }})
	<-held1

	// ResizeAndWait sits in batch 1 (index 0); a blocking Post sits in batch 2 (index 5).
	resized := e.ResizeAndWait(driver.Size{Width: 320, Height: 240}, driver.Geometry{})
	for i := range 8 {
		idx := i
		scope.Post(func() {
			if idx == 5 {
				close(held2)
				<-hold2
			}
		})
	}
	close(hold1)

	// ResizeAndWait must finish as soon as batch 1 commits, even while batch 2 is blocked!
	select {
	case <-resized:
	case <-time.After(5 * time.Second):
		t.Fatal("ResizeAndWait in batch 1 was blocked by work in batch 2")
	}
	select {
	case <-held2:
	case <-time.After(5 * time.Second):
		t.Fatal("batch 2 did not start")
	}
	close(hold2)
	e.Sync()
}

func TestMaxBatchDurationSplitsSlowPassAndPreservesSync(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 8)}
	var scope *core.Scope
	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, Options{
		Size: driver.Size{Width: 100, Height: 100},
		Queue: QueueOptions{
			MaxBatchMessages: 64,
			MaxBatchDuration: 4 * time.Millisecond,
		},
	})
	defer e.Close()
	e.Sync()

	hold, held := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(held); <-hold }})
	<-held

	var ran atomic.Int32
	for range 6 {
		scope.Post(func() {
			time.Sleep(3 * time.Millisecond)
			ran.Add(1)
		})
	}
	close(hold)
	e.Sync()

	if got := ran.Load(); got != 6 {
		t.Fatalf("ran = %d, want 6", got)
	}
	stats := e.QueueStats()
	if stats.BudgetSplits == 0 {
		t.Fatalf("expected MaxBatchDuration to split slow pass, stats = %+v", stats)
	}
	if stats.Depth != 0 {
		t.Fatalf("depth after Sync = %d, want 0", stats.Depth)
	}
}

func TestQueueStatsClassCountsAndStoppedDrops(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 4)}
	var scope *core.Scope
	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		return core.View{}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	e.Sync()

	scope.Post(func() {})
	e.Resize(driver.Size{Width: 200, Height: 150}, driver.Geometry{})
	e.Dispatch(driver.Event{Kind: driver.EventScroll, ID: 1, Point: driver.Point{Y: 12}})
	e.Dispatch(driver.Event{Kind: driver.EventPress, ID: 1})
	e.Sync()

	stats := e.QueueStats()
	if stats.ByClass.Callbacks == 0 ||
		stats.ByClass.StateUpdates == 0 ||
		stats.ByClass.CoalescableInput == 0 ||
		stats.ByClass.DiscreteInput == 0 ||
		stats.ByClass.Lifecycle == 0 {
		t.Fatalf("expected every message class to be counted, got %+v", stats.ByClass)
	}
	if stats.Dropped != 0 {
		t.Fatalf("live engine dropped %d messages, want 0", stats.Dropped)
	}

	e.Close()
	e.Dispatch(driver.Event{Kind: driver.EventPress, ID: 1})
	after := e.QueueStats()
	if after.Dropped == 0 {
		t.Fatalf("expected post-stop message to increment Dropped, got %+v", after)
	}
}

func TestMultiWindowMixedStressPreservesCallbacksAndCoalescing(t *testing.T) {
	app := &recorder{mounted: make(chan struct{}, 16)}
	var scope *core.Scope
	var count *core.Signal[int]
	e := Start(app, core.AppRoot(func(cx *core.Scope) {
		scope = cx
		count = core.NewSignal(cx, 0)
		view := func(*core.Scope) core.Node {
			return core.Text{ContentFunc: func() string { return strconv.Itoa(count.Get()) }}
		}
		cx.SetMainView(view)
		cx.OpenWindow(core.WindowOptions{Width: 300, Height: 200}, view)
	}), Options{
		Windows: &core.WindowOptions{Width: 300, Height: 200},
		Queue: QueueOptions{
			MaxBatchMessages: 64,
			SoftLimit:        512,
		},
	})
	defer e.Close()

	app.wait(t, "two windows to open", func() bool {
		return len(app.items(driver.ItemOpenSurface)) == 2
	})
	var ids []uint32
	for _, it := range app.items(driver.ItemOpenSurface) {
		ids = append(ids, it.Surface().ID)
	}
	w1 := e.Attach(ids[0], &recorder{mounted: make(chan struct{}, 16)})
	w2 := e.Attach(ids[1], &recorder{mounted: make(chan struct{}, 16)})
	e.Sync()

	const postCount = 400
	var executed atomic.Int64
	var wg sync.WaitGroup

	// Producer 1: critical non-droppable Post callbacks.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range postCount {
			v := i + 1
			scope.Post(func() {
				executed.Add(1)
				count.Set(v)
			})
		}
	}()

	// Producer 2: window 1 resize + wheel + scroll bursts.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 300 {
			w1.Resize(driver.Size{Width: driver.Points(300 + i%50), Height: 200}, driver.Geometry{})
			w1.Dispatch(driver.Event{Kind: driver.EventScroll, ID: 1, Point: driver.Point{Y: driver.Points(i)}})
			w1.Dispatch(driver.Event{Kind: driver.EventWheel, ID: 1, Phase: driver.GestureChanged, Delta: driver.Point{Y: 2}})
		}
	}()

	// Producer 3: window 2 mouse move + env + discrete press bursts.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for i := range 300 {
			w2.Dispatch(driver.Event{Kind: driver.EventMouseMove, ID: 2, Point: driver.Point{X: driver.Points(i)}})
			if i%25 == 0 {
				w2.SetEnvironment(driver.Environment{Dark: i%50 == 0})
				w2.Dispatch(driver.Event{Kind: driver.EventPress, ID: 2})
			}
		}
	}()

	wg.Wait()
	e.Sync()

	if got := executed.Load(); got != postCount {
		t.Fatalf("executed %d Post callbacks, want %d (zero loss)", got, postCount)
	}
	stats := e.QueueStats()
	if stats.Dropped != 0 {
		t.Fatalf("dropped = %d, want 0", stats.Dropped)
	}
	if stats.Depth != 0 {
		t.Fatalf("depth after Sync = %d, want 0", stats.Depth)
	}
	if stats.Batches == 0 || stats.Processed == 0 {
		t.Fatalf("unexpected stats = %+v", stats)
	}
}

func TestSyncFenceNotDelayedByLaterSlowPost(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 8)}
	var scope *core.Scope
	var text *core.Signal[string]
	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		text = core.NewSignal(cx, "init")
		return core.Text{ContentFunc: text.Get}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	defer e.Close()
	e.Sync()

	holdInit, heldInit := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(heldInit); <-holdInit }})
	<-heldInit

	var mu sync.Mutex
	var order []string
	record := func(step string) {
		mu.Lock()
		order = append(order, step)
		mu.Unlock()
	}

	// Queue: Post A -> Sync -> slow Post B (blocks until test releases it).
	scope.Post(func() {
		record("postA")
		text.Set("afterA")
	})
	syncDone := make(chan struct{})
	e.enqueue(message{synced: syncDone})
	slowEntered, slowRelease := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseSlow := func() { releaseOnce.Do(func() { close(slowRelease) }) }
	t.Cleanup(releaseSlow)
	scope.Post(func() {
		record("postB_start")
		close(slowEntered)
		<-slowRelease
		record("postB_end")
		text.Set("afterB")
	})

	close(holdInit)

	// Sync MUST finish promptly while slow Post B is still blocked.
	select {
	case <-syncDone:
	case <-time.After(2 * time.Second):
		t.Fatal("early Sync fence was delayed behind later slow Post B")
	}
	if !slices.Contains(slices.Collect(values(p.texts())), "afterA") {
		t.Fatal("Post A's commit was not mounted before Sync completed")
	}

	select {
	case <-slowEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("slow Post B did not start after Sync pass")
	}
	releaseSlow()
	e.Sync()

	mu.Lock()
	defer mu.Unlock()
	want := []string{"postA", "postB_start", "postB_end"}
	if !slices.Equal(order, want) {
		t.Fatalf("execution order = %v, want %v", order, want)
	}
}

func TestResizeAndWaitFenceNotDelayedByLaterSlowPost(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 8)}
	var scope *core.Scope
	var observedSize atomic.Int64
	e := Start(p, func(cx *core.Scope) core.Node {
		scope = cx
		cx.Effect(func() {
			observedSize.Store(int64(cx.Env().Window().Width))
		})
		return core.View{}
	}, Options{Size: driver.Size{Width: 100, Height: 100}})
	defer e.Close()
	e.Sync()

	// Case 1: Post A -> ResizeAndWait -> slow Post B.
	holdInit, heldInit := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(heldInit); <-holdInit }})
	<-heldInit

	var mu sync.Mutex
	var order []string
	record := func(step string) {
		mu.Lock()
		order = append(order, step)
		mu.Unlock()
	}

	scope.Post(func() { record("postA") })
	resized := e.ResizeAndWait(driver.Size{Width: 420, Height: 300}, driver.Geometry{})
	slowEntered, slowRelease := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseSlow := func() { releaseOnce.Do(func() { close(slowRelease) }) }
	t.Cleanup(releaseSlow)
	scope.Post(func() {
		record("postB_start")
		close(slowEntered)
		<-slowRelease
		record("postB_end")
	})

	close(holdInit)

	// ResizeAndWait MUST complete before slow Post B unblocks!
	select {
	case <-resized:
	case <-time.After(2 * time.Second):
		t.Fatal("early ResizeAndWait fence was delayed behind later slow Post B")
	}
	if got := observedSize.Load(); got != 420 {
		t.Fatalf("observed width after ResizeAndWait = %d, want 420", got)
	}

	select {
	case <-slowEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("slow Post B did not start after ResizeAndWait pass")
	}
	releaseSlow()
	e.Sync()

	mu.Lock()
	want := []string{"postA", "postB_start", "postB_end"}
	if !slices.Equal(order, want) {
		mu.Unlock()
		t.Fatalf("execution order = %v, want %v", order, want)
	}
	mu.Unlock()

	// Case 2: SetEnvironment coalesces with ResizeAndWait -> still splits before slow Post C!
	hold2, held2 := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(held2); <-hold2 }})
	<-held2

	e.SetEnvironment(driver.Environment{Dark: true})
	resized2 := e.ResizeAndWait(driver.Size{Width: 640, Height: 480}, driver.Geometry{})
	slow2Entered, slow2Release := make(chan struct{}), make(chan struct{})
	var release2Once sync.Once
	releaseSlow2 := func() { release2Once.Do(func() { close(slow2Release) }) }
	t.Cleanup(releaseSlow2)
	scope.Post(func() {
		close(slow2Entered)
		<-slow2Release
	})
	close(hold2)

	select {
	case <-resized2:
	case <-time.After(2 * time.Second):
		t.Fatal("coalesced SetEnvironment+ResizeAndWait fence was delayed behind later slow Post")
	}
	if got := observedSize.Load(); got != 640 {
		t.Fatalf("observed width after coalesced ResizeAndWait = %d, want 640", got)
	}
	select {
	case <-slow2Entered:
	case <-time.After(2 * time.Second):
		t.Fatal("slow Post after coalesced ResizeAndWait did not start")
	}
	releaseSlow2()
	e.Sync()
}

func TestMultiSurfaceFencesNotDelayedByLaterSlowWork(t *testing.T) {
	app := &recorder{mounted: make(chan struct{}, 16)}
	var scope *core.Scope
	var s1Width, s2Width atomic.Int64
	e := Start(app, core.AppRoot(func(cx *core.Scope) {
		scope = cx
		cx.SetMainView(func(wcx *core.Scope) core.Node {
			wcx.Effect(func() { s1Width.Store(int64(wcx.Env().Window().Width)) })
			return core.Text{Content: "win1"}
		})
		cx.OpenWindow(core.WindowOptions{Width: 300, Height: 200}, func(wcx *core.Scope) core.Node {
			wcx.Effect(func() { s2Width.Store(int64(wcx.Env().Window().Width)) })
			return core.Text{Content: "win2"}
		})
	}), Options{Windows: &core.WindowOptions{Width: 300, Height: 200}})
	defer e.Close()

	app.wait(t, "two windows to open", func() bool {
		return len(app.items(driver.ItemOpenSurface)) == 2
	})
	var ids []uint32
	for _, it := range app.items(driver.ItemOpenSurface) {
		ids = append(ids, it.Surface().ID)
	}
	w1 := e.Attach(ids[0], &recorder{mounted: make(chan struct{}, 16)})
	w2 := e.Attach(ids[1], &recorder{mounted: make(chan struct{}, 16)})
	e.Sync()

	// Hold the engine, queue: Post A -> ResizeAndWait(w2) -> Sync -> slow Post B.
	hold, held := make(chan struct{}), make(chan struct{})
	e.push(message{fn: func() { close(held); <-hold }})
	<-held

	var mu sync.Mutex
	var events []string
	rec := func(s string) {
		mu.Lock()
		events = append(events, s)
		mu.Unlock()
	}

	scope.Post(func() { rec("postA") })
	w1.Resize(driver.Size{Width: 350, Height: 200}, driver.Geometry{})
	w2Resized := w2.ResizeAndWait(driver.Size{Width: 500, Height: 250}, driver.Geometry{})
	syncFence := make(chan struct{})
	e.enqueue(message{synced: syncFence})
	slowEntered, slowRelease := make(chan struct{}), make(chan struct{})
	var releaseOnce sync.Once
	releaseSlow := func() { releaseOnce.Do(func() { close(slowRelease) }) }
	t.Cleanup(releaseSlow)
	scope.Post(func() {
		rec("slowPostB_start")
		close(slowEntered)
		<-slowRelease
		rec("slowPostB_end")
	})

	close(hold)

	// Both early fences (w2 ResizeAndWait and Sync) must complete before slow Post B unblocks!
	select {
	case <-w2Resized:
	case <-time.After(2 * time.Second):
		t.Fatal("w2 ResizeAndWait was delayed behind later slow Post B")
	}
	if s1Width.Load() != 350 || s2Width.Load() != 500 {
		t.Fatalf("widths after w2 ResizeAndWait = (%d, %d), want (350, 500)", s1Width.Load(), s2Width.Load())
	}
	select {
	case <-syncFence:
	case <-time.After(2 * time.Second):
		t.Fatal("Sync fence was delayed behind later slow Post B")
	}
	select {
	case <-slowEntered:
	case <-time.After(2 * time.Second):
		t.Fatal("slow Post B did not start after fences")
	}
	releaseSlow()
	e.Sync()

	mu.Lock()
	defer mu.Unlock()
	want := []string{"postA", "slowPostB_start", "slowPostB_end"}
	if !slices.Equal(events, want) {
		t.Fatalf("events = %v, want %v", events, want)
	}
}

func BenchmarkEnqueueNonCoalescableBurst(b *testing.B) {
	for _, n := range []int{100, 1000, 5000} {
		b.Run("N="+strconv.Itoa(n), func(b *testing.B) {
			e := &Engine{runner: &runner{
				wake: make(chan struct{}, 1),
				messageQueue: messageQueue{
					maxBatchMessages: -1,
					softLimit:        -1,
				},
			}}
			noop := func() {}
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				for range n {
					e.enqueue(message{fn: noop})
				}
				_ = e.take()
			}
		})
	}
}

func BenchmarkEnqueueCoalescableBurst(b *testing.B) {
	e := &Engine{runner: &runner{
		wake: make(chan struct{}, 1),
		messageQueue: messageQueue{
			maxBatchMessages: -1,
			softLimit:        -1,
		},
	}}
	sz := driver.Size{Width: 800, Height: 600}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		for i := range 1000 {
			surf := uint32(i % 4)
			node := driver.NodeID(1 + i%8)
			e.enqueue(message{surface: surf, resize: &sz})
			e.enqueue(message{surface: surf, event: driver.Event{Kind: driver.EventScroll, ID: node, Point: driver.Point{Y: driver.Points(i)}}})
			e.enqueue(message{surface: surf, event: driver.Event{Kind: driver.EventWheel, ID: node, Phase: driver.GestureChanged, Delta: driver.Point{Y: 1}}})
			e.enqueue(message{surface: surf, event: driver.Event{Kind: driver.EventMouseMove, ID: node, Point: driver.Point{X: driver.Points(i)}}})
		}
		drained := e.take()
		if len(drained) > 100 {
			b.Fatalf("expected coalescing to bound queue depth, got %d", len(drained))
		}
	}
}

func BenchmarkMixedMultiWindowStress(b *testing.B) {
	app := &recorder{mounted: make(chan struct{}, 1)}
	var scope *core.Scope
	var count *core.Signal[int]
	e := Start(app, core.AppRoot(func(cx *core.Scope) {
		scope = cx
		count = core.NewSignal(cx, 0)
		view := func(*core.Scope) core.Node {
			return core.Text{ContentFunc: func() string { return strconv.Itoa(count.Get()) }}
		}
		cx.SetMainView(view)
		cx.OpenWindow(core.WindowOptions{Width: 300, Height: 200}, view)
	}), Options{
		Windows: &core.WindowOptions{Width: 300, Height: 200},
		Queue: QueueOptions{
			MaxBatchMessages: DefaultMaxBatchMessages,
			SoftLimit:        DefaultQueueSoftLimit,
		},
	})
	defer e.Close()
	for len(app.items(driver.ItemOpenSurface)) < 2 {
		e.Sync()
	}
	var ids []uint32
	for _, it := range app.items(driver.ItemOpenSurface) {
		ids = append(ids, it.Surface().ID)
	}
	w1 := e.Attach(ids[0], &recorder{})
	w2 := e.Attach(ids[1], &recorder{})
	e.Sync()

	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		v := i
		scope.Post(func() { count.Set(v) })
		w1.Resize(driver.Size{Width: driver.Points(300 + i%20), Height: 200}, driver.Geometry{})
		w1.Dispatch(driver.Event{Kind: driver.EventScroll, ID: 1, Point: driver.Point{Y: driver.Points(i)}})
		w2.Dispatch(driver.Event{Kind: driver.EventWheel, ID: 2, Phase: driver.GestureChanged, Delta: driver.Point{Y: 1}})
		w2.Dispatch(driver.Event{Kind: driver.EventMouseMove, ID: 2, Point: driver.Point{X: driver.Points(i)}})
		if i%64 == 63 {
			e.Sync()
		}
	}
	e.Sync()
	b.StopTimer()

	stats := e.QueueStats()
	b.ReportMetric(float64(stats.PeakDepth), "peak-depth")
	b.ReportMetric(float64(stats.WaitTime.P95.Nanoseconds()), "p95-wait-ns")
	b.ReportMetric(float64(stats.WaitTime.P99.Nanoseconds()), "p99-wait-ns")
	b.ReportMetric(float64(stats.CommitLatency.P95.Nanoseconds()), "p95-commit-ns")
	b.ReportMetric(float64(stats.CommitLatency.P99.Nanoseconds()), "p99-commit-ns")
}
