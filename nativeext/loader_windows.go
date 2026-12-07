//go:build windows && (amd64 || arm64)

package nativeext

import (
	"fmt"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

// Supported reports whether the current build target supports loading
// in-process desktop native extensions.
const Supported = true

const (
	loadLibrarySearchDLLLoadDir  = 0x00000100
	loadLibrarySearchDefaultDirs = 0x00001000
)

var (
	kernel32DLL        = syscall.NewLazyDLL("kernel32.dll")
	loadLibraryExWProc = kernel32DLL.NewProc("LoadLibraryExW")
	getCurrentTIDProc  = kernel32DLL.NewProc("GetCurrentThreadId")
)

func openLibrary(path string) (uintptr, error) {
	wpath, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, fmt.Errorf("nativeext: invalid library path %s: %w", path, err)
	}
	r, _, callErr := loadLibraryExWProc.Call(
		uintptr(unsafe.Pointer(wpath)),
		0,
		loadLibrarySearchDLLLoadDir|loadLibrarySearchDefaultDirs,
	)
	if r == 0 {
		return 0, fmt.Errorf("nativeext: LoadLibraryExW %s: %w", path, callErr)
	}
	return r, nil
}

func lookupSymbol(lib uintptr, name string) (uintptr, error) {
	sym, err := syscall.GetProcAddress(syscall.Handle(lib), name)
	if err != nil {
		return 0, fmt.Errorf("nativeext: GetProcAddress %s: %w", name, ErrNotFound)
	}
	return sym, nil
}

func closeLibrary(lib uintptr) error {
	if lib == 0 {
		return nil
	}
	return syscall.FreeLibrary(syscall.Handle(lib))
}

//go:uintptrescapes
func callNative(fn uintptr, args ...uintptr) uintptr {
	r, _, _ := purego.SyscallN(fn, args...)
	return r
}

func newNativeCallback(fn any) uintptr {
	return purego.NewCallback(fn)
}

func currentThreadID() uint64 {
	r, _, _ := getCurrentTIDProc.Call()
	return uint64(r)
}
