//go:build ios

package ios

import "testing"

// releaseKeys stops a held key's repeat even without an engine to report
// the ups to, so the timer does not outlive the app's active state.
func TestReleaseKeysStopsAHeldKeysRepeat(t *testing.T) {
	repeat := make(chan struct{})
	s := &surface{held: 7, heldStop: repeat}
	s.releaseKeys()
	select {
	case <-repeat:
	default:
		t.Fatal("releaseKeys left the repeat timer running")
	}
	if s.heldStop != nil || s.held != 0 {
		t.Fatalf("releaseKeys kept the repeat state: held %d, stop %v", s.held, s.heldStop)
	}
}
