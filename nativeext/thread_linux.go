//go:build linux && !android && (amd64 || arm64)

package nativeext

import "syscall"

func currentThreadID() uint64 {
	return uint64(syscall.Gettid())
}
