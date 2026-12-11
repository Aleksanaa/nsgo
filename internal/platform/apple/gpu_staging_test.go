//go:build darwin

package apple

import (
	"encoding/binary"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// TestMetalGPUStagingPoolReusesBuffersZeroSteadyStateAllocs verifies that
// repeated frames issuing 250+ small GPUOpWriteBuffer calls suballocate from
// pooled shared MTLBuffers, produce exact destination contents, incur zero
// steady-state MTLBuffer allocations once warmed, and release all pooled
// buffers when the layer closes (#3572).
func TestMetalGPUStagingPoolReusesBuffersZeroSteadyStateAllocs(t *testing.T) {
	var layer *GPULayer
	withPool(func() {
		layer = NewGPULayer(driver.GPUViewConfig{SampleCount: 1}, func(*driver.GPUEvent) {})
		if layer != nil {
			layer.Resize(8, 8, 1)
		}
	})
	if layer == nil {
		t.Skip("Metal unavailable")
	}
	r := layer.render
	t.Cleanup(func() {
		withPool(layer.Release)
		select {
		case <-r.done:
			r.stagingPoolMu.Lock()
			leftover := len(r.stagingPool)
			leftoverBytes := r.stagingPoolBytes
			closed := r.stagingPoolClosed
			r.stagingPoolMu.Unlock()
			if !closed || leftover != 0 || leftoverBytes != 0 {
				t.Errorf("staging pool not drained on release: closed=%v len=%d bytes=%d", closed, leftover, leftoverBytes)
			}
		case <-time.After(10 * time.Second):
			t.Error("the GPU render goroutine did not stop")
		}
	})

	const (
		bufID      = driver.GPUID(1)
		writeCount = 250
		stride     = 64
		bufSize    = writeCount * stride
	)

	// Create the destination buffer.
	initDone := make(chan struct{})
	layer.Submit(driver.GPUFrame{
		Generation: r.generation.Load(),
		Ops: []driver.GPUResourceOp{{
			Kind:   driver.GPUOpCreateBuffer,
			ID:     bufID,
			Buffer: &driver.GPUBufferDesc{Size: bufSize, Usage: driver.GPUBufferUniform | driver.GPUBufferCopyDst},
		}},
		OnComplete: func() { close(initDone) },
	})
	<-initDone

	submitWrites := func(frameIdx uint32) {
		t.Helper()
		ops := make([]driver.GPUResourceOp, writeCount)
		for i := range writeCount {
			payload := make([]byte, stride)
			binary.LittleEndian.PutUint32(payload[0:4], frameIdx)
			binary.LittleEndian.PutUint32(payload[4:8], uint32(i))
			binary.LittleEndian.PutUint32(payload[stride-4:stride], frameIdx^uint32(i)^0xA5A55A5A)
			ops[i] = driver.GPUResourceOp{
				Kind:   driver.GPUOpWriteBuffer,
				ID:     bufID,
				Offset: uint64(i * stride),
				Data:   payload,
			}
		}
		done := make(chan struct{})
		layer.Submit(driver.GPUFrame{
			Generation: r.generation.Load(),
			Ops:        ops,
			OnComplete: func() { close(done) },
		})
		select {
		case <-done:
		case <-time.After(10 * time.Second):
			t.Fatalf("frame %d timed out", frameIdx)
		}
	}

	// Warm up one frame so the staging chunk is allocated and returned to the pool.
	submitWrites(1)
	warmedAllocs := r.stagingAllocs.Load()
	if warmedAllocs != 1 {
		t.Fatalf("warm-up staging allocations = %d, want 1 chunk for %d bytes", warmedAllocs, bufSize)
	}

	// Subsequent frames must reuse the pooled chunk with zero new MTLBuffer allocations.
	for frameIdx := uint32(2); frameIdx <= 12; frameIdx++ {
		submitWrites(frameIdx)
	}
	if got := r.stagingAllocs.Load(); got != warmedAllocs {
		t.Fatalf("steady-state staging allocations grew from %d to %d", warmedAllocs, got)
	}

	// Verify the final frame's 250 writes landed at every offset without corruption.
	verified := make(chan string, 1)
	r.enqueue(gpuWork{fn: func(run bool) {
		if !run {
			verified <- "render stopped before verification"
			return
		}
		b := r.buffers[bufID]
		if b == 0 {
			verified <- "destination buffer missing"
			return
		}
		raw := gpuBytes(b, bufSize)
		for i := range writeCount {
			base := i * stride
			gotFrame := binary.LittleEndian.Uint32(raw[base : base+4])
			gotIdx := binary.LittleEndian.Uint32(raw[base+4 : base+8])
			gotCheck := binary.LittleEndian.Uint32(raw[base+stride-4 : base+stride])
			wantCheck := uint32(12) ^ uint32(i) ^ 0xA5A55A5A
			if gotFrame != 12 || gotIdx != uint32(i) || gotCheck != wantCheck {
				verified <- "buffer contents mismatch at slot"
				return
			}
		}
		verified <- ""
	}})
	if msg := <-verified; msg != "" {
		t.Fatal(msg)
	}

	// Oversized one-off upload (> mtlMaxPooledStagingChunk) should work and not be retained in the pool.
	oversizedID := driver.GPUID(2)
	oversizedLen := int(mtlMaxPooledStagingChunk) + 65536
	oversizedPayload := make([]byte, oversizedLen)
	oversizedPayload[0] = 0x42
	oversizedPayload[oversizedLen-1] = 0x99
	bigDone := make(chan struct{})
	layer.Submit(driver.GPUFrame{
		Generation: r.generation.Load(),
		Ops: []driver.GPUResourceOp{
			{
				Kind:   driver.GPUOpCreateBuffer,
				ID:     oversizedID,
				Buffer: &driver.GPUBufferDesc{Size: uint64(oversizedLen), Usage: driver.GPUBufferStorage | driver.GPUBufferCopyDst},
			},
			{
				Kind:   driver.GPUOpWriteBuffer,
				ID:     oversizedID,
				Offset: 0,
				Data:   oversizedPayload,
			},
		},
		OnComplete: func() { close(bigDone) },
	})
	<-bigDone
	// Wait briefly for the deferred releaseStagingChunks in the completion handler.
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		r.stagingPoolMu.Lock()
		bytes := r.stagingPoolBytes
		r.stagingPoolMu.Unlock()
		if bytes <= mtlMaxPooledStagingChunk {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	r.stagingPoolMu.Lock()
	pooledBytes := r.stagingPoolBytes
	r.stagingPoolMu.Unlock()
	if pooledBytes > mtlMaxPooledStagingChunk {
		t.Fatalf("oversized staging chunk was retained in pool: pooledBytes=%d", pooledBytes)
	}
}
