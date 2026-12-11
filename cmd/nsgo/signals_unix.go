//go:build unix

package main

import (
	"os"
	"syscall"
)

// shutdownSignals are the signals that cancel the command context so deferred
// stops (such as dev.services and test process groups) run before exit.
var shutdownSignals = []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP, syscall.SIGQUIT}
