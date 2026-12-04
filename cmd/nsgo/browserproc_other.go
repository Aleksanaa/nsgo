//go:build !darwin && !linux && !windows

package main

import (
	"os"
	"os/exec"
)

func startBrowserProcess(path string, args []string, log *os.File) (browserProcess, error) {
	cmd := exec.Command(path, args...)
	cmd.Stderr = log
	if err := cmd.Start(); err != nil {
		return browserProcess{}, err
	}
	kill := func() { cmd.Process.Kill() }
	return browserProcess{wait: cmd.Wait, terminate: kill, kill: kill}, nil
}
