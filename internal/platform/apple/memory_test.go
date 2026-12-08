//go:build darwin

package apple

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestMemoryPressureDispatchFlags(t *testing.T) {
	cases := []struct {
		flags uintptr
		want  driver.MemoryPressure
		ok    bool
	}{
		{0, 0, false},
		{0x01, 0, false}, // DISPATCH_MEMORYPRESSURE_NORMAL
		{dispatchMemoryPressureWarn, driver.MemoryPressureWarning, true},
		{dispatchMemoryPressureCritical, driver.MemoryPressureCritical, true},
		{dispatchMemoryPressureWarn | dispatchMemoryPressureCritical, driver.MemoryPressureCritical, true},
	}
	for _, c := range cases {
		got, ok := memoryPressureFromDispatchFlags(c.flags)
		if got != c.want || ok != c.ok {
			t.Errorf("flags 0x%x = (%v, %v), want (%v, %v)", c.flags, got, ok, c.want, c.ok)
		}
	}
}

func TestObserveMemoryPressureStartAndStop(t *testing.T) {
	stop := ObserveMemoryPressure(func(driver.MemoryPressure) {})
	stop()
	// Calling stop a second time must be a safe no-op.
	stop()
	// Give the dispatch cancel handler a brief moment to clean up the registry entry.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		memPressureMu.Lock()
		n := len(memPressureWatchers)
		memPressureMu.Unlock()
		if n == 0 {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	memPressureMu.Lock()
	n := len(memPressureWatchers)
	memPressureMu.Unlock()
	if n != 0 {
		t.Fatalf("memPressureWatchers still has %d entries after stop", n)
	}
}
