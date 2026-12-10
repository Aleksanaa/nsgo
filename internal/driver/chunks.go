package driver

import "context"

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
