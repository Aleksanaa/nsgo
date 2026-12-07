//go:build nsgo_release && !nsgodev && !nsgoautomation && !nsgotest

package devtools

// Enabled is always false in release builds so Go's compiler eliminates DevTools recording.
const Enabled = false

// Available is false in release builds so Go's compiler eliminates DevTools recording and surface registration.
const Available = false
