//go:build !nsgo_release || nsgodev || nsgoautomation || nsgotest

package gpu

import "github.com/nsgo-dev/nsgo/internal/logging"

const logUnhandledRefusals = true

func logRefusal(message string) {
	logging.Warnf("gpu: %s", message)
}
