package windows

import (
	"testing"
	"testing/synctest"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestFrameClockCadenceAndPromotion(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var flushes, posts int
		c := newFrameClock(func() bool {
			flushes++
			time.Sleep(frameInterval)
			return true
		}, func() bool {
			posts++
			return true
		})
		defer c.close()
		a := driver.NewAnimator(nil)
		start := func(id uint32, rate float64) {
			a.Apply([]driver.AnimationOp{
				{Kind: driver.AnimCreateValue, Node: id},
				{Kind: driver.AnimStart, ID: id, Endless: true,
					Animation: &driver.Animation{Kind: driver.AnimationTiming, Value: id, To: 1,
						Timing: driver.TimingConfig{Duration: time.Second}, FrameRate: rate}},
			})
			c.setPace(animationFramePace(a.FrameRate(), 60))
		}
		wantPosts := 0
		take := func(paced bool) {
			t.Helper()
			synctest.Wait()
			wantPosts++
			if posts != wantPosts {
				t.Fatalf("posted %d ticks, want %d", posts, wantPosts)
			}
			now := time.Now()
			frame, ok := c.take(now)
			if !ok || frame.paced != paced {
				t.Fatalf("take = (%+v, %v), want a tick with paced = %v", frame, ok, paced)
			}
			if paced && !frame.composed.IsZero() || !paced && !frame.composed.Equal(now) {
				t.Fatalf("wrong composition timestamp for paced = %v: %v", paced, frame.composed)
			}
		}
		waitForNext := func(period time.Duration) {
			t.Helper()
			time.Sleep(period - time.Millisecond)
			synctest.Wait()
			if posts != wantPosts || flushes != 0 {
				t.Fatalf("before a capped deadline: %d posts, %d compositor calls; want %d posts and no compositor work", posts, flushes, wantPosts)
			}
			time.Sleep(time.Millisecond)
			take(true)
		}

		start(1, 2)
		take(true)
		waitForNext(500 * time.Millisecond)
		waitForNext(500 * time.Millisecond)
		start(2, 4)
		waitForNext(250 * time.Millisecond)

		// The capped timer is waiting, but uncapped work wants the very
		// next composition, not the next slow deadline.
		time.Sleep(25 * time.Millisecond)
		start(3, 0)
		synctest.Wait()
		time.Sleep(frameInterval)
		take(false)
		synctest.Wait()
		time.Sleep(frameInterval)
		take(false)
	})
}

func TestFrameClockParksAndCloses(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var flushes, posts int
		c := newFrameClock(func() bool {
			flushes++
			return true
		}, func() bool {
			posts++
			return true
		})
		closed := false
		defer func() {
			if !closed {
				c.close()
			}
		}()
		idle := func(wantFlushes, wantPosts int) {
			t.Helper()
			time.Sleep(time.Second)
			synctest.Wait()
			if flushes != wantFlushes || posts != wantPosts {
				t.Fatalf("compositor calls and ticks = %d, %d; want %d, %d", flushes, posts, wantFlushes, wantPosts)
			}
		}
		idle(0, 0)
		c.setPace(frameDisplay)
		synctest.Wait()
		// A busy window already has one tick queued. Do not post another.
		idle(1, 1)
		c.setPace(frameStopped)
		if _, ok := c.take(time.Now()); !ok {
			t.Fatal("stopping lost the already posted tick")
		}
		idle(1, 1)

		c.setPace(500 * time.Millisecond)
		synctest.Wait()
		if _, ok := c.take(time.Now()); !ok {
			t.Fatal("new work did not wake the parked clock")
		}
		synctest.Wait()
		c.close()
		closed = true
		idle(1, 2)
	})
}
