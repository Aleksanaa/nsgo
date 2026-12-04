package main

// browserProcess owns a single disposable browser and its helpers. terminate
// requests a stop when CDP is unavailable; kill forces it. Both may run while
// wait is reaping the browser and releasing its resources.
type browserProcess struct {
	wait      func() error
	terminate func()
	kill      func()
}
