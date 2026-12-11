package core

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestUpdaterStateReportsAreTrackedAcrossScopes(t *testing.T) {
	root := NewRoot(RootOptions{Updater: UpdaterState{Managed: UpdaterSelf}})
	defer root.Dispose()
	tree := NewTree(root, ApproxTextEngine{})
	child := root.Child()
	var got UpdaterState
	child.Effect(func() { got = UpdaterStatus(child) })
	state := driver.UpdaterState{Managed: driver.UpdateManagedSelf, AutomaticChecks: true, Available: "2", Notes: "notes", LastCheck: time.Unix(123, 0)}
	tree.Dispatch(driver.Event{Kind: driver.EventUpdate, Data: &state})
	if got.Available != "2" || got.Notes != "notes" || !got.AutomaticChecks || got.LastCheck.Unix() != 123 {
		t.Fatalf("state=%+v", got)
	}
	child.Dispose()
	if UpdaterStatus(root).Available != "2" {
		t.Fatal("disposing reader discarded application state")
	}
}

func TestClearUpdaterAvailablePreservesProgressAndNotifiesSubscribers(t *testing.T) {
	root := NewRoot(RootOptions{Updater: UpdaterState{
		Managed:   UpdaterSelf,
		Available: "2.0-beta1",
		Notes:     "Beta release notes",
		Phase:     UpdateDownloading,
		Loaded:    50,
		Total:     100,
	}})
	defer root.Dispose()
	var got UpdaterState
	runs := 0
	root.Effect(func() {
		runs++
		got = UpdaterStatus(root)
	})
	ClearUpdaterAvailable(root)
	if got.Available != "" || got.Notes != "" {
		t.Fatalf("ClearUpdaterAvailable left Available=%q Notes=%q", got.Available, got.Notes)
	}
	if got.Phase != UpdateDownloading || got.Loaded != 50 || got.Total != 100 {
		t.Fatalf("ClearUpdaterAvailable clobbered progress: %+v", got)
	}
	if runs != 2 {
		t.Fatalf("effect ran %d times, want 2", runs)
	}
	// Calling again when already empty is a no-op and does not trigger extra redraws.
	ClearUpdaterAvailable(root)
	if runs != 2 {
		t.Fatalf("second ClearUpdaterAvailable ran effect (%d times)", runs)
	}
}
