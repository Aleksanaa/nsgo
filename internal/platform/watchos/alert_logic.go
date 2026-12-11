package watchos

import "github.com/nsgo-dev/nsgo/internal/driver"

// watchAlerts tracks pending watchOS alerts keyed by AlertConfig.ID until
// Host.swift (or testSurface.Answer) answers each one exactly once.
type watchAlerts struct {
	pending map[uint32][]driver.AlertAction
}

func (a *watchAlerts) show(w *writer, cfg *driver.AlertConfig) {
	if a.pending == nil {
		a.pending = map[uint32][]driver.AlertAction{}
	}
	a.pending[cfg.ID] = cfg.Actions
	if w != nil {
		w.alert(cfg)
	}
}

func (a *watchAlerts) actions(id uint32) ([]driver.AlertAction, bool) {
	acts, ok := a.pending[id]
	return acts, ok
}

func (a *watchAlerts) answer(id uint32, index int32, dispatch func(driver.Event)) bool {
	if _, ok := a.pending[id]; !ok {
		return false
	}
	delete(a.pending, id)
	if dispatch != nil {
		dispatch(driver.Event{Kind: driver.EventAlert, Count: id, Index: int(index)})
	}
	return true
}
