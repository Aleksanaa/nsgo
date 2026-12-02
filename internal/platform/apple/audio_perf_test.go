//go:build darwin && !ios

package apple

import (
	"slices"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestShortSoundsLeaveTheMainThreadFree plays a short sound thirty times a second, as a game's effects do (#2743), and measures what the playbacks cost the main thread: each play's Handle, and how long a probe posted to the main queue every millisecond waits, which the work of a playback's end there delays too.
func TestShortSoundsLeaveTheMainThreadFree(t *testing.T) {
	ta := newTestAudio(t)
	ta.send(1, driver.AudioRequest{Command: driver.AudioLoad, Source: driver.ImageSource{Data: toneWAV(60*time.Millisecond, 22050, 1)},
		MaxBytes: driver.MaxSoundBytes, MaxDuration: driver.MaxSoundDuration})
	ta.wait(1, driver.AudioLoaded, 5*time.Second, nil)
	if reason := ta.outputUnavailable(); reason != "" {
		t.Skip(reason)
	}
	time.Sleep(200 * time.Millisecond)

	stop := make(chan struct{})
	type stall struct {
		longest time.Duration
		long    int
	}
	stalls := make(chan stall, 1)
	go func() {
		defer holdMainLoop()()
		var longest time.Duration
		long := 0
		for {
			select {
			case <-stop:
				stalls <- stall{longest, long}
				return
			default:
			}
			posted, done := time.Now(), make(chan struct{})
			OnMain(func() { close(done) })
			<-done
			wait := time.Since(posted)
			longest = max(longest, wait)
			if wait > 4*time.Millisecond {
				long++
			}
			time.Sleep(time.Millisecond)
		}
	}()
	const plays = 90
	var handles []time.Duration
	for i := range plays {
		onMain(func() {
			start := time.Now()
			ta.audio.Handle(1, &driver.AudioRequest{Command: driver.AudioPlay, Playback: uint32(i + 1), Volume: 0.01, Rate: 1 + float32(i%4)/4})
			handles = append(handles, time.Since(start))
		})
		time.Sleep(33 * time.Millisecond)
	}
	for range plays {
		ta.wait(1, driver.AudioPlaybackEnded, 3*time.Second, nil)
	}
	close(stop)
	waits := <-stalls
	slices.Sort(handles)
	var total time.Duration
	for _, d := range handles {
		total += d
	}
	t.Logf("play on the main thread: mean %v, p95 %v, longest %v; main-queue waits: longest %v, %d over 4ms",
		total/plays, handles[plays*95/100], handles[plays-1], waits.longest, waits.long)
	// The 95th percentile, not the longest: one garbage collection or scheduling pause on a shared runner can hold a single play past the bound, while the main-thread engine work this guards against cost every play about 9 ms (#2743).
	if p95 := handles[plays*95/100]; p95 > 2*time.Millisecond {
		t.Errorf("plays held the main thread %v at the 95th percentile", p95)
	}
}
