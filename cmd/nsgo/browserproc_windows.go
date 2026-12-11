package main

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

const cdpIOPipesFlag = "--remote-debugging-io-pipes="

func prepareBrowserWatchdog(cmd *exec.Cmd) {
	prepareChildProcess(cmd)
}

// attachBrowserWatchdogPipes marks the parent pipe ends non-inheritable, marks
// the browser ends inheritable, passes them via AdditionalInheritedHandles, and
// inserts --remote-debugging-io-pipes=<in>,<out> ahead of the browser switches.
func attachBrowserWatchdogPipes(watch *exec.Cmd, pipes browserPipes) error {
	for _, f := range pipes.parent {
		if f == nil {
			continue
		}
		if err := syscall.SetHandleInformation(syscall.Handle(f.Fd()), syscall.HANDLE_FLAG_INHERIT, 0); err != nil {
			return fmt.Errorf("marking parent CDP pipe non-inheritable: %w", err)
		}
	}
	hr := syscall.Handle(pipes.in.Fd())
	hw := syscall.Handle(pipes.out.Fd())
	if err := syscall.SetHandleInformation(hr, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT); err != nil {
		return fmt.Errorf("marking browser read pipe inheritable: %w", err)
	}
	if err := syscall.SetHandleInformation(hw, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT); err != nil {
		return fmt.Errorf("marking browser write pipe inheritable: %w", err)
	}
	if watch.SysProcAttr == nil {
		watch.SysProcAttr = &syscall.SysProcAttr{}
	}
	watch.SysProcAttr.AdditionalInheritedHandles = append(watch.SysProcAttr.AdditionalInheritedHandles, hr, hw)
	flag := cdpIOPipesFlag + strconv.FormatUint(uint64(hr), 10) + "," + strconv.FormatUint(uint64(hw), 10)
	// watch.Args is [self, browserWatchdogCommand, path, args...]. Put the flag
	// first among the browser switches so it always precedes about:blank.
	watch.Args = slices.Insert(watch.Args, 3, flag)
	return nil
}

func ownBrowserWatchdog(cmd *exec.Cmd, control *os.File) (terminate, kill func(), err error) {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("creating process job: %w", err)
	}
	var limits windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	limits.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&limits)), uint32(unsafe.Sizeof(limits))); err != nil {
		windows.CloseHandle(job)
		return nil, nil, fmt.Errorf("setting process job limits: %w", err)
	}
	const rights = windows.PROCESS_SET_QUOTA | windows.PROCESS_TERMINATE
	process, err := windows.OpenProcess(rights, false, uint32(cmd.Process.Pid))
	if err != nil {
		windows.CloseHandle(job)
		return nil, nil, fmt.Errorf("opening watchdog process: %w", err)
	}
	defer windows.CloseHandle(process)
	if err := windows.AssignProcessToJobObject(job, process); err != nil {
		windows.CloseHandle(job)
		return nil, nil, fmt.Errorf("assigning watchdog to its job: %w", err)
	}
	// Only the owner holds this handle, and the watchdog can launch only
	// after assignment. No child process can start outside the job.
	kill = sync.OnceFunc(func() {
		_ = control.Close()
		_ = windows.CloseHandle(job)
	})
	terminate = func() {
		_, _ = control.Write([]byte{1})
	}
	return terminate, kill, nil
}

func parseCDPIOPipes(args []string) (hr, hw syscall.Handle, ok bool) {
	for _, arg := range args {
		val, found := strings.CutPrefix(arg, cdpIOPipesFlag)
		if !found {
			continue
		}
		inStr, outStr, cut := strings.Cut(val, ",")
		if !cut {
			return 0, 0, false
		}
		inH, err1 := strconv.ParseUint(inStr, 10, 64)
		outH, err2 := strconv.ParseUint(outStr, 10, 64)
		if err1 != nil || err2 != nil {
			return 0, 0, false
		}
		return syscall.Handle(inH), syscall.Handle(outH), true
	}
	return 0, 0, false
}

func runWatchedChild(cmd *exec.Cmd, kind watchdogKind) (killedByOwner bool, err error) {
	var hr, hw syscall.Handle
	var hasPipes bool
	if kind == watchdogBrowser {
		if hr, hw, hasPipes = parseCDPIOPipes(cmd.Args[1:]); hasPipes {
			_ = syscall.SetHandleInformation(hr, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT)
			_ = syscall.SetHandleInformation(hw, syscall.HANDLE_FLAG_INHERIT, syscall.HANDLE_FLAG_INHERIT)
			if cmd.SysProcAttr == nil {
				cmd.SysProcAttr = &syscall.SysProcAttr{}
			}
			cmd.SysProcAttr.AdditionalInheritedHandles = append(cmd.SysProcAttr.AdditionalInheritedHandles, hr, hw)
		}
	}
	startErr := cmd.Start()
	if hasPipes {
		_ = syscall.CloseHandle(hr)
		_ = syscall.CloseHandle(hw)
	}
	if startErr != nil {
		return false, startErr
	}
	done := make(chan struct{})
	go func() {
		var req [1]byte
		if _, err := io.ReadFull(os.Stdin, req[:]); err == nil {
			switch kind {
			case watchdogService:
				const ctrlBreakEvent = 1
				_, _, _ = procGenerateConsoleCtrlEvent.Call(ctrlBreakEvent, uintptr(uint32(cmd.Process.Pid)))
				io.Copy(io.Discard, os.Stdin)
			default:
				_ = cmd.Process.Kill()
				return
			}
		}
		select {
		case <-done:
		default:
			_ = cmd.Process.Kill()
		}
	}()
	err = cmd.Wait()
	close(done)
	return false, err
}
