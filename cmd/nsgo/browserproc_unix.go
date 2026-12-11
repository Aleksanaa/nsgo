//go:build darwin || linux

package main

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"time"
)

func prepareBrowserWatchdog(cmd *exec.Cmd) {
	// Keep the watchdog out of the owner's process group, so it survives a
	// group kill or terminal hangup as well as the death of the owner alone.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
}

func attachBrowserWatchdogPipes(watch *exec.Cmd, pipes browserPipes) error {
	watch.ExtraFiles = []*os.File{pipes.in, pipes.out}
	return nil
}

func ownBrowserWatchdog(_ *exec.Cmd, control *os.File) (terminate, kill func(), err error) {
	terminate = func() { _, _ = control.Write([]byte{1}) }
	kill = sync.OnceFunc(func() { _ = control.Close() })
	return terminate, kill, nil
}

func runWatchedChild(cmd *exec.Cmd, kind watchdogKind) (killedByOwner bool, err error) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	var cdpIn, cdpOut *os.File
	if kind == watchdogBrowser {
		// Pass the inherited CDP pipe ends as FD 3 (browser reads) and FD 4
		// (browser writes), then close the watchdog's copies so EOF is observed
		// immediately when the browser exits.
		cdpIn = os.NewFile(3, "cdp-in")
		cdpOut = os.NewFile(4, "cdp-out")
		cmd.ExtraFiles = []*os.File{cdpIn, cdpOut}
	}
	// The child never inherits the control pipe, not even as stdin.
	startErr := cmd.Start()
	if cdpIn != nil {
		cdpIn.Close()
	}
	if cdpOut != nil {
		cdpOut.Close()
	}
	if startErr != nil {
		return false, startErr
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

	termSig := syscall.SIGTERM
	switch kind {
	case watchdogService:
		termSig = syscall.SIGINT
	case watchdogTest:
		termSig = syscall.SIGKILL
	}

	var (
		watchErr    error
		terminating bool
		reaped      bool
	)
	for watching := true; watching; {
		select {
		case <-terminate:
			terminating = true
			syscall.Kill(-pid, termSig)
		case <-ownerGone:
			killedByOwner = true
			watching = false
		case watchErr = <-exited:
			watching = false
		}
	}
	if kind == watchdogService && terminating && !killedByOwner {
		// Reap the group leader so kill(-pid, 0) observes whether any remaining
		// member of the service's process group is still finishing shutdown.
		err = cmd.Wait()
		reaped = true
		tick := time.NewTicker(50 * time.Millisecond)
		for {
			if killErr := syscall.Kill(-pid, 0); errors.Is(killErr, syscall.ESRCH) {
				break
			}
			select {
			case <-ownerGone:
				killedByOwner = true
				syscall.Kill(-pid, syscall.SIGKILL)
				goto doneService
			case <-tick.C:
			}
		}
	doneService:
		tick.Stop()
	}
	if !reaped {
		// The unreaped child reserves the group ID until the final group signal.
		// Also stop helpers when the child itself has already exited.
		syscall.Kill(-pid, syscall.SIGKILL)
		err = cmd.Wait()
	}
	if watchErr != nil && !killedByOwner {
		return killedByOwner, watchErr
	}
	return killedByOwner, err
}
