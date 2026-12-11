//go:build nsgodev

package dev

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
	"net/url"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/nsgo-dev/nsgo/internal/devtools"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

const devReadyEnv = "NSGO_DEV_READY_ID"

// startDevState loads any state saved by an earlier run in this nsgo dev
// session and starts pushing updates back to the dev server.
func startDevState(server string) {
	if resp, err := devtools.Fetch("GET", server+"/_nsgo/state", "", nil); err == nil {
		var saved map[string]json.RawMessage
		if resp.StatusCode == 200 {
			_ = json.NewDecoder(resp.Body).Decode(&saved)
		}
		resp.Body.Close()
		if len(saved) > 0 {
			devtools.LoadState(saved)
		}
	}
	w := &devStateWriter{
		server: server,
		wake:   make(chan struct{}, 1),
	}
	go w.run()
	devtools.SetStateWriter(w.write, w.flushForHandoff)
}

// devStateLimit is the most one /_nsgo/state POST may carry, as the dev server's devStateLimit (cmd/nsgo/dev.go).
const devStateLimit = 4 << 20

type devStateWriter struct {
	server string
	wake   chan struct{}

	sendMu   sync.Mutex
	failing  bool            // a request failed and none has succeeded since, so its failure is logged once; guarded by sendMu
	tooLarge map[string]bool // keys already logged as over devStateLimit; guarded by sendMu

	mu      sync.Mutex
	pending map[string]json.RawMessage
	deleted map[string]struct{}
}

func (w *devStateWriter) write(key string, raw json.RawMessage) {
	w.mu.Lock()
	if len(raw) == 0 {
		delete(w.pending, key)
		if w.deleted == nil {
			w.deleted = map[string]struct{}{}
		}
		w.deleted[key] = struct{}{}
	} else {
		delete(w.deleted, key)
		if w.pending == nil {
			w.pending = map[string]json.RawMessage{}
		}
		w.pending[key] = raw
	}
	w.mu.Unlock()
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

// run sends writes 50 ms after the first of a burst, and sends again what the server did not take, waiting longer each time up to 5 s, until it does.
func (w *devStateWriter) run() {
	for range w.wake {
		time.Sleep(50 * time.Millisecond)
		for delay := 250 * time.Millisecond; !w.flush(); delay = min(2*delay, 5*time.Second) {
			time.Sleep(delay)
		}
	}
}

// flushForHandoff sends the pending writes before a restart, trying three times within the 300 ms the dev server waits for the handoff's acknowledgement.
func (w *devStateWriter) flushForHandoff() {
	for delay := 50 * time.Millisecond; !w.flush() && delay <= 100*time.Millisecond; delay *= 2 {
		time.Sleep(delay)
	}
}

// flush sends the pending deletions, then the pending writes in bodies of at most devStateLimit, and reports whether all of them reached the server. What the server did not take goes back to be sent again, unless the key was written or deleted since; a key that alone is over the limit is logged and dropped, so it never holds back the keys beside it.
func (w *devStateWriter) flush() bool {
	w.sendMu.Lock()
	defer w.sendMu.Unlock()
	w.mu.Lock()
	batch := w.pending
	w.pending = nil
	deleted := w.deleted
	w.deleted = nil
	w.mu.Unlock()
	if len(deleted) > 0 {
		body, _ := json.Marshal(slices.Sorted(maps.Keys(deleted)))
		if err := w.send("DELETE", body); err != nil {
			w.requeue(batch, slices.Collect(maps.Keys(batch)), deleted)
			return false
		}
	}
	if len(batch) == 0 {
		return true
	}
	bodies, unsent := w.stateBodies(batch)
	for i, body := range bodies {
		if err := w.send("POST", body); err != nil {
			w.requeue(batch, slices.Concat(unsent[i:]...), nil)
			return false
		}
	}
	return true
}

// requeue puts back the writes of batch to keys, and the deletions of deleted, that the server did not take, unless the key was written or deleted since.
func (w *devStateWriter) requeue(batch map[string]json.RawMessage, keys []string, deleted map[string]struct{}) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for _, k := range keys {
		if _, newer := w.pending[k]; newer {
			continue
		}
		if _, newer := w.deleted[k]; newer {
			continue
		}
		if w.pending == nil {
			w.pending = map[string]json.RawMessage{}
		}
		w.pending[k] = batch[k]
	}
	for k := range deleted {
		if _, newer := w.pending[k]; newer {
			continue
		}
		if w.deleted == nil {
			w.deleted = map[string]struct{}{}
		}
		w.deleted[k] = struct{}{}
	}
}

// stateBodies encodes batch as JSON objects of at most devStateLimit bytes each, in key order, with the keys each holds. A key whose entry alone is over the limit, or whose value is not valid JSON, is logged once and left out.
func (w *devStateWriter) stateBodies(batch map[string]json.RawMessage) (bodies [][]byte, keys [][]string) {
	var body []byte
	var held []string
	for _, k := range slices.Sorted(maps.Keys(batch)) {
		one, err := json.Marshal(map[string]json.RawMessage{k: batch[k]})
		if err == nil && len(one) > devStateLimit {
			err = fmt.Errorf("%d bytes of JSON, over the %d the dev server keeps", len(one), devStateLimit)
		}
		if err != nil {
			if !w.tooLarge[k] {
				if w.tooLarge == nil {
					w.tooLarge = map[string]bool{}
				}
				w.tooLarge[k] = true
				log.Printf("nsgo dev: not keeping state %q across restarts: %v", k, err)
			}
			continue
		}
		entry := one[1 : len(one)-1]
		if len(held) > 0 && len(body)+1+len(entry)+1 > devStateLimit {
			bodies, keys = append(bodies, append(body, '}')), append(keys, held)
			body, held = nil, nil
		}
		if len(held) == 0 {
			body = append(body, '{')
		} else {
			body = append(body, ',')
		}
		body = append(body, entry...)
		held = append(held, k)
	}
	if len(held) > 0 {
		bodies, keys = append(bodies, append(body, '}')), append(keys, held)
	}
	return bodies, keys
}

// send sends one request to /_nsgo/state, failing when the server does not answer it with a 2xx status, and logs the first failure after a success.
func (w *devStateWriter) send(method string, body []byte) error {
	err := func() error {
		resp, err := devtools.Fetch(method, w.server+"/_nsgo/state", "application/json", bytes.NewReader(body))
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode > 299 {
			msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			return fmt.Errorf("%s: %s", resp.Status, strings.TrimSpace(string(msg)))
		}
		return nil
	}()
	if err != nil && !w.failing {
		log.Printf("nsgo dev: saving state for the next restart failed, retrying: %v", err)
	}
	w.failing = err != nil
	return err
}

var (
	handoffMu   sync.Mutex
	lastHandoff string
)

// ackHandoff flushes any pending dev state writes and acknowledges a restart
// handoff request once per ID.
func ackHandoff(server, id string) {
	if id == "" {
		return
	}
	handoffMu.Lock()
	if id == lastHandoff {
		handoffMu.Unlock()
		return
	}
	lastHandoff = id
	handoffMu.Unlock()

	devtools.FlushState()
	if resp, err := devtools.Fetch("POST", server+"/_nsgo/handoff?id="+url.QueryEscape(id), "", nil); err == nil {
		resp.Body.Close()
	}
}

// startDevReady notifies the dev server once this process applies its first
// visible view batch, allowing nsgo dev to overlap the old and new windows
// without a gap.
func startDevReady(server string) {
	id := os.Getenv(devReadyEnv)
	os.Unsetenv(devReadyEnv)
	if id == "" {
		return
	}
	var once sync.Once
	prev := driver.Applied
	driver.Applied = func(b *driver.MountBatch, took time.Duration) {
		if prev != nil {
			prev(b, took)
		}
		if batchHasView(b) {
			once.Do(func() {
				go func() {
					if resp, err := devtools.Fetch("POST", server+"/_nsgo/ready?id="+url.QueryEscape(id), "", nil); err == nil {
						resp.Body.Close()
					}
				}()
			})
		}
	}
}

func batchHasView(b *driver.MountBatch) bool {
	if b == nil {
		return false
	}
	for i := range b.Items {
		if b.Items[i].Kind == driver.ItemCreate {
			return true
		}
	}
	return false
}
