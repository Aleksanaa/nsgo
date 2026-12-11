//go:build nsgodev || nsgotest || nsgocheck

package core

import "github.com/nsgo-dev/nsgo/internal/driver"

func validateCommitBatch(b *driver.MountBatch) {
	if err := driver.ValidateBatch(b); err != nil {
		panic("nsgo: invalid mount batch: " + err.Error())
	}
}
