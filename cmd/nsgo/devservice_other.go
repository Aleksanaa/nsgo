//go:build !unix && !windows

package main

import "os/exec"

// serviceCommand runs run with sh -c.
func serviceCommand(run string) *exec.Cmd { return exec.Command("sh", "-c", run) }
