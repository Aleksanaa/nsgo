//go:build !darwin

package main

import "errors"

// aliasOnVolume needs a Mac, which disk images are built on.
func aliasOnVolume(_, _, _ string) (macAliasInfo, error) {
	return macAliasInfo{}, errors.New("disk images are built on macOS")
}
