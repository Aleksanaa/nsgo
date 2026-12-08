package android

import (
	"slices"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// withoutAudioLatencyReads answers each AudioReadLatency in b at once with an unknown latency, through dispatch, strips AudioObserve (which travels as extAudioObserve on capable runtimes), and returns b without them, a copy when it had any, as a test's observer may hold b. Android has no public API for the output route's latency (AudioTrack.getLatency is hidden), and Audio.java takes neither command in a mount batch: an unknown audio command would drop the batch.
func withoutAudioLatencyReads(b *driver.MountBatch, dispatch func(driver.Event)) *driver.MountBatch {
	skip := func(it driver.MountItem) bool {
		if it.Kind != driver.ItemAudio || it.Audio() == nil {
			return false
		}
		cmd := it.Audio().Command
		return cmd == driver.AudioReadLatency || cmd == driver.AudioObserve
	}
	if !slices.ContainsFunc(b.Items, skip) {
		return b
	}
	for _, it := range b.Items {
		if it.Kind == driver.ItemAudio && it.Audio() != nil && it.Audio().Command == driver.AudioReadLatency {
			dispatch(driver.Event{Kind: driver.EventAudio, Count: it.Count, Data: &driver.AudioEvent{Phase: driver.AudioLatency}})
		}
	}
	out := *b
	out.Items = slices.DeleteFunc(slices.Clone(b.Items), skip)
	return &out
}
