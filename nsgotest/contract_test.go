package nsgotest

import (
	"testing"

	"github.com/nsgo-dev/nsgo/core"
)

// TestBackendContract executes the shared cross-backend contract suite against
// the headless test host in both default (phone) and desktop environments so
// keyboard traversal, keymap consumption, touch cancellation, clipping, focus
// clearing, accessibility parity, and deterministic fallbacks are all verified.
func TestBackendContract(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		RunBackendContract(t)
	})
	t.Run("desktop", func(t *testing.T) {
		RunBackendContract(t, Environment(core.Environment{
			OS:               core.OSMacOS,
			Idiom:            core.IdiomDesktop,
			HardwareKeyboard: true,
		}))
	})
}
