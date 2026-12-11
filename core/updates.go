package core

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// UpdateCheck is what the platform's updater answers CheckForUpdates
// with.
type UpdateCheck struct {
	// Shown says the platform's own updater showed what it found in its
	// windows, as Sparkle on macOS and WinSparkle on Windows do: they
	// offer the newer version, install it and restart the app. Version metadata arrives separately through updater.Status; capability is still set.
	Shown bool
	// Restart is updater's signal that the platform has an update ready to apply by restarting. Version may be empty when the platform hides it.
	Restart bool
	// Managed and Store are updater.CapabilityOf's synchronous capability.
	Managed UpdaterManaged
	Store   string
	// App and Current are the app's name and running version.
	App, Current string
	// Version is the newer version found, "" when Current is the newest or Restart is true and the platform exposes no version label, and URL the page that gets it: the App Store's on iOS, the release's elsewhere.
	Version, URL string
	// Notes are Version's release notes as plain text, "" when its feed has none.
	Notes string
	// Download is the signed package for Version, when this target can
	// install it itself. Signature and SHA256 authenticate its bytes; Key is
	// the public Ed25519 key from the app's update configuration.
	Download, Signature, SHA256, Key string
	Size                             int64
	// Err says why the updater could not check.
	Err error
}

// UpdateDownloadProgress reports bytes received by DownloadUpdate.
type UpdateDownloadProgress struct{ Loaded, Total int64 }

// UpdatePhase is what an in-app update is doing on Linux and Android
// (package updater).
type UpdatePhase uint8

const (
	// UpdateIdle says no update is downloading or installing.
	UpdateIdle UpdatePhase = iota
	// UpdateDownloading says an update package is streaming to disk.
	UpdateDownloading
	// UpdateInstalling says the verified package has been handed to the
	// platform installer.
	UpdateInstalling
)

// UpdateActive reports whether an in-app update download or install is
// currently running for this app (package updater), without subscribing.
func (cx *Scope) UpdateActive() bool {
	return cx.rt.updateActive.Load()
}

// setUpdaterProgress records an in-app update's phase and bytes in the updater's tracked state (UpdaterStatus), keeping what the platform reported.
func (cx *Scope) setUpdaterProgress(phase UpdatePhase, loaded, total int64) {
	state := cx.rt.updater.GetUntracked()
	state.Phase, state.Loaded, state.Total = phase, loaded, total
	cx.rt.updater.Set(state)
}

// DownloadUpdate stages an update through the platform's HTTP client.
func DownloadUpdate(ctx context.Context, update UpdateCheck, dir string, progress func(UpdateDownloadProgress)) (string, error) {
	if driver.UpdateDownload == nil {
		return "", errors.New("core: update download is unavailable")
	}
	d := driver.Update{App: update.App, Current: update.Current, Version: update.Version, URL: update.URL, Notes: update.Notes,
		Download: update.Download, Signature: update.Signature, SHA256: update.SHA256, Key: update.Key, Size: update.Size}
	path, err := driver.UpdateDownload(ctx, d, dir, func(p driver.UpdateDownloadProgress) {
		if progress != nil {
			progress(UpdateDownloadProgress(p))
		}
	})
	return path, err
}

// InstallUpdate is the core's part of updater.Install. It hands a verified
// package to the platform's installer and reports completion or handoff.
func InstallUpdate(cx *Scope, path string, done func(error)) {
	cx.installPackage(SharedFile{Path: path}, func(installed bool, err error) {
		if err == nil && !installed {
			err = errors.New("core: update installer did not start")
		}
		if done != nil {
			done(err)
		}
	})
}

// updateDownloadStallTimeout cancels InstallUpdateInBackground's download
// when no bytes arrive for this duration. A slow download that keeps making
// progress is never cancelled. Tests may override it.
var (
	updateDownloadStallMu      sync.RWMutex
	updateDownloadStallTimeout = 60 * time.Second
)

func getUpdateDownloadStallTimeout() time.Duration {
	updateDownloadStallMu.RLock()
	d := updateDownloadStallTimeout
	updateDownloadStallMu.RUnlock()
	if d <= 0 {
		return 60 * time.Second
	}
	return d
}

// InstallUpdateInBackground is the core's part of the Update action of package updater's alert on Linux and Android: off the graph's goroutine it streams and verifies update's package into dir (DownloadUpdate), cancelling only if no bytes arrive for updateDownloadStallTimeout, reporting download progress to UpdaterStatus and SetTaskProgress, then hands it to the platform's installer (InstallUpdate). The work belongs to the app's root scope rather than cx, so it finishes though the scope that offered the update is disposed meanwhile; done runs on the graph's goroutine under the root scope, which it is given, with the package's path and what failed, nil once Linux's installer finished or Android's installer started.
func InstallUpdateInBackground(cx *Scope, update UpdateCheck, dir string, done func(app *Scope, path string, err error)) {
	app := cx.rt.root
	app.rt.updateActive.Store(true)
	initialTotal := max(update.Size, 0)
	app.setUpdaterProgress(UpdateDownloading, 0, initialTotal)
	app.SetTaskProgress(TaskProgress{State: TaskProgressIndeterminate})
	stallTimeout := getUpdateDownloadStallTimeout()

	go func() {
		ctx, cancel := context.WithCancelCause(context.Background())
		var (
			mu         sync.Mutex
			latest     UpdateDownloadProgress
			lastLoaded int64
			posted     bool
			finished   bool
			stalled    bool
		)
		timer := time.AfterFunc(stallTimeout, func() {
			mu.Lock()
			if finished {
				mu.Unlock()
				return
			}
			stalled = true
			mu.Unlock()
			cancel(fmt.Errorf("core: update download stalled for %s", stallTimeout))
		})
		onProgress := func(p UpdateDownloadProgress) {
			mu.Lock()
			if finished || stalled {
				mu.Unlock()
				return
			}
			if p.Loaded > 0 && p.Loaded != lastLoaded {
				lastLoaded = p.Loaded
				timer.Reset(stallTimeout)
			}
			latest = p
			if posted {
				mu.Unlock()
				return
			}
			posted = true
			mu.Unlock()
			app.Post(func() {
				mu.Lock()
				doneNow := finished
				cur := latest
				posted = false
				mu.Unlock()
				if doneNow {
					return
				}
				loaded := max(cur.Loaded, 0)
				total := cur.Total
				if total <= 0 {
					total = initialTotal
				}
				app.setUpdaterProgress(UpdateDownloading, loaded, max(total, 0))
				if state := app.rt.updater.GetUntracked(); state.Total > 0 {
					app.SetTaskProgress(TaskProgress{State: TaskProgressNormal, Value: state.Fraction()})
				} else {
					app.SetTaskProgress(TaskProgress{State: TaskProgressIndeterminate})
				}
			})
		}

		path, err := DownloadUpdate(ctx, update, dir, onProgress)
		timer.Stop()

		mu.Lock()
		finished = true
		didStall := stalled
		cur := latest
		mu.Unlock()

		if err != nil && didStall {
			if cause := context.Cause(ctx); cause != nil {
				err = cause
			}
		}
		cancel(nil)

		app.Post(func() {
			if err != nil {
				app.rt.updateActive.Store(false)
				app.setUpdaterProgress(UpdateIdle, 0, 0)
				app.SetTaskProgress(TaskProgress{State: TaskProgressNone})
				done(app, path, err)
				return
			}
			total := max(cur.Total, initialTotal)
			loaded := max(cur.Loaded, total)
			app.setUpdaterProgress(UpdateInstalling, loaded, total)
			app.SetTaskProgress(TaskProgress{State: TaskProgressIndeterminate})
			InstallUpdate(app, path, func(err error) {
				app.rt.updateActive.Store(false)
				app.setUpdaterProgress(UpdateIdle, 0, 0)
				app.SetTaskProgress(TaskProgress{State: TaskProgressNone})
				done(app, path, err)
			})
		})
	}()
}

// UpdateRequest is what CheckForUpdates asks the platform's updater: Background checks quietly and applies the appcast's phased rollouts to the installation RolloutID identifies; Channel is the release channel the user opted into, "" for the default stream only. Sparkle and WinSparkle keep their own channel and rollout group, so only Background reaches them.
type UpdateRequest struct {
	Background bool
	Channel    string
	RolloutID  uint32
}

// CheckForUpdates is the core's part of updater.Check and updater.CheckInBackground, which apps use: it asks the platform's updater for a newer version of the app as r says, and done hears its answer. A platform with no updater, such as the web, never answers.
func (cx *Scope) CheckForUpdates(r UpdateRequest, done func(UpdateCheck)) {
	t := cx.tree()
	if t == nil {
		return
	}
	item := driver.MountItem{Kind: driver.ItemCheckForUpdates, On: r.Background,
		Payload: &driver.UpdateRequest{Channel: r.Channel, Phased: r.Background, RolloutID: r.RolloutID}}
	t.request(cx, item, func(ev driver.Event) {
		c := UpdateCheck{Shown: ev.Finished}
		if u, ok := ev.Data.(*driver.Update); ok && u != nil {
			c.Restart = u.Restart
			c.Managed, c.Store = UpdaterManaged(u.Managed), u.Store
			c.App, c.Current, c.Version, c.URL, c.Notes = u.App, u.Current, u.Version, u.URL, u.Notes
			c.Download, c.Signature, c.SHA256, c.Key, c.Size = u.Download, u.Signature, u.SHA256, u.Key, u.Size
			if u.Err != "" {
				c.Err = errors.New(u.Err)
			}
		}
		done(c)
	})
}
