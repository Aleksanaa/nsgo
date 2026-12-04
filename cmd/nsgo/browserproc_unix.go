//go:build darwin || linux

package main

import (
	"io"
	"os"
	"os/exec"
	"syscall"
)

func prepareBrowserWatchdog(cmd *exec.Cmd) {
	// Keep the watchdog out of the test runner's group, so it survives a
	// fail-fast group kill as well as the death of the runner alone.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

func ownBrowserWatchdog(_ *exec.Cmd, control *os.File) (terminate, kill func(), err error) {
	return func() { control.Write([]byte{1}) }, func() { control.Close() }, nil
}

func runBrowserChild(cmd *exec.Cmd) error {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// The browser never inherits the control pipe, not even as stdin.
	if err := cmd.Start(); err != nil {
		return err
	}
	pid := cmd.Process.Pid
	exited := make(chan error, 1)
	go func() { exited <- waitBrowserExit(pid) }()
	terminate, ownerGone := make(chan struct{}, 1), make(chan struct{})
	go func() {
		var request [1]byte
		if _, err := io.ReadFull(os.Stdin, request[:]); err == nil {
			terminate <- struct{}{}
			io.Copy(io.Discard, os.Stdin)
		}
		close(ownerGone)
	}()

	var watchErr error
	watching := true
	for watching {
		select {
		case <-terminate:
			syscall.Kill(-pid, syscall.SIGTERM)
		case <-ownerGone:
			watching = false
		case watchErr = <-exited:
			watching = false
		}
	}
	// The unreaped child reserves the group ID until the final group signal.
	// Also stop helpers when the browser itself has already exited.
	syscall.Kill(-pid, syscall.SIGKILL)
	err := cmd.Wait()
	if watchErr != nil {
		return watchErr
	}
	return err
}
