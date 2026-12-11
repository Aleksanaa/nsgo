package apple

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestCanvasAsyncPolicyStaticAndLowFrequencyStaySync(t *testing.T) {
	var p CanvasAsyncPolicy
	p.Set(driver.NewDrawing(nil).FillRect(0, 0, 20, 20))

	t0 := time.Unix(1000, 0)
	// Single paint (static icon / sparkline) stays synchronous.
	p.RecordPaint(t0)
	if async, changed := p.NextAsync(); async || changed {
		t.Fatalf("static paint: async=%v changed=%v, want false/false", async, changed)
	}

	// 9 paints within 1 second stay below FrequentCanvasPaints (10).
	for i := 1; i < FrequentCanvasPaints-1; i++ {
		p.RecordPaint(t0.Add(time.Duration(i) * 50 * time.Millisecond))
		if async, changed := p.NextAsync(); async || changed {
			t.Fatalf("low-freq paint %d: async=%v changed=%v, want false/false", i+1, async, changed)
		}
	}

	// Crossing into the next second resets the window and stays synchronous.
	p.RecordPaint(t0.Add(time.Second))
	if async, changed := p.NextAsync(); async || changed {
		t.Fatalf("next-second low-freq paint: async=%v changed=%v, want false/false", async, changed)
	}
}

func TestCanvasAsyncPolicyHighFrequencyFlipsAsyncAndCoolsDown(t *testing.T) {
	var p CanvasAsyncPolicy
	p.Set(driver.NewDrawing(nil).FillRect(0, 0, 20, 20))

	t0 := time.Unix(2000, 0)
	for i := range FrequentCanvasPaints - 1 {
		p.RecordPaint(t0.Add(time.Duration(i) * 16 * time.Millisecond))
		if async, _ := p.NextAsync(); async {
			t.Fatalf("paint %d unexpectedly enabled async early", i+1)
		}
	}

	// The 10th paint within 1s switches drawsAsynchronously on.
	p.RecordPaint(t0.Add(9 * 16 * time.Millisecond))
	if async, changed := p.NextAsync(); !async || !changed {
		t.Fatalf("10th paint: async=%v changed=%v, want true/true", async, changed)
	}

	// Next paint in the same second stays async without re-sending.
	p.RecordPaint(t0.Add(10 * 16 * time.Millisecond))
	if async, changed := p.NextAsync(); !async || changed {
		t.Fatalf("11th paint: async=%v changed=%v, want true/false", async, changed)
	}

	// First paint of the following second keeps async while the previous second was hot.
	t1 := t0.Add(time.Second)
	p.RecordPaint(t1)
	if async, changed := p.NextAsync(); !async || changed {
		t.Fatalf("first paint of next second: async=%v changed=%v, want true/false", async, changed)
	}

	// Another second later after only 1 paint cools back down to synchronous.
	t2 := t1.Add(time.Second)
	p.RecordPaint(t2)
	if async, changed := p.NextAsync(); async || !changed {
		t.Fatalf("cooled-down paint: async=%v changed=%v, want false/true", async, changed)
	}

	// Re-heat, then verify a 2-second quiet gap cools immediately.
	for i := range FrequentCanvasPaints {
		p.RecordPaint(t2.Add(time.Duration(i+1) * 16 * time.Millisecond))
	}
	if async, changed := p.NextAsync(); !async || !changed {
		t.Fatalf("re-heated paint: async=%v changed=%v, want true/true", async, changed)
	}
	p.RecordPaint(t2.Add(3 * time.Second))
	if async, changed := p.NextAsync(); async || !changed {
		t.Fatalf("after quiet gap: async=%v changed=%v, want false/true", async, changed)
	}
}

func TestCanvasAsyncPolicyStaticPrefixReturnsSyncForCGLayer(t *testing.T) {
	// Build a drawing with >= MinStaticCanvasOps static ops followed by a bound dynamic op.
	d := driver.NewDrawing(nil)
	for i := range MinStaticCanvasOps {
		d.FillRect(float32(i), 0, 2, 2)
	}
	d.FillRect(0, 0, 10, 10)
	d.Slots = []driver.DrawSlot{{Op: len(d.Ops) - 1, Arg: driver.ArgX, Node: 1}}

	var p CanvasAsyncPolicy
	p.Set(d)
	if p.Split.At < MinStaticCanvasOps {
		t.Fatalf("Split.At = %d, want >= %d", p.Split.At, MinStaticCanvasOps)
	}

	t0 := time.Unix(3000, 0)
	for i := range StableCanvasPaints {
		p.RecordPaint(t0.Add(time.Duration(i) * 16 * time.Millisecond))
		if p.ShouldCreateStaticLayer() {
			t.Fatalf("paint %d created static layer before StableCanvasPaints=%d", i+1, StableCanvasPaints)
		}
		async, _ := p.NextAsync()
		if i+1 == FrequentCanvasPaints && !async {
			t.Fatalf("paint %d did not enable async before static layer stabilized", i+1)
		}
		if i+1 == StableCanvasPaints {
			if !p.KeepsStatic() {
				t.Fatal("KeepsStatic() false at StableCanvasPaints")
			}
			if async {
				t.Fatal("canvas stayed async once static prefix reached StableCanvasPaints")
			}
		}
	}

	// Paint #31 runs synchronously on the main thread and creates the CGLayer.
	p.RecordPaint(t0.Add(StableCanvasPaints * 16 * time.Millisecond))
	if !p.ShouldCreateStaticLayer() {
		t.Fatal("paint after StableCanvasPaints did not allow static layer creation")
	}

	// Resetting with nil clears split and paint count.
	p.Set(nil)
	if p.Split.At != 0 || p.Painted != 0 || p.KeepsStatic() {
		t.Fatalf("after Set(nil): Split.At=%d Painted=%d KeepsStatic=%v, want 0/0/false", p.Split.At, p.Painted, p.KeepsStatic())
	}
}
