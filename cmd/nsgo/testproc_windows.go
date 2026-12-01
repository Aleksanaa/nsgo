//go:build windows

package main

import (
	"os/exec"
	"strconv"
	"syscall"
)

// prepareTestProcess puts go test in a process group of its own, so a fail-fast
// run can end it and every test binary it started.
func prepareTestProcess(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: syscall.CREATE_NEW_PROCESS_GROUP}
}

// stopTestProcess ends go test and the test binaries it started.
func stopTestProcess(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	if err := exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(cmd.Process.Pid)).Run(); err != nil {
		return cmd.Process.Kill()
	}
	return nil
}
