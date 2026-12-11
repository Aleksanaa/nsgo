package scheduler

import (
	"math"
	"testing"
	"time"
)

func TestNormalizeRate(t *testing.T) {
	zero, ok := NormalizeRate(RateRange{})
	if !ok || zero != (RateRange{}) {
		t.Fatalf("zero range = %+v, %v", zero, ok)
	}
	prefOnly, ok := NormalizeRate(RateRange{Preferred: 60})
	if !ok || prefOnly != (RateRange{Minimum: 60, Maximum: 60, Preferred: 60}) {
		t.Fatalf("preferred only = %+v, %v", prefOnly, ok)
	}
	minMax, ok := NormalizeRate(RateRange{Minimum: 30, Maximum: 120})
	if !ok || minMax != (RateRange{Minimum: 30, Maximum: 120, Preferred: 120}) {
		t.Fatalf("min/max = %+v, %v", minMax, ok)
	}
	for _, bad := range []RateRange{
		{Preferred: -1},
		{Minimum: 60, Preferred: 30, Maximum: 120},
		{Minimum: 30, Preferred: 120, Maximum: 60},
		{Preferred: float32(math.NaN())},
		{Maximum: float32(math.Inf(1))},
	} {
		if _, ok := NormalizeRate(bad); ok {
			t.Errorf("NormalizeRate(%+v): expected invalid", bad)
		}
	}
}

func TestFrameCadenceMonotonicAndPreferredRate(t *testing.T) {
	var c FrameCadence
	if _, changed := c.SetRate(RateRange{Preferred: 30}); !changed {
		t.Fatal("SetRate(30) did not change cadence")
	}
	t0 := time.Unix(100, 0)
	at, due := c.Take(t0)
	if !due || !at.Equal(t0) {
		t.Fatalf("first Take = (%v, %v), want (%v, true)", at, due, t0)
	}

	// Earlier timestamp is clamped and not due.
	at, due = c.Take(t0.Add(-5 * time.Millisecond))
	if due || !at.Equal(t0) {
		t.Fatalf("retrograde Take = (%v, %v), want (%v, false)", at, due, t0)
	}

	// Half an interval at 30 Hz (~16.67ms) is skipped.
	at, due = c.Take(t0.Add(time.Second / 60))
	if due {
		t.Fatalf("half-interval frame delivered early at %v", at)
	}

	// Full interval at 30 Hz is delivered.
	t1 := t0.Add(time.Second / 30)
	at, due = c.Take(t1)
	if !due || !at.Equal(t1) {
		t.Fatalf("30 Hz Take = (%v, %v), want (%v, true)", at, due, t1)
	}

	// Retuning skips duplicate timestamp within tolerance, then delivers next distinct frame.
	if _, changed := c.SetRate(RateRange{Preferred: 60}); !changed {
		t.Fatal("SetRate(60) did not change cadence")
	}
	if _, due := c.Take(t1.Add(100 * time.Microsecond)); due {
		t.Fatal("retuned cadence delivered duplicate presentation timestamp")
	}
	t2 := t1.Add(time.Millisecond)
	if at, due := c.Take(t2); !due || !at.Equal(t2) {
		t.Fatalf("retuned distinct frame = (%v, %v), want (%v, true)", at, due, t2)
	}
}
