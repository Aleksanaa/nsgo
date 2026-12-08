//go:build !nsgo_noimagedecode

package imagedecode

import (
	"context"

	"github.com/nsgo-dev/nsgo/internal/platform/svgdecode"
)

// Wait waits for a slot to decode an image in, every backend's decoder
// or this package's, and returns the function that gives it back; it
// returns ctx's error instead if ctx ends first.
func Wait(ctx context.Context) (done func(), err error) { return svgdecode.Wait(ctx) }
