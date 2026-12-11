//go:build linux && !android

package linux

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/engine"
)

// TestSkipSingleInstanceForDevBuilds verifies that dev builds (SkipSingleInstance: true)
// neither claim the single-instance lock nor hand off to a running release or dev instance,
// while release builds keep single-instance handoff unchanged (#3991).
func TestSkipSingleInstanceForDevBuilds(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", privateTempDir(t))
	const id = "dev.nsgo.skip-instance-test"

	// Two overlapping dev builds with the same ID both proceed without claiming the lock.
	dev1, already1 := claimRunInstance(Options{ID: id, SkipSingleInstance: true}, engine.Launch{})
	if already1 || dev1 != nil {
		dev1.Close()
		t.Fatalf("first dev build claim = (%v, %v), want (nil, false)", dev1, already1)
	}
	dev2, already2 := claimRunInstance(Options{ID: id, SkipSingleInstance: true}, engine.Launch{})
	if already2 || dev2 != nil {
		dev2.Close()
		t.Fatalf("second dev build claim = (%v, %v), want (nil, false)", dev2, already2)
	}

	// A release build can still become the owner even after dev builds ran.
	release, already := claimRunInstance(Options{ID: id}, engine.Launch{})
	if already || release == nil {
		t.Fatalf("release claim = (%v, %v), want owner", release, already)
	}
	defer release.Close()

	got := make(chan engine.Launch, 1)
	release.SetDelivery(func(l engine.Launch) { got <- l })

	// A dev build started while the release copy runs opens independently without handing off.
	devWhileRelease, already := claimRunInstance(Options{ID: id, SkipSingleInstance: true}, engine.Launch{Files: []string{"/tmp/dev.txt"}})
	if already || devWhileRelease != nil {
		devWhileRelease.Close()
		t.Fatalf("dev claim alongside release = (%v, %v), want (nil, false)", devWhileRelease, already)
	}

	// A second release build still hands off to the running release copy.
	secondRelease, already := claimRunInstance(Options{ID: id}, engine.Launch{Files: []string{"/tmp/release.txt"}})
	if !already || secondRelease != nil {
		secondRelease.Close()
		t.Fatalf("second release claim = (%v, %v), want handoff", secondRelease, already)
	}
	select {
	case l := <-got:
		if len(l.Files) != 1 || l.Files[0] != "/tmp/release.txt" {
			t.Fatalf("release received %+v, want only /tmp/release.txt", l)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for release handoff")
	}
}
