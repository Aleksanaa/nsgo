//go:build !unix && !windows

package main

import (
	"os"
	"os/exec"
	"time"
)

// serviceCommand runs run with sh -c.
func serviceCommand(run string) *exec.Cmd { return exec.Command("sh", "-c", run) }

// stopServiceProcess interrupts the shell, killing it after 15 seconds.
func stopServiceProcess(cmd *exec.Cmd, done <-chan struct{}) {
	cmd.Process.Signal(os.Interrupt)
	select {
	case <-done:
	case <-time.After(15 * time.Second):
		cmd.Process.Kill()
		<-done
	}
}
