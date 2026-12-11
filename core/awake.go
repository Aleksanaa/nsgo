package core

import (
	"sync/atomic"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// KeepAwakeOptions control a power assertion. Display keeps the display on
// as well as preventing idle sleep; false keeps only the computer awake.
type KeepAwakeOptions struct {
	Display bool
}

// KeepAwake keeps the computer from idle sleep until release is called or
// the current scope is disposed. The reason is shown by platforms that list
// power assertions. Releasing more than once is safe.
func (cx *Scope) KeepAwake(reason string, opts KeepAwakeOptions) (release func()) {
	owner := cx.current()
	t := owner.tree()
	if t == nil {
		return func() {}
	}
	t.alertID++
	id := t.alertID
	enableService(t, driver.AwakeEnabler.EnableAwake)
	t.commands = append(t.commands, driver.MountItem{Kind: driver.ItemKeepAwake, Count: id,
		Payload: &driver.KeepAwake{Reason: reason, Display: opts.Display}})
	t.changed = true
	var done atomic.Bool
	var cl *cleanup
	releaseNow := func() {
		cl.remove()
		cl = nil
		if t := owner.tree(); t != nil {
			t.commands = append(t.commands, driver.MountItem{Kind: driver.ItemReleaseAwake, Count: id})
			t.changed = true
		}
	}
	// The posted release marks the hold done only as it runs: Post drops it when the owner is disposed first, and the cleanup then releases the hold instead.
	release = func() {
		owner.Post(func() {
			if done.CompareAndSwap(false, true) {
				releaseNow()
			}
		})
	}
	cl = owner.addCleanup(func() {
		if done.CompareAndSwap(false, true) {
			releaseNow()
		}
	})
	return release
}
