//go:build !unix && !windows

package main

import "os/exec"

func prepareTestProcess(*exec.Cmd) {}

func stopTestProcess(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}
	return cmd.Process.Kill()
}
