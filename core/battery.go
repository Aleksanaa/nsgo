package core

// OnBatteryChange calls fn on the graph's goroutine only when the battery
// changes, until the scope is disposed.
func (cx *Scope) OnBatteryChange(fn func(Battery)) {
	battery := cx.Env().battery
	last := battery.GetUntracked()
	cx.Effect(func() {
		if next := battery.Get(); next != last {
			last = next
			cx.Untrack(func() { fn(next) })
		}
	})
}
