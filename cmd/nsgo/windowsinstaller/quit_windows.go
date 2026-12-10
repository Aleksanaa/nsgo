package windowsinstaller

import (
	"errors"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

const (
	// quitTimeout is how long the running app has to quit once asked, all its processes together, before the rest are terminated.
	quitTimeout = 5 * time.Second
	// beforeUninstallTimeout is how long windows.before_uninstall's command may take.
	beforeUninstallTimeout = 10 * time.Second

	wmQueryEndSession  = 0x0011
	wmEndSession       = 0x0016
	endSessionCloseApp = 1 // lParam: an installer needs the app's files, and the session goes on
)

// closeInstalledProcesses asks the processes' windows to quit as the Restart Manager does, so an app saves its data and undoes what it changed, and terminates those still running after quitTimeout.
func closeInstalledProcesses(pids []uint32, dir string) error {
	running := map[uint32]uintptr{}
	defer func() {
		for _, handle := range running {
			syscall.CloseHandle(syscall.Handle(handle))
		}
	}()
	for _, pid := range pids {
		handle, _, err := kernel32.NewProc("OpenProcess").Call(0x101001, 0, uintptr(pid)) // terminate, query and wait
		if handle == 0 {
			if err == syscall.Errno(87) {
				continue
			}
			return err
		}
		// Recheck through the handle, which also keeps the PID from being reused: the app may have exited and Windows given its PID to another while the user answered a prompt.
		if !imageInDirectory(handle, dir) {
			syscall.CloseHandle(syscall.Handle(handle))
			continue
		}
		running[pid] = handle
	}
	askToQuit(running, time.Now().Add(quitTimeout))
	// A process without windows cannot be asked. It goes only now, once those with windows have quit: ending the <name>.com companion first would end the app in its job.
	for _, handle := range running {
		if exitedWithin(handle, 0) {
			continue
		}
		ok, _, err := kernel32.NewProc("TerminateProcess").Call(handle, 0)
		if ok == 0 && !exitedWithin(handle, 0) {
			return err
		}
		if !exitedWithin(handle, 5*time.Second) {
			return errors.New("the running app did not exit")
		}
	}
	return nil
}

// askToQuit sends each process's windows the end of a session and waits until deadline for those processes to exit. Each has a goroutine of its own, so one that hangs takes no time from the others.
func askToQuit(running map[uint32]uintptr, deadline time.Time) {
	done := make(chan struct{})
	windows := processWindows(running)
	for pid, handles := range windows {
		go func() {
			defer func() { done <- struct{}{} }()
			// An app that refuses is told all the same, as at a forced shutdown: it ends either way, and this is its chance to clean up.
			for _, message := range [][2]uintptr{{wmQueryEndSession, 0}, {wmEndSession, 1}} {
				for _, hwnd := range handles {
					left := time.Until(deadline).Milliseconds()
					if left <= 0 {
						return
					}
					var result uintptr
					const abortIfHung = 2
					user32.NewProc("SendMessageTimeoutW").Call(hwnd, message[0], message[1], endSessionCloseApp, abortIfHung, left, ptr(&result))
				}
			}
			exitedWithin(running[pid], time.Until(deadline))
		}()
	}
	for range windows {
		<-done
	}
}

// processWindows lists the top-level windows of the processes, hidden ones included.
func processWindows(running map[uint32]uintptr) map[uint32][]uintptr {
	windows := map[uint32][]uintptr{}
	if len(running) == 0 {
		return windows
	}
	threadProcess := user32.NewProc("GetWindowThreadProcessId")
	user32.NewProc("EnumWindows").Call(syscall.NewCallback(func(hwnd, _ uintptr) uintptr {
		var pid uint32
		threadProcess.Call(hwnd, ptr(&pid))
		if _, ok := running[pid]; ok {
			windows[pid] = append(windows[pid], hwnd)
		}
		return 1
	}), 0)
	return windows
}

func exitedWithin(process uintptr, timeout time.Duration) bool {
	result, _, _ := kernel32.NewProc("WaitForSingleObject").Call(process, max(timeout, 0).Milliseconds())
	return result == 0
}

// runBeforeUninstall runs the installed app with windows.before_uninstall's arguments. The uninstall goes on however the command ends, and whatever it leaves running, itself included once its time is up, quits as the app does.
func runBeforeUninstall(m Manifest, dir string) {
	if len(m.BeforeUninstall) == 0 {
		return
	}
	command := exec.Command(filepath.Join(dir, m.Exe), m.BeforeUninstall...)
	command.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000}
	if command.Start() != nil {
		return
	}
	done := make(chan struct{})
	go func() {
		command.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(beforeUninstallTimeout):
	}
	if processes, err := installedProcesses(dir); err == nil {
		_ = closeInstalledProcesses(processes, dir)
	}
}
