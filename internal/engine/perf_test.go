package engine

import (
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func ms(n int64) time.Duration { return time.Duration(n) * time.Millisecond }

func TestStatOfSamples(t *testing.T) {
	samples := make([]time.Duration, 0, 100)
	for i := int64(1); i <= 100; i++ {
		samples = append(samples, ms(i))
	}
	stat := statOf(samples)
	if stat.Mean != 50500*time.Microsecond || stat.P50 != ms(50) || stat.P95 != ms(95) || stat.P99 != ms(99) || stat.Max != ms(100) {
		t.Fatalf("stat = %+v", stat)
	}
	if statOf(nil) != (Stat{}) {
		t.Fatal("empty samples have statistics")
	}
}

func TestReadingsOfEmptySnapshot(t *testing.T) {
	text := (PerfSnapshot{}).Readings()
	if !strings.HasPrefix(text, "   0 FPS   max 0 · -") {
		t.Errorf("readings = %q", text)
	}
	if !strings.Contains(text, "CPU -  GPU -  MEM -") {
		t.Errorf("readings = %q", text)
	}
}

func TestTextRoundTripReadingsUseRecentRequests(t *testing.T) {
	monitor := NewPerfMonitor()
	if got := monitor.Snapshot().TextRoundTrip; got != nil {
		t.Fatalf("unmeasured text round trip = %+v", got)
	}
	monitor.RecordTextRoundTrip(time.Second)
	for range perfCapacity {
		monitor.RecordTextRoundTrip(2 * time.Millisecond)
	}
	got := monitor.Snapshot()
	if got.TextRoundTrip == nil || got.TextRoundTrip.Mean != 2*time.Millisecond || got.TextRoundTrip.P95 != 2*time.Millisecond {
		t.Fatalf("text round trip = %+v", got.TextRoundTrip)
	}
	if !strings.Contains(got.Readings(), "TEXT   2.00  p95   2.00") ||
		!strings.Contains(got.String(), "text round trip 2.00ms p95 2.00ms") {
		t.Fatalf("text timings missing from panel or log: %q, %q", got.Readings(), got.String())
	}
}

func TestFramesAreRefreshesThatChangedSomething(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	period := 8333 * time.Microsecond
	for i := range perfWarmup + 10 {
		monitor.RecordWork(ms(1), true)
		// Work that changed nothing is part of the next frame's cost.
		monitor.RecordWork(ms(1), false)
		monitor.Vsync(start.Add(period*time.Duration(i)), period)
		// A refresh with nothing new is not a frame.
		monitor.Vsync(start.Add(period*time.Duration(i)+period/2), period)
	}
	snapshot := monitor.Snapshot()
	if len(snapshot.Frames) != 10 {
		t.Fatalf("frames = %d, want 10", len(snapshot.Frames))
	}
	if snapshot.Frame.Mean != ms(2) {
		t.Errorf("frame mean = %v, want 2ms", snapshot.Frame.Mean)
	}
	if snapshot.RefreshRate == nil || *(snapshot.RefreshRate)-120 > 0.5 || 120-*(snapshot.RefreshRate) > 0.5 {
		t.Errorf("refresh rate = %v, want 120", snapshot.RefreshRate)
	}
	// 2ms frames could run at 500 per second, but not on a 120 Hz display.
	if snapshot.MaxFPS-120 > 0.5 || 120-snapshot.MaxFPS > 0.5 {
		t.Errorf("max fps = %v, want 120", snapshot.MaxFPS)
	}
	if snapshot.Dropped != 0 {
		t.Errorf("dropped = %v, want 0", snapshot.Dropped)
	}
}

func TestSlowFramesAreDropped(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	period := ms(16)
	for i := range perfWarmup + 4 {
		if i%2 == 0 {
			monitor.RecordWork(ms(20), true)
		} else {
			monitor.RecordWork(ms(1), true)
		}
		monitor.Vsync(start.Add(period*time.Duration(i)), period)
	}
	if got := monitor.Snapshot().Dropped; got != 0.5 {
		t.Errorf("dropped = %v, want 0.5", got)
	}
}

func TestCommitsAfterWarmup(t *testing.T) {
	monitor := NewPerfMonitor()
	for range perfWarmup + 3 {
		monitor.RecordCommit(CommitTiming{App: ms(1), Core: ms(2), Items: 4})
	}
	snapshot := monitor.Snapshot()
	if snapshot.Commits != 3 {
		t.Errorf("commits = %v, want 3", snapshot.Commits)
	}
	if snapshot.App.Mean != ms(1) || snapshot.Core.P95 != ms(2) || snapshot.Items != 4 {
		t.Errorf("commit readings = %+v", snapshot)
	}
}

func TestPassesAreTheEnginesWakeUps(t *testing.T) {
	monitor := NewPerfMonitor()
	for range 4 {
		monitor.RecordBusy(ms(2))
	}
	snapshot := monitor.Snapshot()
	if snapshot.Passes != 4 {
		t.Errorf("passes = %v, want 4", snapshot.Passes)
	}
}

func TestLatencyIsKeptAfterTheColdFrames(t *testing.T) {
	monitor := NewPerfMonitor()
	monitor.RecordLatency(ms(9))
	if got := monitor.Snapshot().Latency; got != (Stat{}) {
		t.Fatalf("cold latency = %+v, want none", got)
	}
	start := time.Now()
	for i := range perfWarmup {
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(start.Add(time.Duration(i)*ms(16)), ms(16))
	}
	monitor.RecordLatency(ms(3))
	if got := monitor.Snapshot().Latency.Mean; got != ms(3) {
		t.Errorf("latency = %v, want 3ms", got)
	}
}

func TestIdleRefreshesClearWork(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	monitor.RecordWork(ms(5), false)
	monitor.Vsync(start, ms(16))
	// The idle work is gone: the frames that follow cost only their own work.
	for i := range perfWarmup {
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(start.Add(time.Duration(i+1)*ms(16)), ms(16))
	}
	monitor.RecordWork(ms(2), true)
	monitor.Vsync(start.Add(time.Duration(perfWarmup+1)*ms(16)), ms(16))
	if got := monitor.Snapshot().Frame.Mean; got != ms(2) {
		t.Errorf("frame mean = %v, want 2ms", got)
	}
}

func TestSamplesStayBounded(t *testing.T) {
	monitor := NewPerfMonitor()
	for range perfWarmup + perfCapacity + 20 {
		monitor.RecordCommit(CommitTiming{App: ms(1), Core: ms(1), Items: 1})
	}
	monitor.mu.Lock()
	commits := len(monitor.inner.commits)
	monitor.mu.Unlock()
	if commits != perfCapacity {
		t.Errorf("commits kept = %d, want %d", commits, perfCapacity)
	}
}

func TestProcessSampleInSnapshot(t *testing.T) {
	monitor := NewPerfMonitor()
	cpu, gpu := float32(12), float32(3)
	memory := uint64(96_000_000)
	monitor.SetProcess(ProcessSample{CPU: &cpu, GPU: &gpu, Memory: &memory})
	snapshot := monitor.Snapshot()
	if snapshot.Process.CPU == nil || *snapshot.Process.CPU != 12 {
		t.Errorf("cpu = %v", snapshot.Process.CPU)
	}
	if !strings.Contains(snapshot.Readings(), "CPU 12%  GPU 3%  MEM 96 MB") {
		t.Errorf("readings = %q", snapshot.Readings())
	}
}

func TestPerfRecordsCommitItems(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 16)}
	monitor := NewPerfMonitor()
	var count *core.Signal[int]
	e := Start(p, func(cx *core.Scope) core.Node {
		count = core.NewSignal(cx, 0)
		return core.View{OnPress: func(core.PressEvent) { count.Update(func(n int) int { return n + 1 }) }, TestID: "button", Children: []core.Node{
			core.Text{ContentFunc: func() string { return strconv.Itoa(count.Get()) }},
		}}
	}, Options{Size: driver.Size{Width: 100, Height: 100}, Perf: monitor})
	defer e.Close()
	<-p.mounted
	var button driver.NodeID
	p.mu.Lock()
	for _, b := range p.batches {
		for _, it := range b.Items {
			if it.Kind == driver.ItemViewProps && it.ViewProps.TestID == "button" {
				button = it.ID
			}
		}
	}
	p.mu.Unlock()
	if button == 0 {
		t.Fatal("button not found")
	}
	for range perfWarmup + 2 {
		e.Dispatch(driver.Event{Kind: driver.EventPress, ID: button})
		select {
		case <-p.mounted:
		case <-time.After(2 * time.Second):
			t.Fatal("no commit")
		}
	}
	if got := monitor.Snapshot().Items; got == 0 {
		t.Fatal("commits have no mount items")
	}
	p.mu.Lock()
	batches := len(p.batches)
	last := p.batches[batches-1]
	p.mu.Unlock()
	if last.Sent.IsZero() {
		t.Fatal("a measured commit was not timestamped")
	}
}

// A wake that finds the queue drained, as a push between a wake and the
// take that drained it leaves, makes no pass.
func TestAWakeWithNothingQueuedMakesNoPass(t *testing.T) {
	p := &recorder{mounted: make(chan struct{}, 1)}
	monitor := NewPerfMonitor()
	e := Start(p, func(cx *core.Scope) core.Node { return core.View{} }, Options{Perf: monitor})
	defer e.Close()
	<-p.mounted
	// The second Sync waits out the first's pass, which records as it ends.
	e.Sync()
	e.Sync()
	before := monitor.Snapshot().Passes
	for range 3 {
		e.wake <- struct{}{}
		time.Sleep(10 * time.Millisecond)
	}
	e.Sync()
	e.Sync()
	if passes := monitor.Snapshot().Passes - before; passes > 2 {
		t.Errorf("three empty wakes and two syncs made %.0f passes, want the syncs' at most", passes)
	}
}

func TestPerfSnapshotIncludesP99IntervalsAndGC(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	period := 8333 * time.Microsecond
	for i := range perfWarmup + 100 {
		cost := ms(1)
		if i >= perfWarmup+95 {
			cost = ms(6)
		}
		if i == perfWarmup+99 {
			cost = ms(11)
		}
		monitor.RecordWork(cost, true)
		monitor.Vsync(start.Add(period*time.Duration(i)), period)
	}
	runtime.GC()
	snap := monitor.Snapshot()
	if snap.Frame.P50 != ms(1) || snap.Frame.P95 != ms(1) || snap.Frame.P99 != ms(6) || snap.Frame.Max != ms(11) {
		t.Fatalf("frame stat = %+v, want p50=1ms p95=1ms p99=6ms max=11ms", snap.Frame)
	}
	if snap.FrameInterval.P50 != period || snap.FrameInterval.P95 != period || snap.FrameInterval.P99 != period {
		t.Fatalf("frame interval stat = %+v, want %v", snap.FrameInterval, period)
	}
	if snap.GC.CyclesPerSec <= 0 {
		t.Errorf("expected positive GC cycles/s after runtime.GC(), got %v", snap.GC.CyclesPerSec)
	}
	line := snap.String()
	for _, want := range []string{"p50 1.00ms p95 1.00ms p99 6.00ms max 11.00ms", "interval p50 8.33ms p95 8.33ms p99 8.33ms jitter p95 0.00ms", "gc ", "pause p95 "} {
		if !strings.Contains(line, want) {
			t.Errorf("snapshot string missing %q: %s", want, line)
		}
	}
}

func TestPerfSnapshotFrameIntervalJitterMatchesPerFrameDeviation(t *testing.T) {
	monitor := NewPerfMonitor()
	start := time.Now()
	period := 8333 * time.Microsecond // 120 Hz
	// Warmup frames at steady cadence.
	ts := start
	for range perfWarmup {
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(ts, period)
		ts = ts.Add(period)
	}
	// 100 shown frames -> 99 intervals: 90 smooth (1 period) and 9 double-vsync stalls (2 periods).
	// 95th percentile of |interval - period| is 1 period (~8.33ms).
	for i := range 100 {
		monitor.RecordWork(ms(1), true)
		monitor.Vsync(ts, period)
		if i >= 90 {
			ts = ts.Add(2 * period)
		} else {
			ts = ts.Add(period)
		}
	}
	snap := monitor.Snapshot()
	if snap.FrameIntervalJitter.P95 < 8*time.Millisecond || snap.FrameIntervalJitter.P95 > 9*time.Millisecond {
		t.Fatalf("FrameIntervalJitter.P95 = %v, want ~8.33ms", snap.FrameIntervalJitter.P95)
	}
	if !strings.Contains(snap.String(), "jitter p95 8.33ms") {
		t.Errorf("snapshot string missing per-frame jitter p95: %s", snap.String())
	}
}
