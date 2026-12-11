//go:build !unix && !windows

package nativeext

import "os"

func openSourceNoFollow(_ string) (*os.File, error) {
	return nil, ErrUnsupported
}

func validateStagingDir(_ string, _ os.FileInfo) error {
	return ErrUnsupported
}

func lockdownStagedEntry(_, _ string) error {
	return ErrUnsupported
}
