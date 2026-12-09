package windows

import (
	"math"
	"sync/atomic"
	"time"
)

const (
	frameStopped time.Duration = 0
	frameDisplay time.Duration = -1
	// frameInterval is a frame's length where the compositor gives none.
	frameInterval = 16 * time.Millisecond
	// minTick keeps an immediately returning compositor from spinning.
	minTick = 3 * time.Millisecond
)

func animationFramePace(rate, refreshRate float64) time.Duration {
	if !(rate > 0 && rate < refreshRate) {
		return frameDisplay
	}
	period := float64(time.Second) / rate
	if period >= math.MaxInt64 {
		return math.MaxInt64
	}
	return time.Duration(period)
}

// frameTick carries the composition's end for a display tick. Its time
// is zero for timer ticks or when DwmFlush fails; only display ticks can
// serve the app's requests for a display frame.
type frameTick struct {
	composed time.Time
	paced    bool
}

// frameClock waits on DwmFlush at full rate, on a timer for capped
// animations, and on neither while idle. The window takes one posted
// tick before the clock prepares another.
type frameClock struct {
	pace atomic.Int64
	wake chan struct{}
	done chan struct{}
	next chan frameTick
	took chan time.Time
}

func newFrameClock(flush, post func() bool) *frameClock {
	c := &frameClock{
		wake: make(chan struct{}, 1), done: make(chan struct{}),
		next: make(chan frameTick, 1), took: make(chan time.Time, 1),
	}
	go c.run(flush, post)
	return c
}

func (c *frameClock) setPace(pace time.Duration) {
	if c.pace.Swap(int64(pace)) != int64(pace) {
		select {
		case c.wake <- struct{}{}:
		default:
		}
	}
}

func (c *frameClock) take(now time.Time) (frameTick, bool) {
	select {
	case tick := <-c.next:
		c.took <- now
		return tick, true
	default:
		return frameTick{}, false
	}
}

func (c *frameClock) close() { close(c.done) }

func (c *frameClock) run(flush, post func() bool) {
	var last time.Time
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		// Forget any notification already reflected in the pace below.
		select {
		case <-c.wake:
		default:
		}
		select {
		case <-c.done:
			return
		default:
		}
		pace := time.Duration(c.pace.Load())
		if pace == frameStopped {
			select {
			case <-c.wake:
				continue
			case <-c.done:
				return
			}
		}
		tick := frameTick{paced: pace > 0}
		var delay time.Duration
		if tick.paced {
			delay = time.Until(last.Add(pace))
		} else if flush() {
			tick.composed = time.Now()
			delay = minTick - tick.composed.Sub(last)
		} else {
			// A session without a desktop still needs to run its frames.
			delay = frameInterval
		}
		if delay > 0 {
			if timer == nil {
				timer = time.NewTimer(delay)
			} else {
				timer.Reset(delay)
			}
			select {
			case <-c.wake:
				timer.Stop()
				continue
			case <-c.done:
				return
			case <-timer.C:
			}
		}
		if c.pace.Load() != int64(pace) {
			continue
		}
		select {
		case <-c.done:
			return
		default:
		}
		c.next <- tick
		if !post() {
			<-c.next
			last = time.Now()
			continue
		}
		select {
		case last = <-c.took:
		case <-c.done:
			return
		}
	}
}
