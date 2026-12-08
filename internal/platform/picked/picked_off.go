//go:build nsgo_noimagedecode

package picked

import (
	"errors"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func Prepare(_ driver.PickRequest, files []driver.PickedFile) []driver.PickedFile { return files }

func ReadFiles(_ driver.PickRequest, _ []string) []driver.PickedFile { return nil }

func Photo(_ driver.PickRequest, _ []byte, _, _, _ int) (driver.PickedFile, error) {
	return driver.PickedFile{}, errors.New("picked: image decoding disabled")
}
