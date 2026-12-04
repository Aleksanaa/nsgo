//go:build unix

package main

import (
	"errors"
	"os/exec"
	"syscall"
	"time"
)

// serviceCommand runs run with sh -c in a process group of its own, so stopping it reaches what the shell starts too, such as the program go run builds, and Control+C in the terminal reaches nsgo dev alone, which stops the services in order.
func serviceCommand(run string) *exec.Cmd {
	cmd := exec.Command("sh", "-c", run)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd
}

// stopServiceProcess interrupts the service's process group and waits up to 15 seconds for all of it to exit, as docker compose stops its containers, then kills what remains.
func stopServiceProcess(cmd *exec.Cmd, done <-chan struct{}) {
	pgid := cmd.Process.Pid
	if err := syscall.Kill(-pgid, syscall.SIGINT); errors.Is(err, syscall.ESRCH) {
		<-done
		return
	}
	deadline := time.After(15 * time.Second)
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-deadline:
			syscall.Kill(-pgid, syscall.SIGKILL)
			<-done
			return
		case <-tick.C:
			// The group lives on while any member does, even after the shell exited.
			if err := syscall.Kill(-pgid, 0); errors.Is(err, syscall.ESRCH) {
				<-done
				return
			}
		}
	}
}
