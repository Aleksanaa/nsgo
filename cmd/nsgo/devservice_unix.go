//go:build unix

package main

import (
	"os/exec"
	"syscall"
)

// serviceCommand runs run with sh -c in a process group of its own, so stopping it reaches what the shell starts too, such as the program go run builds, and Control+C in the terminal reaches nsgo dev alone, which stops the services in order.
func serviceCommand(run string) *exec.Cmd {
	cmd := exec.Command("sh", "-c", run)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	return cmd
}
