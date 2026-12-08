//go:build (android || nsgoandroidhost) && !nsgo_noupdates

package android

import "github.com/nsgo-dev/nsgo/internal/platform/updatedownload"

func enableUpdateHTTP(s *surface) { s.enableImageLoad() }

func enableUpdateDownload(s *surface) {
	s.enableImageLoad()
	updatedownload.Enable()
}
