package web

import (
	"strings"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// classifyFullscreenError maps a browser Fullscreen API error name and message to a driver screen error kind.
func classifyFullscreenError(name, msg string) int {
	switch name {
	case "NotSupportedError":
		return driver.ScreenErrorUnsupported
	case "NotAllowedError", "SecurityError", "TypeError":
		return driver.ScreenErrorNotAllowed
	case "AbortError":
		return driver.ScreenErrorFailed
	}
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "not supported") || strings.Contains(lower, "unsupported") || strings.Contains(lower, "unavailable") {
		return driver.ScreenErrorUnsupported
	}
	if strings.Contains(lower, "permission") || strings.Contains(lower, "gesture") || strings.Contains(lower, "activation") || strings.Contains(lower, "not allowed") || strings.Contains(lower, "refused") {
		return driver.ScreenErrorNotAllowed
	}
	return driver.ScreenErrorFailed
}

// classifyOrientationError maps a browser Screen Orientation API error name and message to a driver screen error kind.
func classifyOrientationError(name, msg string) int {
	switch name {
	case "NotSupportedError":
		return driver.ScreenErrorUnsupported
	case "NotAllowedError", "SecurityError", "TypeError":
		return driver.ScreenErrorNotAllowed
	case "AbortError":
		return driver.ScreenErrorFailed
	}
	lower := strings.ToLower(msg)
	if strings.Contains(lower, "not supported") || strings.Contains(lower, "unsupported") || strings.Contains(lower, "unavailable") {
		return driver.ScreenErrorUnsupported
	}
	if strings.Contains(lower, "not allowed") || strings.Contains(lower, "permission") || strings.Contains(lower, "security") || strings.Contains(lower, "full screen") || strings.Contains(lower, "fullscreen") || strings.Contains(lower, "refused") {
		return driver.ScreenErrorNotAllowed
	}
	return driver.ScreenErrorFailed
}
