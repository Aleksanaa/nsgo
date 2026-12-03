//go:build unix

package main

import "syscall"

// replaceProcess replaces nsgo with program, run with args in env; it returns only on failure.
func replaceProcess(program string, args, env []string) error {
	return syscall.Exec(program, append([]string{program}, args...), env)
}
