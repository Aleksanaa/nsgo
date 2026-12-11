//go:build darwin

package apple

import (
	"github.com/ebitengine/purego/objc"
)

const (
	// mtlStagingChunkSize is the default shared MTLBuffer size for pooled
	// upload suballocations.
	mtlStagingChunkSize = 256 << 10 // 256 KiB
	// mtlMaxPooledStagingChunk is the largest individual staging chunk retained
	// in the idle pool; larger one-off uploads are released on completion.
	mtlMaxPooledStagingChunk = 2 << 20 // 2 MiB
	// mtlMaxPooledStagingBytes caps total idle staging memory retained per
	// gpuRender so steady-state memory stays bounded.
	mtlMaxPooledStagingBytes = 8 << 20 // 8 MiB
	// mtlBufferStagingAlign satisfies MTLBlitCommandEncoder sourceOffset rules
	// while keeping small uniform updates tightly packed.
	mtlBufferStagingAlign = 16
	// mtlTextureStagingAlign satisfies Metal buffer-to-texture offset rules
	// across uncompressed and compressed pixel formats.
	mtlTextureStagingAlign = 256
)

type metalStagingChunk struct {
	buf   objc.ID
	bytes []byte
	cap   uint
	used  uint
}

func alignUpUint(v, align uint) uint {
	if align <= 1 {
		return v
	}
	return (v + align - 1) &^ (align - 1)
}

func (r *gpuRender) acquireStagingChunk(needed uint) (metalStagingChunk, bool) {
	r.stagingPoolMu.Lock()
	bestIdx := -1
	for i, ch := range r.stagingPool {
		if ch.cap >= needed && (bestIdx == -1 || ch.cap < r.stagingPool[bestIdx].cap) {
			bestIdx = i
		}
	}
	if bestIdx >= 0 {
		ch := r.stagingPool[bestIdx]
		last := len(r.stagingPool) - 1
		r.stagingPool[bestIdx] = r.stagingPool[last]
		r.stagingPool = r.stagingPool[:last]
		r.stagingPoolBytes -= ch.cap
		r.stagingPoolMu.Unlock()
		ch.used = 0
		return ch, true
	}
	r.stagingPoolMu.Unlock()

	allocSize := max(alignUpUint(needed, 4096), uint(mtlStagingChunkSize))
	if r.device == 0 {
		return metalStagingChunk{}, false
	}
	buf := r.device.Send(sel("newBufferWithLength:options:"), allocSize, uint(0))
	if buf == 0 {
		return metalStagingChunk{}, false
	}
	r.stagingAllocs.Add(1)
	return metalStagingChunk{
		buf:   buf,
		bytes: gpuBytes(buf, int(allocSize)),
		cap:   allocSize,
	}, true
}

func (r *gpuRender) releaseStagingChunks(chunks []metalStagingChunk) {
	if len(chunks) == 0 {
		return
	}
	var drop []objc.ID
	r.stagingPoolMu.Lock()
	for _, ch := range chunks {
		if ch.buf == 0 {
			continue
		}
		if !r.stagingPoolClosed && ch.cap <= mtlMaxPooledStagingChunk && r.stagingPoolBytes+ch.cap <= mtlMaxPooledStagingBytes {
			ch.used = 0
			r.stagingPool = append(r.stagingPool, ch)
			r.stagingPoolBytes += ch.cap
		} else {
			drop = append(drop, ch.buf)
		}
	}
	r.stagingPoolMu.Unlock()
	for _, buf := range drop {
		buf.Send(selRelease)
	}
}

func (r *gpuRender) drainStagingPool() {
	r.stagingPoolMu.Lock()
	pool := r.stagingPool
	r.stagingPool = nil
	r.stagingPoolBytes = 0
	r.stagingPoolMu.Unlock()
	for _, ch := range pool {
		if ch.buf != 0 {
			ch.buf.Send(selRelease)
		}
	}
}

func (r *gpuRender) closeStagingPool() {
	r.stagingPoolMu.Lock()
	r.stagingPoolClosed = true
	pool := r.stagingPool
	r.stagingPool = nil
	r.stagingPoolBytes = 0
	r.stagingPoolMu.Unlock()
	for _, ch := range pool {
		if ch.buf != 0 {
			ch.buf.Send(selRelease)
		}
	}
}
