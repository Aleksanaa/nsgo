//go:build !unix

package linux

import (
	"io"
	"os"
	"time"
)

func dialPipeWireUnix(string, time.Duration) (io.ReadWriteCloser, error) {
	return nil, os.ErrNotExist
}
