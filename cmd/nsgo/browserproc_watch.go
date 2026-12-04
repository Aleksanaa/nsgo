//go:build darwin || linux || windows

package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
)

const browserWatchdogCommand = "--nsgo-browser-watchdog"

// The same private entry point works when re-executing either nsgo or its test
// binary, before main or TestMain can parse the arguments.
func init() {
	if len(os.Args) < 3 || os.Args[1] != browserWatchdogCommand {
		return
	}
	// The owner arms the lifetime guard before allowing the browser to start.
	// If it dies during launch, the inherited read end gets EOF instead.
	var start [1]byte
	if _, err := io.ReadFull(os.Stdin, start[:]); err != nil {
		os.Exit(0)
	}
	cmd := exec.Command(os.Args[2], os.Args[3:]...)
	cmd.Stderr = os.Stderr
	if err := runBrowserChild(cmd); err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) && exit.ExitCode() != -1 {
			os.Exit(exit.ExitCode())
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(0)
}

func startBrowserProcess(path string, args []string, log *os.File) (browserProcess, error) {
	self, err := os.Executable()
	if err != nil {
		return browserProcess{}, err
	}
	input, control, err := os.Pipe()
	if err != nil {
		return browserProcess{}, err
	}
	watch := exec.Command(self, append([]string{browserWatchdogCommand, path}, args...)...)
	watch.Stdin, watch.Stderr = input, log
	prepareBrowserWatchdog(watch)
	err = watch.Start()
	input.Close()
	if err != nil {
		control.Close()
		return browserProcess{}, err
	}
	terminate, kill, err := ownBrowserWatchdog(watch, control)
	if err != nil {
		control.Close()
		watch.Wait()
		return browserProcess{}, err
	}
	if _, err := control.Write([]byte{1}); err != nil {
		kill()
		watch.Wait()
		return browserProcess{}, err
	}
	return browserProcess{
		wait: func() error {
			defer kill()
			return watch.Wait()
		},
		terminate: terminate,
		kill:      kill,
	}, nil
}
