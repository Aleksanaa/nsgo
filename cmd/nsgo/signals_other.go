//go:build !unix

package main

import (
	"os"
	"syscall"
)

// shutdownSignals are the signals that cancel the command context.
var shutdownSignals = []os.Signal{os.Interrupt, syscall.SIGTERM}
