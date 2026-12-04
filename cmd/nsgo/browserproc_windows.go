package main

import (
	"fmt"
	"os"
	"os/exec"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

func prepareBrowserWatchdog(cmd *exec.Cmd) {
	prepareChildProcess(cmd)
}

func ownBrowserWatchdog(cmd *exec.Cmd, control *os.File) (terminate, kill func(), err error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("creating browser job: %w", err)
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		windows.CloseHandle(job)
		return nil, nil, fmt.Errorf("setting browser job limits: %w", err)
	}
	const rights = windows.PROCESS_SET_QUOTA | windows.PROCESS_TERMINATE
	process, err := windows.OpenProcess(rights, false, uint32(cmd.Process.Pid))
	if err != nil {
		windows.CloseHandle(job)
		return nil, nil, fmt.Errorf("opening browser watchdog: %w", err)
	}
	defer windows.CloseHandle(process)
	if err := windows.AssignProcessToJobObject(job, process); err != nil {
		windows.CloseHandle(job)
		return nil, nil, fmt.Errorf("assigning browser watchdog to its job: %w", err)
	}
	// Only the owner holds this handle, and the watchdog can launch only
	// after assignment. No browser process can start outside the job.
	stop := sync.OnceFunc(func() {
		control.Close()
		windows.CloseHandle(job)
	})
	return stop, stop, nil
}

func runBrowserChild(cmd *exec.Cmd) error {
	return cmd.Run()
}
