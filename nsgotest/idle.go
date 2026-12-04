package nsgotest

import (
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// SetIdleTime has the headless platform report desktop.CanReadIdleTime and answer desktop.IdleTime as though the user's last input in any app came d before now, then settles, so a test runs an app's path for a user at the computer (0) or away. The idle time grows as the clock advances, so Advance drives desktop.WatchIdle across its threshold; the test's own steps do not count as input. Until it is called, IdleTime answers unavailable. On a target the platform's own idle time answers.
func (a *App) SetIdleTime(d time.Duration) {
	a.t.Helper()
	if a.owner != nil {
		a.owner.SetIdleTime(d)
		return
	}
	a.lastInput = a.Clock.Now().Add(-d)
	a.idleTimeSet = true
	var env driver.Environment
	if a.env != nil {
		env = *a.env
	}
	env.CanReadIdleTime = true
	a.SetEnvironment(env)
}

// idleTime is the headless platform's answer to ItemIdleTime.
func (a *App) idleTime() (time.Duration, bool) {
	if a.owner != nil {
		a = a.owner
	}
	if !a.idleTimeSet {
		return 0, false
	}
	return max(a.Clock.Now().Sub(a.lastInput), 0), true
}
