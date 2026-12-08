package core

import "github.com/nsgo-dev/nsgo/internal/driver"

// OnBatteryChange calls fn on the graph's goroutine only when the battery
// changes, until the scope is disposed.
func (cx *Scope) OnBatteryChange(fn func(Battery)) {
	env := cx.Env()
	env.resolve(driver.EnvLazyBattery)
	battery := env.battery
	last := battery.GetUntracked()
	cx.Effect(func() {
		if next := battery.Get(); next != last {
			last = next
			cx.Untrack(func() { fn(next) })
		}
	})
}
