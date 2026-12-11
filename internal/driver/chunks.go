package driver

import (
	"context"
	"errors"
)

// ErrChunkVersionMismatch reports that a lazy WebAssembly chunk could not be
// loaded because the running page is older than the deployed release.
var ErrChunkVersionMismatch = errors.New("chunk version mismatch")

// ChunkVersionMismatchError describes a lazy WebAssembly chunk load failure
// caused by deployment skew (for example, a stale browser tab requesting a
// deleted hashed chunk after a newer release was published). It unwraps to
// ErrChunkVersionMismatch.
type ChunkVersionMismatchError struct {
	Chunk    string
	Expected string
	Latest   string
	Status   int
	Message  string
}

func (e *ChunkVersionMismatchError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Chunk != "" {
		return "core: chunk " + e.Chunk + " no longer matches the deployed release; reload required"
	}
	return ErrChunkVersionMismatch.Error()
}

func (e *ChunkVersionMismatchError) Unwrap() error { return ErrChunkVersionMismatch }

// ChunkLoader loads a named lazy WebAssembly code chunk on demand.
type ChunkLoader interface {
	LoadChunk(ctx context.Context, name string) error
}

// ChunkReadyChecker is optionally implemented by a ChunkLoader to report
// synchronously whether a named lazy chunk is already instantiated.
type ChunkReadyChecker interface {
	ChunkReady(name string) bool
}

// ChunkHost holds the platform's lazy chunk loader (implementing ChunkLoader),
// installed by WebAssembly backends when the build produces lazy code chunks.
// Native targets and unsplit builds leave it nil so core.LoadChunk and
// core.Deferred run synchronously with zero overhead.
var ChunkHost any
