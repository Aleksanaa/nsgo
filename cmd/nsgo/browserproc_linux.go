package main

import (
	"os"

	"golang.org/x/sys/unix"
)

// waitBrowserExit observes the exit without reaping the group leader.
func waitBrowserExit(pid int) error {
	for {
		if err := unix.Waitid(unix.P_PID, pid, nil, unix.WEXITED|unix.WNOWAIT, nil); err != unix.EINTR {
			return os.NewSyscallError("waitid", err)
		}
	}
}
