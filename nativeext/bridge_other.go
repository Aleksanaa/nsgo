//go:build !((darwin && !ios) || (linux && !android && (amd64 || arm64)) || (windows && (amd64 || arm64)))

package nativeext

import "context"

type nativeExtensionState struct{}

func (h *Host) loadNative(_ context.Context, _ loadSpec) (*Extension, error) {
	return nil, ErrUnsupported
}

func (e *Extension) initializeNative(_ []byte) error {
	return ErrUnsupported
}

func (e *Extension) activateNative() error {
	return ErrUnsupported
}

func (e *Extension) deactivateWithStatus(_ Status) error {
	return ErrUnsupported
}

func (e *Extension) closeWithStatus(_ Status) error {
	return ErrUnsupported
}

func (e *Extension) bindResource(_ uint32, _, _, _ uintptr, _ func()) (Handle, *Callback, error) {
	return InvalidHandle, nil, ErrUnsupported
}

func (e *Extension) invokeResourceCallback(_ Handle, _ []byte) ([]byte, error) {
	return nil, ErrUnsupported
}

func (e *Extension) invokeDirectNative(_ string, _ []byte) ([]byte, error) {
	return nil, ErrUnsupported
}
