//go:build windows

package windows

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/engine"
)

// TestSkipSingleInstanceForDevBuilds verifies that dev builds (SkipSingleInstance: true)
// neither claim the single-instance lock nor hand off to a running release or dev instance,
// while release builds keep single-instance handoff unchanged (#3991).
func TestSkipSingleInstanceForDevBuilds(t *testing.T) {
	id := "dev.nsgo.skip-instance-test-" + t.TempDir()

	// Two overlapping dev builds with the same ID both proceed without claiming the lock.
	dev1, already1 := claimRunInstance(Options{ID: id, SkipSingleInstance: true}, launch{})
	if already1 || dev1 != nil {
		dev1.close()
		t.Fatalf("first dev build claim = (%v, %v), want (nil, false)", dev1, already1)
	}
	dev2, already2 := claimRunInstance(Options{ID: id, SkipSingleInstance: true}, launch{})
	if already2 || dev2 != nil {
		dev2.close()
		t.Fatalf("second dev build claim = (%v, %v), want (nil, false)", dev2, already2)
	}

	// A release build can still become the owner even after dev builds ran.
	release, already := claimRunInstance(Options{ID: id}, launch{})
	if already || release == nil {
		t.Fatalf("release claim = (%v, %v), want owner", release, already)
	}
	defer release.close()

	got := make(chan launch, 1)
	release.setDelivery(func(l launch) { got <- l })

	// A dev build started while the release copy runs opens independently without handing off.
	devWhileRelease, already := claimRunInstance(Options{ID: id, SkipSingleInstance: true}, launch{Launch: engine.Launch{Files: []string{`C:\dev.txt`}}})
	if already || devWhileRelease != nil {
		devWhileRelease.close()
		t.Fatalf("dev claim alongside release = (%v, %v), want (nil, false)", devWhileRelease, already)
	}

	// A second release build still hands off to the running release copy.
	secondRelease, already := claimRunInstance(Options{ID: id}, launch{Launch: engine.Launch{Files: []string{`C:\release.txt`}}})
	if !already || secondRelease != nil {
		secondRelease.close()
		t.Fatalf("second release claim = (%v, %v), want handoff", secondRelease, already)
	}
	select {
	case l := <-got:
		if len(l.Files) != 1 || l.Files[0] != `C:\release.txt` {
			t.Fatalf("release received %+v, want only C:\\release.txt", l)
		}
	case <-time.After(deliveryWait):
		t.Fatal("timed out waiting for release handoff")
	}
}
