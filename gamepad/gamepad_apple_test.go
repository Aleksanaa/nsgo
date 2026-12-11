//go:build darwin && !(ios && nsgowatch) && !nsgoandroidhost

package gamepad

import (
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/ebitengine/purego/objc"
)

func TestAppleRumbleConcurrentStress(t *testing.T) {
	if !loadCoreHaptics() {
		t.Skip("CoreHaptics.framework unavailable in this host environment")
	}
	prev := runtime.GOMAXPROCS(max(runtime.GOMAXPROCS(0), 4))
	defer runtime.GOMAXPROCS(prev)

	src := &appleSource{
		ids:     map[objc.ID]int{},
		haptics: map[objc.ID]*appleHaptics{},
	}

	stopContend := make(chan struct{})
	var contender sync.WaitGroup
	contender.Go(func() {
		for {
			select {
			case <-stopContend:
				return
			default:
				src.mu.Lock()
				time.Sleep(100 * time.Microsecond)
				src.mu.Unlock()
				runtime.Gosched()
			}
		}
	})

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range 40 {
				if i%5 == 0 {
					src.StopRumble(0)
					continue
				}
				src.Rumble(0, 0.5, 0.75, 50*time.Millisecond)
			}
		})
	}
	wg.Wait()
	close(stopContend)
	contender.Wait()
}
