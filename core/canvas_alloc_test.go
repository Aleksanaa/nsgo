//go:build !race

package core

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestDrawingTextMetricsUncachedApproxZeroAlloc verifies that uncached
// ApproxTextEngine measurements allocate nothing once its pools and cache maps
// are warm. Excluded under -race because sync.Pool intentionally drops entries.
func TestDrawingTextMetricsUncachedApproxZeroAlloc(t *testing.T) {
	font := Font{Family: "HUD", Size: 14, Variant: FontTabularNums}
	var cache driver.TextMetricsCache
	_ = cache.Measure(ApproxTextEngine{}, "HP 100", font)
	_ = cache.Measure(ApproxTextEngine{}, "", font)
	if allocs := testing.AllocsPerRun(100, func() {
		cache.Reset()
		_ = cache.Measure(ApproxTextEngine{}, "HP 100", font)
		_ = cache.Measure(ApproxTextEngine{}, "", font)
	}); allocs != 0 {
		t.Fatalf("uncached ApproxTextEngine TextMetrics allocated %.2f times per run, want 0", allocs)
	}
}
