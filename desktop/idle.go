package desktop

import (
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// IdleTime calls done once with the time since the user's last input in any app, a key press or a pointer move or click, so an app can tell whether the user is at the computer, where core.Env.Lifecycle only says whether the app is in use. A chat client shows a banner while the user is there and sends a notification to their phone once they have been away. Call it again for another sample.
//
// It reads CGEventSourceSecondsSinceLastEventType on macOS and GetLastInputInfo on Windows. Linux asks GNOME's Mutter IdleMonitor, else the X server's XScreenSaver extension under X11, else org.freedesktop.ScreenSaver's GetSessionIdleTime, which KDE Plasma serves. available is false where CanReadIdleTime is: other Wayland compositors, phones, the web and mini programs, and code whose Access refuses core.AccessIdleTime. It never makes a value up. Tests set it with nsgotest.App.SetIdleTime.
func IdleTime(cx *core.Scope, done func(idle time.Duration, available bool)) { cx.IdleTime(done) }

// CanReadIdleTime reports whether IdleTime answers, tracked, as IdleTime describes.
func CanReadIdleTime(cx *core.Scope) bool { return cx.CanReadIdleTime() }

// idlePoll is how often WatchIdle samples while the user is away, and at least how long it waits while they are present.
const idlePoll = time.Second

// idleRetry is how long WatchIdle waits to sample again where IdleTime gave no answer.
const idleRetry = time.Minute

// WatchIdle calls changed(true) once the user has made no input in any app for threshold, and changed(false) as soon as they make one, once per crossing. It starts from the user being present, so a user already away at the first sample reports true then. It samples IdleTime on a timer: while the user is present when the threshold can next be reached, and while they are away every second, so it notices their return within a second. Where IdleTime gives no answer it never calls changed. stop, which may be called on any goroutine, or the current owner's disposal ends it.
//
//	desktop.WatchIdle(cx, 5*time.Minute, func(idle bool) { away.Set(idle) })
func WatchIdle(cx *core.Scope, threshold time.Duration, changed func(idle bool)) (stop func()) {
	var (
		mu        sync.Mutex
		stopped   bool
		stopTimer func() bool
		idle      bool
		sample    func()
	)
	sample = func() {
		cx.IdleTime(func(d time.Duration, available bool) {
			mu.Lock()
			ended := stopped
			mu.Unlock()
			if ended {
				return
			}
			next := idleRetry
			if available {
				if now := d >= threshold; now != idle {
					idle = now
					changed(idle)
				}
				next = idlePoll
				if !idle {
					next = max(threshold-d, idlePoll)
				}
			}
			mu.Lock()
			defer mu.Unlock()
			if !stopped {
				stopTimer = cx.AfterFunc(next, sample)
			}
		})
	}
	sample()
	return func() {
		mu.Lock()
		defer mu.Unlock()
		stopped = true
		if stopTimer != nil {
			stopTimer()
		}
	}
}
