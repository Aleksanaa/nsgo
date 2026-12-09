//go:build darwin

package backend

import (
	"github.com/nsgo-dev/nsgo/internal/dev"
	"github.com/nsgo-dev/nsgo/internal/logging"
	"github.com/nsgo-dev/nsgo/internal/platform/applelog"
)

// A variable initializer runs before flags.go's init, so malformed launch flags reach Console too, before main or a view starts.
var installed = applelog.Install(dev.Build)

// The sink keeps each level in Emit's hands: errors land as error entries in the unified log, other levels as default ones. Before this runs, a diagnostic still reaches the log through the standard logger's writer, at the default level.
var _ = installLoggingSink(installed)

func installLoggingSink(ok bool) bool {
	if ok {
		logging.SetSink(func(level logging.Level, message string) {
			applelog.Emit(message, level >= logging.Error)
		})
	}
	return ok
}
