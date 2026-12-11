//go:build nsgodev || nsgotest || nsgocheck

package engine

import "github.com/nsgo-dev/nsgo/internal/driver"

func validateMountBatch(b *driver.MountBatch) {
	if err := driver.ValidateBatch(b); err != nil {
		panic("nsgo: invalid mount batch: " + err.Error())
	}
}
