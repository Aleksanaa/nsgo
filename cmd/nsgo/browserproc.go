package main

import "os"

// watchedProcess owns a supervised child process group. terminate requests a
// graceful stop; kill forces it. Both may run while wait is reaping the child
// and releasing its resources.
type watchedProcess struct {
	wait      func() error
	terminate func()
	kill      func()
}

// browserProcess owns a single disposable browser and its helpers.
type browserProcess = watchedProcess

// browserPipes holds the child ends of the CDP pipes passed to the browser:
// in is what the browser reads commands from, out is what it writes to.
// parent lists the parent ends that must not be inherited by the child.
type browserPipes struct {
	in     *os.File
	out    *os.File
	parent []*os.File
}

// The private first arguments that re-execute nsgo or its test binary as a watchdog. Only darwin, linux and windows start watchdogs, but tests on every target recognize the arguments.
const (
	browserWatchdogCommand = "--nsgo-browser-watchdog"
	serviceWatchdogCommand = "--nsgo-service-watchdog"
	testWatchdogCommand    = "--nsgo-test-watchdog"
)

type watchdogKind uint8

const (
	watchdogBrowser watchdogKind = iota
	watchdogService
	watchdogTest
)
