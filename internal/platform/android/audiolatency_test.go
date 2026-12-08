package android

import (
	"os"
	"regexp"
	"strconv"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/testhost"
)

func TestAudioLatencyReadsAnswerUnknownWithoutReachingJava(t *testing.T) {
	b := &driver.MountBatch{Items: []driver.MountItem{
		{Kind: driver.ItemAudio, Count: 4, Payload: &driver.AudioRequest{Command: driver.AudioReadLatency}},
		{Kind: driver.ItemAudio, Count: 0, Payload: &driver.AudioRequest{Command: driver.AudioObserve}},
		{Kind: driver.ItemAudio, Count: 5, Payload: &driver.AudioRequest{Command: driver.AudioPlay}},
	}}
	var answers []driver.Event
	out := withoutAudioLatencyReads(b, func(ev driver.Event) { answers = append(answers, ev) })
	if len(out.Items) != 1 || out.Items[0].Count != 5 || len(b.Items) != 3 {
		t.Fatalf("batch after the latency read = %+v, given %+v", out.Items, b.Items)
	}
	if len(answers) != 1 || answers[0].Kind != driver.EventAudio || answers[0].Count != 4 {
		t.Fatalf("answers = %+v", answers)
	}
	if e, _ := answers[0].Data.(*driver.AudioEvent); e == nil || e.Phase != driver.AudioLatency || e.Latency != 0 {
		t.Fatalf("latency answer = %+v, want an unknown AudioLatency", answers[0].Data)
	}
	if got := withoutAudioLatencyReads(out, func(driver.Event) { t.Fatal("answered a batch without a latency read") }); got != out {
		t.Fatal("a batch without latency reads was copied")
	}
}

func TestAudioEnvironmentTailAndCapabilities(t *testing.T) {
	for _, c := range []struct {
		tail []byte
		want bool
	}{{nil, false}, {[]byte{0}, false}, {[]byte{1}, true}} {
		r := reader{c.tail}
		if got := readAudioEnvironmentTail(&r); got != c.want || len(r.buf) != 0 {
			t.Errorf("tail %v: got %v, want %v", c.tail, got, c.want)
		}
	}
	testhost.RequireSource(t)
	protocol, err := os.ReadFile("java/dev/oneo/nsgo/Protocol.java")
	if err != nil {
		t.Fatal(err)
	}
	if m := regexp.MustCompile(`static final int CAP_AUDIO_EVENTS = (\d+);`).FindSubmatch(protocol); m == nil || string(m[1]) != strconv.Itoa(capAudioEvents) {
		t.Errorf("Protocol.java CAP_AUDIO_EVENTS = %q, want %d", m, capAudioEvents)
	}
}
