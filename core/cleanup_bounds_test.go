package core

import (
	"fmt"
	"math"
	goruntime "runtime"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func liveCleanups(o *Scope) int {
	n := 0
	for _, c := range o.cleanups {
		if c != nil && c.fn != nil {
			n++
		}
	}
	return n
}

func TestStartAnimationBoundsCleanupsAndRunStarts(t *testing.T) {
	var owner *Scope
	var val *AnimatedValue
	var lastRun *AnimationRun
	keepRun := false
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		val = NewAnimatedValue(cx, 0)
		return View{
			TestID: "btn",
			Style:  Style{Width: Pt(50), Height: Pt(50), Animated: &AnimatedStyle{Opacity: val}},
			OnPress: func(PressEvent) {
				owner = cx.current()
				r := cx.StartAnimation(Timing(val, 1, TimingConfig{Duration: 50 * time.Millisecond}), nil)
				if keepRun {
					lastRun = r
				}
			},
		}
	})
	var reports []driver.Event
	anim := driver.NewAnimator(func(e driver.Event) { reports = append(reports, e) })
	var starts, forgets int
	feed := func(b *driver.MountBatch) {
		for _, it := range b.Items {
			if it.Kind == driver.ItemAnimation {
				ops := it.Animation()
				for _, op := range ops {
					switch op.Kind {
					case driver.AnimStart:
						starts++
					case driver.AnimForgetRun:
						forgets++
					}
				}
				anim.Apply(ops)
			}
		}
	}
	feed(h.commit())
	btnID := h.find("btn").id
	press := func() {
		h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: btnID})
	}

	const iterations = 1200
	now := time.Second
	baseline := -1
	for i := range iterations {
		press()
		if baseline < 0 {
			baseline = liveCleanups(owner) - 1
		}
		feed(h.commit())
		anim.Step(now)
		now += 100 * time.Millisecond
		anim.Step(now)
		now += 10 * time.Millisecond
		for _, ev := range reports {
			h.tree.Dispatch(ev)
		}
		reports = nil
		if i%200 == 199 {
			goruntime.GC()
			h.drain()
			feed(h.commit())
		}
	}

	if got := liveCleanups(owner); got != baseline {
		t.Fatalf("live cleanups after %d completed StartAnimation calls = %d, want %d", iterations, got, baseline)
	}
	if len(owner.cleanups) > baseline+4 {
		t.Fatalf("backing cleanup slice grew to %d (baseline %d)", len(owner.cleanups), baseline)
	}

	// Wait for Go's cleanup goroutine to collect discarded *AnimationRun handles and emit AnimForgetRun.
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		goruntime.GC()
		h.drain()
		feed(h.commit())
		if starts-forgets < 50 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if remaining := starts - forgets; remaining >= 50 {
		t.Fatalf("unforgotten animation runs = %d (starts=%d, forgets=%d), want bounded << %d", remaining, starts, forgets, iterations)
	}

	// AnimationRun.Reset on a finished run still puts its value back.
	val.Set(0.2)
	feed(h.commit())
	keepRun = true
	press()
	keepRun = false
	feed(h.commit())
	anim.Step(now)
	now += 100 * time.Millisecond
	anim.Step(now)
	for _, ev := range reports {
		h.tree.Dispatch(ev)
	}
	reports = nil
	if got, _, ok := anim.Value(val.AnimatedNodeID()); !ok || math.Abs(got-1) > 1e-3 {
		t.Fatalf("finished value = %v (ok=%v), want 1", got, ok)
	}
	lastRun.Reset()
	feed(h.commit())
	if got, _, ok := anim.Value(val.AnimatedNodeID()); !ok || math.Abs(got-0.2) > 1e-3 {
		t.Fatalf("after Reset on finished run: value = %v (ok=%v), want 0.2", got, ok)
	}
	goruntime.KeepAlive(lastRun)
	lastRun = nil

	// Disposing the owner stops and forgets an in-progress run.
	child := h.root.Child()
	v2 := NewAnimatedValue(child, 0)
	child.StartAnimation(Timing(v2, 1, TimingConfig{Duration: time.Second}), nil)
	feed(h.commit())
	anim.Step(now)
	if !anim.Running() {
		t.Fatal("expected animation to be running before owner disposal")
	}
	beforeForget := forgets
	child.Dispose()
	feed(h.commit())
	if anim.Running() {
		t.Fatal("disposing owner did not stop in-progress StartAnimation")
	}
	if forgets <= beforeForget {
		t.Fatal("disposing owner did not emit AnimForgetRun for in-progress StartAnimation")
	}
}

func TestAnimateAndTweenBoundCleanupsAndNodes(t *testing.T) {
	var owner *Scope
	var lastTween float64
	var lastAnim float64
	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return View{
			TestID: "btn",
			Style:  Style{Width: Pt(50), Height: Pt(50)},
			OnPress: func(PressEvent) {
				owner = cx.current()
				cx.Animate(20*time.Millisecond, Linear, func(p float64) { lastAnim = p })
				cx.Tween(0, 10, TimingConfig{Duration: 20 * time.Millisecond}, func(v float64) { lastTween = v }, nil)
			},
		}
	})
	var reports []driver.Event
	anim := driver.NewAnimator(func(e driver.Event) { reports = append(reports, e) })
	var createdNodes, releasedNodes int
	feed := func(b *driver.MountBatch) {
		for _, it := range b.Items {
			if it.Kind == driver.ItemAnimation {
				ops := it.Animation()
				for _, op := range ops {
					switch op.Kind {
					case driver.AnimCreateValue:
						createdNodes++
					case driver.AnimRelease:
						releasedNodes++
					}
				}
				anim.Apply(ops)
			}
		}
	}
	feed(h.commit())
	btnID := h.find("btn").id

	const iterations = 1100
	now := time.Second
	baseline := -1
	for range iterations {
		h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: btnID})
		if baseline < 0 {
			// Baseline is the cleanups on owner before Animate (1) + Tween (3: value, run, animate).
			baseline = liveCleanups(owner) - 4
		}
		feed(h.commit())
		// Advance Go frames so Animate finishes.
		h.clock.Advance(30 * time.Millisecond)
		h.frame()
		// Advance platform animator so Tween finishes.
		anim.Step(now)
		now += 30 * time.Millisecond
		anim.Step(now)
		now += 5 * time.Millisecond
		for _, ev := range reports {
			h.tree.Dispatch(ev)
		}
		reports = nil
		feed(h.commit())
	}

	if lastAnim != 1 || lastTween != 10 {
		t.Fatalf("lastAnim=%v lastTween=%v, want 1 and 10", lastAnim, lastTween)
	}
	if got := liveCleanups(owner); got != baseline {
		t.Fatalf("live cleanups after %d Animate+Tween runs = %d, want %d", iterations, got, baseline)
	}
	if createdNodes != iterations || releasedNodes != iterations {
		t.Fatalf("animator value nodes created=%d released=%d, want both %d", createdNodes, releasedNodes, iterations)
	}

	// Early stop on Animate and Tween also removes cleanups and releases Tween's hidden value node.
	child := h.root.Child()
	stopAnim := child.Animate(time.Second, Linear, func(float64) {})
	tw := child.Tween(0, 100, TimingConfig{Duration: time.Second}, func(float64) {}, nil)
	feed(h.commit())
	stopAnim()
	tw.Stop()
	feed(h.commit())
	if got := liveCleanups(child); got != 0 {
		t.Fatalf("live cleanups after early Stop = %d, want 0", got)
	}
	if createdNodes != releasedNodes {
		t.Fatalf("unreleased value nodes after Tween.Stop: created=%d released=%d", createdNodes, releasedNodes)
	}

	// Disposing owner stops in-progress Animate and Tween and releases Tween's value node.
	child2 := h.root.Child()
	animSteps := 0
	child2.Animate(time.Second, Linear, func(float64) { animSteps++ })
	child2.Tween(0, 50, TimingConfig{Duration: time.Second}, func(float64) {}, nil)
	feed(h.commit())
	anim.Step(now)
	child2.Dispose()
	feed(h.commit())
	h.clock.Advance(500 * time.Millisecond)
	h.frame()
	if animSteps != 0 {
		t.Fatalf("Animate ran %d steps after owner disposal", animSteps)
	}
	if anim.Running() {
		t.Fatal("disposing owner did not stop in-progress Tween")
	}
	if createdNodes != releasedNodes {
		t.Fatalf("unreleased value nodes after owner disposal: created=%d released=%d", createdNodes, releasedNodes)
	}
}

func TestSpeakBoundsCleanups(t *testing.T) {
	var owner *Scope
	h := newSpeakHost(t, func(cx *Scope) Node {
		return View{
			TestID: "btn",
			Style:  Style{Width: Pt(50), Height: Pt(50)},
			OnPress: func(PressEvent) {
				owner = cx.current()
				if err := cx.Speak("hello", Voice{}, nil); err != nil {
					t.Errorf("Speak: %v", err)
				}
			},
		}
	})
	btnID := h.find("btn").id
	const iterations = 1100
	baseline := -1
	for i := range iterations {
		h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: btnID})
		if baseline < 0 {
			baseline = liveCleanups(owner) - 1
		}
		it := command(h.commit(), driver.ItemSpeak)
		if it == nil {
			t.Fatalf("iteration %d: missing SpeakStart command", i)
		}
		if i%3 == 0 {
			h.tree.Dispatch(driver.Event{Kind: driver.EventSpeak, Count: it.Count, Data: &driver.SpeakEvent{}})
		} else {
			owner.StopSpeaking()
			h.commit()
		}
	}
	if got := liveCleanups(owner); got != baseline {
		t.Fatalf("live cleanups after %d Speak calls = %d, want %d", iterations, got, baseline)
	}

	// Disposing the owner stops an in-progress utterance.
	child := h.root.Child()
	stopped := false
	if err := child.Speak("still speaking", Voice{}, func(s bool, err error) {
		stopped = s && err == nil
	}); err != nil {
		t.Fatal(err)
	}
	h.commit()
	child.Dispose()
	if !stopped {
		t.Fatal("disposing owner did not stop in-progress Speak utterance")
	}
	if it := command(h.commit(), driver.ItemSpeak); it == nil || it.Speak().Command != driver.SpeakStop {
		t.Fatalf("disposing owner sent %+v, want SpeakStop", it)
	}
}

func TestServiceCleanupsRemovedOnEnd(t *testing.T) {
	var owner *Scope
	var mode string
	var stream *SensorStream
	var speech *SpeechSession
	var releaseAwake func()
	var releaseImage func()
	var stopDiscovery func()

	h := newHost(t, Size{Width: 100, Height: 100}, func(cx *Scope) Node {
		return View{
			TestID: "btn",
			Style:  Style{Width: Pt(50), Height: Pt(50)},
			OnPress: func(PressEvent) {
				owner = cx.current()
				var err error
				switch mode {
				case "locate":
					stream, err = owner.Locate(LocationOptions{}, func(LocationFix, error) {})
				case "watch":
					stream, err = owner.WatchLocation(LocationOptions{}, func(LocationFix) {}, nil)
				case "speech":
					speech, err = owner.StartSpeech(SpeechOptions{Lang: "en-US"})
				case "awake":
					releaseAwake = owner.KeepAwake("work", KeepAwakeOptions{})
				case "image":
					releaseImage = owner.KeepImage(ImageSource{URI: "asset:pic.png"})
				case "browse":
					stopDiscovery, err = owner.BrowseServices("_example._tcp", func(ServiceEvent) {})
				case "advertise":
					stopDiscovery, err = owner.AdvertiseService(LocalService{Name: "App", Type: "_example._tcp", Port: 8080}, nil)
				}
				if err != nil {
					t.Errorf("%s failed: %v", mode, err)
				}
			},
		}
	})
	h.tree.SetEnvironment(Environment{Speech: true, DiscoverServices: true, Locale: "en-US"})
	h.commit()
	btnID := h.find("btn").id
	press := func() {
		h.tree.Dispatch(driver.Event{Kind: driver.EventPress, ID: btnID})
	}

	// Capture baseline cleanups on the button's owner.
	mode = ""
	press()
	baseline := liveCleanups(owner)

	const iterations = 1000

	// 1. Locate (auto-stops on fix).
	mode = "locate"
	for range iterations {
		press()
		it := command(h.commit(), driver.ItemSensor)
		if it == nil {
			t.Fatal("missing sensor command for Locate")
		}
		sensorAnswer(h, it, driver.SensorReport{Location: &driver.LocationFix{Latitude: 1, Longitude: 2}})
		h.commit()
	}
	if got := liveCleanups(owner); got != baseline {
		t.Fatalf("Locate: live cleanups = %d, want %d", got, baseline)
	}

	// 2. WatchLocation (explicit Stop).
	mode = "watch"
	for range iterations {
		press()
		h.commit()
		stream.Stop()
		h.commit()
	}
	if got := liveCleanups(owner); got != baseline {
		t.Fatalf("WatchLocation: live cleanups = %d, want %d", got, baseline)
	}

	// 3. StartSpeech (platform end & Abort).
	mode = "speech"
	for i := range iterations {
		press()
		it := command(h.commit(), driver.ItemSpeech)
		if i%2 == 0 {
			h.tree.Dispatch(driver.Event{Kind: driver.EventSpeech, Count: it.Count, Data: &driver.SpeechEvent{Phase: driver.SpeechEnded, Text: fmt.Sprintf("say %d", i)}})
		} else {
			speech.Abort()
		}
		h.commit()
	}
	if got := liveCleanups(owner); got != baseline {
		t.Fatalf("StartSpeech: live cleanups = %d, want %d", got, baseline)
	}

	// 4. KeepAwake (released).
	mode = "awake"
	for range iterations {
		press()
		releaseAwake()
		h.drain()
		h.commit()
	}
	if got := liveCleanups(owner); got != baseline {
		t.Fatalf("KeepAwake: live cleanups = %d, want %d", got, baseline)
	}

	// 5. KeepImage (released).
	mode = "image"
	for range iterations {
		press()
		releaseImage()
		h.drain()
		h.commit()
	}
	if got := liveCleanups(owner); got != baseline {
		t.Fatalf("KeepImage: live cleanups = %d, want %d", got, baseline)
	}

	// 6. BrowseServices & AdvertiseService (stopped & errored).
	for _, m := range []string{"browse", "advertise"} {
		mode = m
		for i := range iterations {
			press()
			it := command(h.commit(), driver.ItemDiscovery)
			if i%4 == 0 {
				h.tree.Dispatch(driver.Event{Kind: driver.EventDiscovery, Count: it.Count, Data: &driver.DiscoveryReply{Error: "failed"}})
			} else {
				stopDiscovery()
			}
			h.commit()
		}
		if got := liveCleanups(owner); got != baseline {
			t.Fatalf("%s: live cleanups = %d, want %d", m, got, baseline)
		}
	}

	// Disposing an owner still stops live streams, aborts speech, releases holds and stops discovery.
	child := h.root.Child()
	s1, err := child.WatchLocation(LocationOptions{}, func(LocationFix) {}, nil)
	if err != nil {
		t.Fatal(err)
	}
	sp, err := child.StartSpeech(SpeechOptions{Lang: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	child.KeepAwake("hold", KeepAwakeOptions{})
	child.KeepImage(ImageSource{URI: "asset:pinned.png"})
	if _, err := child.BrowseServices("_example._tcp", func(ServiceEvent) {}); err != nil {
		t.Fatal(err)
	}
	h.commit()

	child.Dispose()
	b := h.commit()
	if !s1.Stopped() {
		t.Error("disposing owner did not stop live SensorStream")
	}
	if !sp.Ended() {
		t.Error("disposing owner did not abort live SpeechSession")
	}
	if command(b, driver.ItemReleaseAwake) == nil {
		t.Error("disposing owner did not release KeepAwake hold")
	}
	if command(b, driver.ItemReleaseImage) == nil {
		t.Error("disposing owner did not release KeepImage pin")
	}
	if it := command(b, driver.ItemDiscovery); it == nil || it.Discovery().Op != driver.DiscoveryStop {
		t.Errorf("disposing owner discovery command = %+v, want DiscoveryStop", it)
	}
}
