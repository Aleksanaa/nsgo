//go:build ios && nsgotest

package watchos_test

import (
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/platform/watchos"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

// TestWatchOSInputMaxLengthClips verifies that over-long text reported by
// Host.swift is clipped to MaxLength on a UTF-16 character boundary instead of
// dropped whole, and that submit reports the clipped text.
func TestWatchOSInputMaxLengthClips(t *testing.T) {
	var (
		mu        sync.Mutex
		changes   []string
		submitted string
	)
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		return core.Input{
			TestID:    "note",
			MaxLength: 10,
			Style:     core.Style{Height: core.Pt(36)},
			OnChange: func(s string) {
				mu.Lock()
				changes = append(changes, s)
				mu.Unlock()
			},
			OnSubmit: func(s string) {
				mu.Lock()
				submitted = s
				mu.Unlock()
			},
		}
	})
	app.WaitFor("id:note", 5*time.Second)

	if !watchos.SendTextForTest("note", "hello", false) {
		t.Fatal("note field not found")
	}
	app.Settle()
	if !watchos.SendTextForTest("note", "hello world again", false) {
		t.Fatal("note field not found")
	}
	app.Settle()
	if !watchos.SendTextForTest("note", "hello world again", true) {
		t.Fatal("note field not found")
	}
	app.Settle()

	mu.Lock()
	defer mu.Unlock()
	if len(changes) != 2 || changes[0] != "hello" || changes[1] != "hello worl" {
		t.Fatalf("changes = %q, want [hello, hello worl]", changes)
	}
	if submitted != "hello worl" {
		t.Fatalf("submitted = %q, want %q", submitted, "hello worl")
	}
}
