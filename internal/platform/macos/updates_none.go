//go:build darwin && !ios && !nsgo_steam && nsgo_noupdates

package macos

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

const sparkleEnabled = false

var sparkleConfig updates.Config

func startSparkle(c updates.Config) { sparkleConfig = c }

func sparkleStatus() driver.UpdaterState { return sparkleConfig.State(false) }

func (*surface) setUpdatePreference(*driver.UpdatePreference) {}

func (s *surface) checkForUpdates(_ bool, id uint32) {
	c := sparkleConfig
	state := c.State(false)
	u := driver.Update{App: c.App, Current: c.Version, Managed: state.Managed, Store: state.Store}
	s.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
}
