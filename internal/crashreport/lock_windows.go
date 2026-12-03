package crashreport

import (
	"errors"
	"os"
	"structs"
	"syscall"
	"unsafe"
)

// LockFileEx is reached through syscall rather than golang.org/x/sys/windows, which imports net and would link it into every app that imports core on Windows.
var lockFileEx = syscall.NewLazyDLL("kernel32.dll").NewProc("LockFileEx")

const (
	lockfileFailImmediately = 0x1
	lockfileExclusiveLock   = 0x2
	errorLockViolation      = syscall.Errno(33)
)

// overlapped is Win32's OVERLAPPED.
type overlapped struct {
	_            structs.HostLayout
	internal     uintptr
	internalHigh uintptr
	offset       uint32
	offsetHigh   uint32
	event        syscall.Handle
}

func lock(file *os.File) (bool, error) {
	// Lock a byte beyond the trace, leaving writes through the runtime's duplicated handle and app reads of the diagnostic text alone.
	position := overlapped{offsetHigh: 1 << 30}
	r, _, err := lockFileEx.Call(file.Fd(), lockfileExclusiveLock|lockfileFailImmediately, 0, 1, 0, uintptr(unsafe.Pointer(&position)))
	if r != 0 {
		return true, nil
	}
	if errors.Is(err, errorLockViolation) {
		return false, nil
	}
	if errno, ok := err.(syscall.Errno); ok && errno == 0 {
		err = syscall.EINVAL
	}
	return false, err
}
