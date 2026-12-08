//go:build ios

package ios

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPinnedAwakeOutlastsTheLastDisplayHold(t *testing.T) {
	saved, savedSet := awake, setIdleTimer
	t.Cleanup(func() { awake, setIdleTimer = saved, savedSet })
	awake.holds, awake.display, awake.pinned = nil, 0, false
	var sets []bool
	setIdleTimer = func(disabled bool) { sets = append(sets, disabled) }

	s := &surface{}
	s.keepAwake(1, driver.KeepAwake{Display: true})
	s.releaseAwake(1)
	if len(sets) != 2 || !sets[0] || sets[1] {
		t.Fatalf("unpinned hold set the idle timer %v, want [true false]", sets)
	}

	sets = nil
	pinAwake()
	s.keepAwake(2, driver.KeepAwake{Display: true})
	s.releaseAwake(2)
	if len(sets) != 2 || !sets[0] || !sets[1] {
		t.Fatalf("pinned process set the idle timer %v, want [true true] and never false", sets)
	}
}
