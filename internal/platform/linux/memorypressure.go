//go:build linux && !android

package linux

import (
	"os"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

const linuxMemoryPSIPath = "/proc/pressure/memory"

func (w *window) watchMemoryPressure() {
	if w.opener != nil || w.memPressureStop != nil {
		return
	}
	if _, err := os.ReadFile(linuxMemoryPSIPath); err != nil {
		return
	}
	stop := make(chan struct{})
	done := make(chan struct{})
	go func() {
		defer close(done)
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		tracker := memoryPSITracker{cooldown: 30 * time.Second}
		for {
			select {
			case <-stop:
				return
			case now := <-ticker.C:
				data, err := os.ReadFile(linuxMemoryPSIPath)
				if err != nil {
					continue
				}
				level, _ := parseMemoryPSI(string(data))
				if emit, ok := tracker.step(level, now); ok && w.engine != nil {
					w.engine.Dispatch(driver.Event{Kind: driver.EventMemoryPressure, Index: int(emit)})
				}
			}
		}
	}()
	w.memPressureStop = sync.OnceFunc(func() {
		close(stop)
		<-done
	})
}

func (w *window) stopMemoryPressure() {
	if w.memPressureStop != nil {
		w.memPressureStop()
		w.memPressureStop = nil
	}
}
