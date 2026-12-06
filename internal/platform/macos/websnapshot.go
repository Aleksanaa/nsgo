//go:build darwin && !ios

package macos

import (
	"errors"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// snapshotWeb answers a WebSnapshot command with the page WebKit renders, at the window's backing scale.
func (v *view) snapshotWeb(it *driver.MountItem) {
	engine, count := v.surface.engine, it.Count
	answer := func(data []byte, err error) { engine.Dispatch(driver.CaptureResult(count, data, err)) }
	opts, _ := it.Data().(*driver.WebSnapshot)
	if v.web == nil || opts == nil {
		answer(nil, errors.New("macos: the view shows no web page"))
		return
	}
	v.web.Snapshot(*opts, float64(v.surface.backingScale()), answer)
}
