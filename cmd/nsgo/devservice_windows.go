//go:build windows

package main

import "os/exec"

// serviceCommand runs run with cmd /C in a process group of its own, passing the line to cmd unquoted as typed.
func serviceCommand(run string) *exec.Cmd {
	cmd := exec.Command("cmd")
	prepareChildProcess(cmd)
	cmd.SysProcAttr.CmdLine = `cmd /C ` + run
	return cmd
}

// stopServiceProcess asks the service to exit with Ctrl+Break, then ends its process tree.
func stopServiceProcess(cmd *exec.Cmd, done <-chan struct{}) { stopChildProcess(cmd, done) }
