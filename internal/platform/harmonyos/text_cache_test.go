package harmonyos

import (
	"fmt"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMeasureCacheLRUEvictionOrder(t *testing.T) {
	c := newMeasureCache(3)
	k1 := measureKey{text: "one", size: 16, weight: 400}
	k2 := measureKey{text: "two", size: 16, weight: 400}
	k3 := measureKey{text: "three", size: 16, weight: 400}
	k4 := measureKey{text: "four", size: 16, weight: 400}

	c.put(k1, driver.Size{Width: 10, Height: 20})
	c.put(k2, driver.Size{Width: 20, Height: 20})
	c.put(k3, driver.Size{Width: 30, Height: 20})
	if c.len() != 3 {
		t.Fatalf("len = %d, want 3", c.len())
	}

	// Touch k1 so k2 becomes the least recently used entry.
	if got, ok := c.get(k1); !ok || got.Width != 10 {
		t.Fatalf("get(k1) = (%+v, %v), want ({10 20}, true)", got, ok)
	}
	// peek must not promote k2.
	if got, ok := c.peek(k2); !ok || got.Width != 20 {
		t.Fatalf("peek(k2) = (%+v, %v), want ({20 20}, true)", got, ok)
	}

	// Inserting k4 must evict k2 while preserving k1 and k3.
	c.put(k4, driver.Size{Width: 40, Height: 20})
	if c.len() != 3 {
		t.Fatalf("len after evict = %d, want 3", c.len())
	}
	if _, ok := c.get(k2); ok {
		t.Fatal("k2 should have been evicted as LRU")
	}
	for _, tc := range []struct {
		name string
		key  measureKey
		w    driver.Points
	}{
		{"k1", k1, 10},
		{"k3", k3, 30},
		{"k4", k4, 40},
	} {
		if got, ok := c.get(tc.key); !ok || got.Width != tc.w {
			t.Errorf("get(%s) = (%+v, %v), want Width %v", tc.name, got, ok, tc.w)
		}
	}

	// Updating an existing key keeps capacity and refreshes its value.
	c.put(k3, driver.Size{Width: 33, Height: 22})
	if c.len() != 3 {
		t.Fatalf("len after update = %d, want 3", c.len())
	}
	if got, ok := c.get(k3); !ok || got != (driver.Size{Width: 33, Height: 22}) {
		t.Fatalf("updated k3 = (%+v, %v), want ({33 22}, true)", got, ok)
	}
}

func TestMeasureCacheSingleAndTwoSlotLimits(t *testing.T) {
	for _, limit := range []int{1, 2} {
		c := newMeasureCache(limit)
		for i := range 6 {
			k := measureKey{text: fmt.Sprintf("item-%d", i), size: 16, weight: 400}
			c.put(k, driver.Size{Width: driver.Points(i + 1), Height: 16})
			if c.len() > limit {
				t.Fatalf("limit=%d: len=%d exceeded limit", limit, c.len())
			}
			if got, ok := c.get(k); !ok || got.Width != driver.Points(i+1) {
				t.Fatalf("limit=%d: get(%d) = (%+v, %v)", limit, i, got, ok)
			}
		}
		if c.len() != limit {
			t.Fatalf("limit=%d: final len = %d", limit, c.len())
		}
	}
}

func TestMeasureCacheSeparatesFontFamily(t *testing.T) {
	var c measureCache
	prop := measureKey{text: "iiii", size: 14, weight: 400, family: ""}
	mono := measureKey{text: "iiii", size: 14, weight: 400, family: driver.FontMonospace}
	custom := measureKey{text: "iiii", size: 14, weight: 400, family: "HarmonyOS Sans"}

	c.put(prop, driver.Size{Width: 16, Height: 18})
	c.put(mono, driver.Size{Width: 32, Height: 18})
	c.put(custom, driver.Size{Width: 20, Height: 18})

	if got, ok := c.get(prop); !ok || got.Width != 16 {
		t.Fatalf("proportional = (%+v, %v), want Width 16", got, ok)
	}
	if got, ok := c.get(mono); !ok || got.Width != 32 {
		t.Fatalf("monospace = (%+v, %v), want Width 32", got, ok)
	}
	if got, ok := c.get(custom); !ok || got.Width != 20 {
		t.Fatalf("custom = (%+v, %v), want Width 20", got, ok)
	}
}

// TestMeasureCacheSteadyStateHitRatePastCapacity confirms that overflowing
// 4,096 unique strings evicts only the oldest entries rather than wiping the
// entire cache to a 0% hit rate.
func TestMeasureCacheSteadyStateHitRatePastCapacity(t *testing.T) {
	var c measureCache
	keyOf := func(i int) measureKey {
		return measureKey{text: fmt.Sprintf("row-%d", i), size: 16, weight: 400}
	}

	// Fill to exact default capacity (4,096).
	for i := range measureCacheCapacity {
		c.put(keyOf(i), driver.Size{Width: driver.Points(i), Height: 20})
	}
	if c.len() != measureCacheCapacity {
		t.Fatalf("len = %d, want %d", c.len(), measureCacheCapacity)
	}

	// Overflow by one entry: only entry 0 should be evicted, not all 4,096.
	c.put(keyOf(measureCacheCapacity), driver.Size{Width: measureCacheCapacity, Height: 20})
	if c.len() != measureCacheCapacity {
		t.Fatalf("len after +1 = %d, want %d", c.len(), measureCacheCapacity)
	}
	if _, ok := c.peek(keyOf(0)); ok {
		t.Fatal("oldest entry 0 should have been evicted")
	}
	hits := 0
	for i := 1; i <= measureCacheCapacity; i++ {
		if _, ok := c.peek(keyOf(i)); ok {
			hits++
		}
	}
	if hits != measureCacheCapacity {
		t.Fatalf("retained entries after +1 overflow = %d/%d, want %d", hits, measureCacheCapacity, measureCacheCapacity)
	}

	// Simulate steady-state list scrolling: 512 hot UI labels accessed every
	// pass while 2,000 cold streaming rows churn through the cache.
	const hotCount = 512
	const coldTotal = 2000
	for i := range hotCount {
		c.put(measureKey{text: fmt.Sprintf("hot-%d", i), size: 14, weight: 500}, driver.Size{Width: 80, Height: 18})
	}
	hotHits, hotChecks := 0, 0
	for cold := range coldTotal {
		c.put(measureKey{text: fmt.Sprintf("cold-%d", cold), size: 14, weight: 400}, driver.Size{Width: 120, Height: 18})
		if cold%100 == 0 {
			for i := range hotCount {
				hotChecks++
				if _, ok := c.get(measureKey{text: fmt.Sprintf("hot-%d", i), size: 14, weight: 500}); ok {
					hotHits++
				}
			}
		}
	}
	if hotHits != hotChecks {
		t.Fatalf("hot working-set hits = %d/%d, want 100%% retention under churn", hotHits, hotChecks)
	}
}
