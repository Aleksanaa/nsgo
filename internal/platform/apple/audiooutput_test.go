//go:build darwin

package apple

import (
	"sync"
	"sync/atomic"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestPCMStreamTableABASafetyAndCapacity(t *testing.T) {
	var table pcmStreamTable

	if got := table.lookup(0); got != nil {
		t.Fatalf("lookup(0) = %v, want nil", got)
	}

	// Cycle past maxPCMStreams so slot indices wrap and generation tags advance.
	var staleID uintptr
	var staleStream *audioOutput
	for i := range maxPCMStreams + 256 {
		o := &audioOutput{}
		id, err := table.register(o)
		if err != nil {
			t.Fatalf("register cycle %d: %v", i, err)
		}
		if id == 0 {
			t.Fatalf("register cycle %d returned zero id", i)
		}
		if got := table.lookup(id); got != o {
			t.Fatalf("cycle %d: lookup(%d) = %p, want %p", i, id, got, o)
		}
		if i == 0 {
			staleID = id
			staleStream = o
		}
		table.unregister(o)
		if got := table.lookup(id); got != nil {
			t.Fatalf("cycle %d: lookup after unregister = %p, want nil", i, got)
		}
	}

	// Register a fresh stream into slot 0 and verify the stale ID from cycle 0
	// is rejected (ABA protection) and double-unregistering staleStream cannot
	// evict the active occupant.
	var occupant *audioOutput
	for range maxPCMStreams {
		o := &audioOutput{}
		id, err := table.register(o)
		if err != nil {
			t.Fatalf("register for slot 0 reuse: %v", err)
		}
		if id&pcmSlotMask == staleID&pcmSlotMask {
			occupant = o
			break
		}
		table.unregister(o)
	}
	if occupant == nil {
		t.Fatal("failed to reuse slot 0")
	}
	defer table.unregister(occupant)

	if occupant.id == staleID {
		t.Fatalf("reused slot kept stale id %d", staleID)
	}
	if got := table.lookup(staleID); got != nil {
		t.Fatalf("stale id lookup returned %p, want nil", got)
	}
	table.unregister(staleStream)
	if got := table.lookup(occupant.id); got != occupant {
		t.Fatalf("double-unregister of stale stream evicted occupant: got %p, want %p", got, occupant)
	}

	// Fill remaining slots and verify capacity exhaustion and recovery.
	var held []*audioOutput
	for len(held) < maxPCMStreams-1 {
		o := &audioOutput{}
		if _, err := table.register(o); err != nil {
			t.Fatalf("register slot %d: %v", len(held), err)
		}
		held = append(held, o)
	}
	defer func() {
		for _, o := range held {
			table.unregister(o)
		}
	}()
	if _, err := table.register(&audioOutput{}); err == nil {
		t.Fatal("register succeeded when table was full")
	}
	table.unregister(held[0])
	held = held[1:]
	reclaimed := &audioOutput{}
	if _, err := table.register(reclaimed); err != nil {
		t.Fatalf("register after freeing one slot: %v", err)
	}
	table.unregister(reclaimed)
}

func TestRenderPCMZeroAllocsAfterHighIDs(t *testing.T) {
	if !loadPCMUnit() {
		t.Skip("AudioToolbox is unavailable")
	}

	// Cycle > 1000 registrations so the stream ID exceeds Go's staticuint64s
	// cache (255) and exercises slot reuse with high generation tags.
	for range 1200 {
		tmp := &audioOutput{}
		if _, err := pcmStreams.register(tmp); err != nil {
			t.Fatalf("register cycle: %v", err)
		}
		pcmStreams.unregister(tmp)
	}

	const (
		channels = 2
		frames   = 128
	)
	o := &audioOutput{
		conf: driver.AudioOutputConfig{
			SampleRate: 48000,
			Channels:   channels,
			Render: func(buf []float32) int {
				for i := range buf {
					buf[i] = 0.25
				}
				return frames
			},
		},
	}
	id, err := pcmStreams.register(o)
	if err != nil {
		t.Fatalf("register active stream: %v", err)
	}
	defer pcmStreams.unregister(o)

	if id <= 1000 {
		t.Fatalf("expected stream id > 1000 after 1200 cycles, got %d", id)
	}

	samples := make([]float32, frames*channels)
	out := audioBufferList{count: 1}
	out.buffer.channels = channels
	out.buffer.bytes = uint32(len(samples) * 4)
	out.buffer.data = &samples[0]
	stamp := pcmTimestamp{hostTime: pcmNow(), flags: auHostTimeValid}

	// Warm up once before measuring allocations.
	if status := renderPCM(id, nil, &stamp, 0, frames, &out); status != 0 {
		t.Fatalf("warm-up renderPCM status = %d, want 0", status)
	}

	lookupAllocs := testing.AllocsPerRun(500, func() {
		if got := pcmStreams.lookup(id); got != o {
			t.Fatalf("lookup(%d) = %p, want %p", id, got, o)
		}
	})
	if lookupAllocs != 0 {
		t.Fatalf("pcmStreams.lookup allocated %.2f allocs/op, want 0", lookupAllocs)
	}

	renderAllocs := testing.AllocsPerRun(500, func() {
		if status := renderPCM(id, nil, &stamp, 0, frames, &out); status != 0 {
			t.Fatalf("renderPCM status = %d, want 0", status)
		}
	})
	if renderAllocs != 0 {
		t.Fatalf("renderPCM allocated %.2f allocs/op, want 0", renderAllocs)
	}

	// Unregistered / stale ID must fail cleanly with 0 allocs.
	stale := &audioOutput{}
	staleID, err := pcmStreams.register(stale)
	if err != nil {
		t.Fatalf("register stale stream: %v", err)
	}
	pcmStreams.unregister(stale)
	staleAllocs := testing.AllocsPerRun(200, func() {
		if status := renderPCM(staleID, nil, &stamp, 0, frames, &out); status != -50 {
			t.Fatalf("renderPCM(stale) status = %d, want -50", status)
		}
	})
	if staleAllocs != 0 {
		t.Fatalf("renderPCM(stale) allocated %.2f allocs/op, want 0", staleAllocs)
	}
}

func TestRenderPCMConcurrentOpenCloseNoRace(t *testing.T) {
	if !loadPCMUnit() {
		t.Skip("AudioToolbox is unavailable")
	}

	const (
		channels = 2
		frames   = 64
	)
	o := &audioOutput{
		conf: driver.AudioOutputConfig{
			SampleRate: 48000,
			Channels:   channels,
			Render: func(buf []float32) int {
				clear(buf)
				return frames
			},
		},
	}
	id, err := pcmStreams.register(o)
	if err != nil {
		t.Fatalf("register active stream: %v", err)
	}
	defer pcmStreams.unregister(o)

	var stop atomic.Bool
	var wg sync.WaitGroup

	// Churn concurrent stream open/close registrations while renderPCM runs.
	for range 4 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for !stop.Load() {
				s := &audioOutput{}
				if sid, err := pcmStreams.register(s); err == nil {
					_ = pcmStreams.lookup(sid)
					pcmStreams.unregister(s)
				}
			}
		}()
	}

	// Concurrently poll Position/Latency/Underruns like an A/V sync caller.
	wg.Add(1)
	go func() {
		defer wg.Done()
		for !stop.Load() {
			_, _ = o.Position()
			_ = o.Latency()
			_ = o.Underruns()
		}
	}()

	samples := make([]float32, frames*channels)
	out := audioBufferList{count: 1}
	out.buffer.channels = channels
	out.buffer.bytes = uint32(len(samples) * 4)
	out.buffer.data = &samples[0]

	for i := range 2000 {
		stamp := pcmTimestamp{hostTime: pcmNow(), flags: auHostTimeValid}
		if status := renderPCM(id, nil, &stamp, 0, frames, &out); status != 0 {
			stop.Store(true)
			wg.Wait()
			t.Fatalf("renderPCM iteration %d: status = %d, want 0", i, status)
		}
	}

	stop.Store(true)
	wg.Wait()
}
