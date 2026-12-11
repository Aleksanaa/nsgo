package windows

import (
	"errors"
	"fmt"

	"github.com/nsgo-dev/nsgo/internal/engine"
)

const (
	instancePipeMoreData = 234 // ERROR_MORE_DATA
	instanceReadChunk    = 64 << 10
)

var errInstancePayloadTooLarge = errors.New("launch payload exceeds limit")

// marshalInstanceLaunch encodes a second-launch payload and rejects payloads
// exceeding the shared single-instance limit before touching the pipe.
func marshalInstanceLaunch(l engine.Launch, task string) ([]byte, error) {
	payload := engine.MarshalLaunchJSON(l, task)
	if len(payload) > engine.MaxLaunchPayload {
		return nil, fmt.Errorf("%w (%d bytes, max %d)", errInstancePayloadTooLarge, len(payload), engine.MaxLaunchPayload)
	}
	return payload, nil
}

// readInstanceMessage assembles a single message-mode pipe payload across as
// many chunks as needed while readChunk reports moreData (ERROR_MORE_DATA),
// rejecting messages whose total size exceeds limit.
func readInstanceMessage(limit, chunkSize int, readChunk func(dst []byte) (n int, moreData bool, err error)) ([]byte, error) {
	if chunkSize <= 0 {
		chunkSize = instanceReadChunk
	}
	buf := make([]byte, chunkSize)
	var out []byte
	for {
		n, more, err := readChunk(buf)
		if err != nil {
			return nil, err
		}
		if n < 0 || n > len(buf) {
			return nil, fmt.Errorf("invalid instance pipe read length %d", n)
		}
		if n > 0 {
			if len(out)+n > limit {
				return nil, fmt.Errorf("%w (%d bytes max)", errInstancePayloadTooLarge, limit)
			}
			out = append(out, buf[:n]...)
		}
		if !more {
			return out, nil
		}
		if len(out) >= limit {
			return nil, fmt.Errorf("%w (%d bytes max)", errInstancePayloadTooLarge, limit)
		}
		if n == 0 {
			return nil, errors.New("empty instance pipe read with ERROR_MORE_DATA")
		}
	}
}
