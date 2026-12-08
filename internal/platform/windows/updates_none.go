//go:build windows && !nsgo_steam && nsgo_noupdates

package windows

import (
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/updates"
)

var winUpdateConfig updates.Config

func startWinSparkle(updates.Config, *window, func() string) {}
func stopWinSparkle()                                        {}
func answerUpdateQuit(*window, *driver.MountItem) bool       { return false }
func prepareWinSparkle(c updates.Config, _ uintptr)          { winUpdateConfig = c }
func winSparkleStatus() driver.UpdaterState                  { return winUpdateConfig.State(false) }
func (*window) setUpdatePreference(*driver.UpdatePreference) {}

func (w *window) checkForUpdates(_ bool, id uint32) {
	c := winUpdateConfig
	state := c.State(false)
	u := driver.Update{App: c.App, Current: c.Version, Managed: state.Managed, Store: state.Store}
	w.engine.Dispatch(driver.Event{Kind: driver.EventUpdate, Count: id, Data: &u})
}
