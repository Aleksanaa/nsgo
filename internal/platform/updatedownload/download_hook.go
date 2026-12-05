//go:build !nsgo_steam

// Package updatedownload stages and verifies in-app update packages, which only Linux and Android do in Go: a package of its own, so other targets import no crypto/ed25519, whose initialization every app would otherwise run.
package updatedownload

import "github.com/nsgo-dev/nsgo/internal/driver"

// Enable connects core.DownloadUpdate to Download on targets
// that stage and verify in-app update packages (Linux and Android). Calling it
// from those targets' update paths rather than a package init keeps Download
// and crypto/ed25519 out of apps on platforms that never stage downloads in Go.
func Enable() {
	if driver.UpdateDownload == nil {
		driver.UpdateDownload = Download
	}
}
