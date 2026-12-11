//go:build android || nsgoandroidhost

package android

import (
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

func TestMountCommitRecordsBatchLatency(t *testing.T) {
	rt := newFakeJavaTextRuntime()
	s := newTestAndroidSurface(rt, true)
	defer s.textRPC.close()

	monitor := engine.NewPerfMonitor()
	s.perf = &performance{monitor: monitor}

	// Clear the 4-frame warmup so RecordLatency retains samples.
	t0 := time.Now()
	for i := range 5 {
		monitor.RecordWork(time.Millisecond, true)
		monitor.Vsync(t0.Add(time.Duration(i+1)*16*time.Millisecond), 16*time.Millisecond)
	}

	b := &driver.MountBatch{
		Sent: time.Now().Add(-4 * time.Millisecond),
		Root: 1,
		Items: []driver.MountItem{
			{Kind: driver.ItemCreate, ID: 1, View: driver.KindView},
		},
	}
	s.MountCommit(0, b)

	snap := monitor.Snapshot()
	if snap.Latency.Mean < 3*time.Millisecond {
		t.Fatalf("recorded batch latency mean = %v, want >= 3ms", snap.Latency.Mean)
	}
}
