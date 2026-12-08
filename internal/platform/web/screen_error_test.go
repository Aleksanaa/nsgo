package web

import (
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestClassifyScreenErrors(t *testing.T) {
	fsCases := []struct {
		name, msg string
		want      int
	}{
		{"NotAllowedError", "request denied", driver.ScreenErrorNotAllowed},
		{"SecurityError", "blocked", driver.ScreenErrorNotAllowed},
		{"TypeError", "Permissions check failed", driver.ScreenErrorNotAllowed},
		{"TypeError", "API can only be initiated by a user gesture.", driver.ScreenErrorNotAllowed},
		{"NotSupportedError", "fullscreen not supported", driver.ScreenErrorUnsupported},
		{"AbortError", "aborted", driver.ScreenErrorFailed},
		{"", "fullscreen is unavailable in this browser", driver.ScreenErrorUnsupported},
		{"", "permissions policy denied fullscreen", driver.ScreenErrorNotAllowed},
		{"", "unexpected error", driver.ScreenErrorFailed},
	}
	for _, tc := range fsCases {
		if got := classifyFullscreenError(tc.name, tc.msg); got != tc.want {
			t.Errorf("classifyFullscreenError(%q, %q) = %d, want %d", tc.name, tc.msg, got, tc.want)
		}
	}

	oriCases := []struct {
		name, msg string
		want      int
	}{
		{"NotSupportedError", "screen.orientation.lock() is not available on this device.", driver.ScreenErrorUnsupported},
		{"SecurityError", "The document must be fullscreen to lock orientation.", driver.ScreenErrorNotAllowed},
		{"NotAllowedError", "denied", driver.ScreenErrorNotAllowed},
		{"AbortError", "superseded", driver.ScreenErrorFailed},
		{"", "operation not supported", driver.ScreenErrorUnsupported},
		{"", "fullscreen required", driver.ScreenErrorNotAllowed},
		{"", "unknown failure", driver.ScreenErrorFailed},
	}
	for _, tc := range oriCases {
		if got := classifyOrientationError(tc.name, tc.msg); got != tc.want {
			t.Errorf("classifyOrientationError(%q, %q) = %d, want %d", tc.name, tc.msg, got, tc.want)
		}
	}
}
