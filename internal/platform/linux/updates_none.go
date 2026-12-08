//go:build linux && !android && !nsgo_steam && nsgo_noupdates

package linux

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

func configureUpdates(c updates.Config) updates.Config { return c }

func (w *window) checkForUpdates(id uint32, _ driver.UpdateRequest) {
	c := updateConfig
	state := c.State(false)
	u := driver.Update{App: c.App, Current: c.Version, Managed: state.Managed, Store: state.Store}
	w.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
}

func (w *window) installPackage(id uint32, _ string) {
	w.engine.Dispatch(driver.NoPackageInstaller(id))
}
