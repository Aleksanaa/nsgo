//go:build nsgodev

package dev

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/base"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/devtools"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestDevStateRoundTripAndHandoffOverHTTP(t *testing.T) {
	var (
		mu         sync.Mutex
		state      = map[string]json.RawMessage{}
		handoffCh  = make(chan string, 1)
		handoffAck = make(chan string, 1)
		stopServer = make(chan struct{})
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-NSGo-Token") != "state-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/_nsgo/state":
			switch r.Method {
			case http.MethodGet:
				mu.Lock()
				snap := make(map[string]json.RawMessage, len(state))
				for k, v := range state {
					snap[k] = append(json.RawMessage(nil), v...)
				}
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(snap)
			case http.MethodPost:
				var incoming map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				mu.Lock()
				for k, v := range incoming {
					state[k] = append(json.RawMessage(nil), v...)
				}
				mu.Unlock()
				w.WriteHeader(http.StatusNoContent)
			}
		case "/_nsgo/events":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher, _ := w.(http.Flusher)
			fmt.Fprint(w, "data: hello\n\n")
			if flusher != nil {
				flusher.Flush()
			}
			for {
				select {
				case id := <-handoffCh:
					fmt.Fprintf(w, "data: handoff %s\n\n", id)
					if flusher != nil {
						flusher.Flush()
					}
				case <-stopServer:
					return
				case <-r.Context().Done():
					return
				}
			}
		case "/_nsgo/handoff":
			handoffAck <- r.URL.Query().Get("id")
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer func() {
		close(stopServer)
		server.Close()
	}()

	prevToken := devtools.ServerToken
	devtools.ServerToken = "state-token"
	devtools.LoadState(nil)
	handoffMu.Lock()
	lastHandoff = ""
	handoffMu.Unlock()
	t.Cleanup(func() {
		devtools.ServerToken = prevToken
		devtools.SetStateWriter(nil, nil)
		devtools.LoadState(nil)
		handoffMu.Lock()
		lastHandoff = ""
		handoffMu.Unlock()
	})

	// Run 1: attach state writer and SSE listener, mutate DevKeep and Nav.
	startDevState(server.URL)
	go listenDev(server.URL, nil)

	root1 := core.NewRoot(core.RootOptions{Post: func(func()) {}})
	tab1 := core.NewSignal(root1, "home")
	core.DevKeep(root1, "tab", tab1)
	nav1 := base.NewNav(root1, "root")
	tab1.Set("billing")
	nav1.Push("invoices")
	nav1.Push("invoice-9")

	// Request a handoff flush over SSE; the ack must arrive only after state is posted.
	handoffCh <- "h1"
	select {
	case id := <-handoffAck:
		if id != "h1" {
			t.Fatalf("handoff ack id = %q, want h1", id)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for handoff ack")
	}
	root1.Dispose()

	// Run 2: clear local state and restore from the dev server.
	devtools.SetStateWriter(nil, nil)
	devtools.LoadState(nil)
	startDevState(server.URL)

	root2 := core.NewRoot(core.RootOptions{Post: func(func()) {}})
	defer root2.Dispose()
	tab2 := core.NewSignal(root2, "home")
	core.DevKeep(root2, "tab", tab2)
	nav2 := base.NewNav(root2, "root")
	if got := tab2.Get(); got != "billing" {
		t.Fatalf("restored tab = %q, want billing", got)
	}
	if got := nav2.Routes(); !slices.Equal(got, []string{"root", "invoices", "invoice-9"}) {
		t.Fatalf("restored nav = %v, want [root invoices invoice-9]", got)
	}
}

func TestDevReadySignalsOnceOnFirstViewBatch(t *testing.T) {
	var readyCalls atomic.Int32
	readyIDs := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-NSGo-Token") != "ready-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Path == "/_nsgo/ready" && r.Method == http.MethodPost {
			readyCalls.Add(1)
			readyIDs <- r.URL.Query().Get("id")
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()

	prevToken, prevApplied := devtools.ServerToken, driver.Applied
	devtools.ServerToken = "ready-token"
	var prevCalled atomic.Int32
	driver.Applied = func(*driver.MountBatch, time.Duration) { prevCalled.Add(1) }
	t.Cleanup(func() {
		devtools.ServerToken = prevToken
		driver.Applied = prevApplied
	})

	t.Setenv(devReadyEnv, "r7")
	startDevReady(server.URL)
	if _, ok := os.LookupEnv(devReadyEnv); ok {
		t.Fatal("NSGO_DEV_READY_ID was not unset from the environment")
	}

	// A batch with no ItemCreate (e.g., hidden app-only surface) must not trigger ready.
	driver.Apply(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemOpenSurface}}}, func(*driver.MountBatch) {})
	time.Sleep(50 * time.Millisecond)
	if n := readyCalls.Load(); n != 0 {
		t.Fatalf("non-view batch triggered ready %d times", n)
	}

	// The first batch with ItemCreate triggers ready once and chains previous Applied.
	driver.Apply(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemCreate}}}, func(*driver.MountBatch) {})
	driver.Apply(&driver.MountBatch{Items: []driver.MountItem{{Kind: driver.ItemCreate}}}, func(*driver.MountBatch) {})
	select {
	case id := <-readyIDs:
		if id != "r7" {
			t.Fatalf("ready id = %q, want r7", id)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for /_nsgo/ready")
	}
	time.Sleep(50 * time.Millisecond)
	if n := readyCalls.Load(); n != 1 {
		t.Fatalf("ready posted %d times, want 1", n)
	}
	if n := prevCalled.Load(); n != 3 {
		t.Fatalf("chained driver.Applied ran %d times, want 3", n)
	}
}

func TestDevMultiWindowStateSnapshotOverHTTP(t *testing.T) {
	var (
		mu         sync.Mutex
		state      = map[string]json.RawMessage{}
		handoffCh  = make(chan string, 1)
		handoffAck = make(chan string, 1)
		stopServer = make(chan struct{})
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-NSGo-Token") != "win-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		switch r.URL.Path {
		case "/_nsgo/state":
			switch r.Method {
			case http.MethodGet:
				mu.Lock()
				snap := make(map[string]json.RawMessage, len(state))
				for k, v := range state {
					snap[k] = append(json.RawMessage(nil), v...)
				}
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(snap)
			case http.MethodPost:
				var incoming map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
					http.Error(w, err.Error(), http.StatusBadRequest)
					return
				}
				mu.Lock()
				for k, v := range incoming {
					state[k] = append(json.RawMessage(nil), v...)
				}
				mu.Unlock()
				w.WriteHeader(http.StatusNoContent)
			}
		case "/_nsgo/events":
			w.Header().Set("Content-Type", "text/event-stream")
			flusher, _ := w.(http.Flusher)
			fmt.Fprint(w, "data: hello\n\n")
			if flusher != nil {
				flusher.Flush()
			}
			for {
				select {
				case id := <-handoffCh:
					fmt.Fprintf(w, "data: handoff %s\n\n", id)
					if flusher != nil {
						flusher.Flush()
					}
				case <-stopServer:
					return
				case <-r.Context().Done():
					return
				}
			}
		case "/_nsgo/handoff":
			handoffAck <- r.URL.Query().Get("id")
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer func() {
		close(stopServer)
		server.Close()
	}()

	prevToken := devtools.ServerToken
	devtools.ServerToken = "win-token"
	devtools.LoadState(nil)
	handoffMu.Lock()
	lastHandoff = ""
	handoffMu.Unlock()
	t.Cleanup(func() {
		devtools.ServerToken = prevToken
		devtools.SetStateWriter(nil, nil)
		devtools.LoadState(nil)
		handoffMu.Lock()
		lastHandoff = ""
		handoffMu.Unlock()
	})

	startDevState(server.URL)
	go listenDev(server.URL, nil)

	mainOpts := core.WindowOptions{Width: 800, Height: 600}
	root1 := core.NewRoot(core.RootOptions{Post: func(func()) {}, Windows: &mainOpts})
	tree1 := core.NewTree(root1, core.ApproxTextEngine{})
	tree1.Mount(core.AppRoot(func(cx *core.Scope) {
		cx.SetMainView(func(*core.Scope) core.Node { return core.View{} })
		cx.OpenWindow(core.WindowOptions{Key: "palette", Title: "Palette", Width: 240, Height: 320}, func(*core.Scope) core.Node {
			return core.View{}
		})
	}))
	_ = tree1.Commit()
	surfs1 := tree1.Surfaces()
	if len(surfs1) != 2 {
		t.Fatalf("run 1 surfaces = %d, want 2", len(surfs1))
	}
	wantMain := core.WindowFrame{X: 100, Y: 120, Width: 880, Height: 640, Move: true}
	wantPalette := core.WindowFrame{X: 1020, Y: 150, Width: 300, Height: 480, Move: true}
	surfs1[0].SetEnvironment(driver.Environment{WindowFrame: wantMain})
	surfs1[1].SetEnvironment(driver.Environment{WindowFrame: wantPalette, Maximized: true})

	handoffCh <- "h-win"
	select {
	case id := <-handoffAck:
		if id != "h-win" {
			t.Fatalf("handoff ack id = %q, want h-win", id)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for handoff ack")
	}
	root1.Dispose()

	// Simulated restart: clear in-memory state and reload from dev server.
	devtools.SetStateWriter(nil, nil)
	devtools.LoadState(nil)
	startDevState(server.URL)

	root2 := core.NewRoot(core.RootOptions{Post: func(func()) {}, Windows: &mainOpts})
	defer root2.Dispose()
	tree2 := core.NewTree(root2, core.ApproxTextEngine{})
	tree2.Mount(core.AppRoot(func(cx *core.Scope) {
		cx.SetMainView(func(*core.Scope) core.Node { return core.View{} })
		cx.OpenWindow(core.WindowOptions{Key: "palette", Title: "Palette", Width: 240, Height: 320}, func(*core.Scope) core.Node {
			return core.View{}
		})
	}))
	batch := tree2.Commit()
	if batch == nil {
		t.Fatal("run 2 commit returned nil batch")
	}
	var opened []*driver.SurfaceConfig
	for i := range batch.Items {
		if batch.Items[i].Kind == driver.ItemOpenSurface {
			opened = append(opened, batch.Items[i].Surface())
		}
	}
	if len(opened) != 2 {
		t.Fatalf("run 2 opened surfaces = %d, want 2", len(opened))
	}
	if opened[1].Frame != wantPalette || !opened[1].Maximized {
		t.Fatalf("restored secondary window = %+v, want frame %+v maximized=true", opened[1], wantPalette)
	}
}

func TestDevStateDeletePropagatesToServer(t *testing.T) {
	var (
		mu    sync.Mutex
		state = map[string]json.RawMessage{}
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-NSGo-Token") != "del-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.URL.Path != "/_nsgo/state" {
			return
		}
		switch r.Method {
		case http.MethodGet:
			mu.Lock()
			snap := make(map[string]json.RawMessage, len(state))
			for k, v := range state {
				snap[k] = append(json.RawMessage(nil), v...)
			}
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(snap)
		case http.MethodPost:
			var incoming map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&incoming); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			for k, v := range incoming {
				state[k] = append(json.RawMessage(nil), v...)
			}
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		case http.MethodDelete:
			var keys []string
			if err := json.NewDecoder(r.Body).Decode(&keys); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			mu.Lock()
			for _, k := range keys {
				delete(state, k)
			}
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer server.Close()

	prevToken := devtools.ServerToken
	devtools.ServerToken = "del-token"
	devtools.LoadState(nil)
	t.Cleanup(func() {
		devtools.ServerToken = prevToken
		devtools.SetStateWriter(nil, nil)
		devtools.LoadState(nil)
	})

	startDevState(server.URL)
	root := core.NewRoot(core.RootOptions{Post: func(func()) {}})
	defer root.Dispose()
	c1 := root.Child()
	nav1 := base.NewNav(c1, "a")
	nav1.Push("b")
	devtools.FlushState()

	mu.Lock()
	before := len(state)
	mu.Unlock()
	if before != 1 {
		t.Fatalf("server keys while nav is live = %d, want 1", before)
	}

	c1.Dispose()
	devtools.FlushState()

	mu.Lock()
	after := len(state)
	mu.Unlock()
	if after != 0 {
		t.Fatalf("server keys after nav disposal = %d (%v), want 0", after, state)
	}
}

// stateServer is a /_nsgo/state endpoint that stores and deletes what it takes and answers each POST or DELETE with what fail returns for it: 0 to take the body, a status to refuse it, or -1 to close the connection unanswered.
func stateServer(t *testing.T, fail func(n int, body []byte) int) (url string, stored func() map[string]json.RawMessage, posts *atomic.Int32) {
	t.Helper()
	var (
		mu    sync.Mutex
		state = map[string]json.RawMessage{}
		count atomic.Int32
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/_nsgo/state" || r.Method != http.MethodPost && r.Method != http.MethodDelete {
			http.NotFound(w, r)
			return
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read body: %v", err)
			return
		}
		if len(body) > devStateLimit {
			t.Errorf("posted %d bytes, over devStateLimit", len(body))
		}
		switch code := fail(int(count.Add(1)), body); code {
		case 0:
		case -1:
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Errorf("hijack: %v", err)
				return
			}
			conn.Close()
			return
		default:
			http.Error(w, "refused", code)
			return
		}
		if r.Method == http.MethodDelete {
			var keys []string
			if err := json.Unmarshal(body, &keys); err != nil {
				t.Errorf("invalid DELETE JSON: %v", err)
			}
			mu.Lock()
			for _, k := range keys {
				delete(state, k)
			}
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
			return
		}
		var incoming map[string]json.RawMessage
		if err := json.Unmarshal(body, &incoming); err != nil {
			t.Errorf("invalid state JSON: %v", err)
			http.Error(w, "invalid state JSON", http.StatusBadRequest)
			return
		}
		mu.Lock()
		maps.Copy(state, incoming)
		mu.Unlock()
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	return server.URL, func() map[string]json.RawMessage {
		mu.Lock()
		defer mu.Unlock()
		return maps.Clone(state)
	}, &count
}

// captureLog collects what the package logs until the test ends.
func captureLog(t *testing.T) func() string {
	var (
		mu  sync.Mutex
		buf bytes.Buffer
	)
	prevOut, prevFlags := log.Writer(), log.Flags()
	log.SetOutput(writerFunc(func(p []byte) (int, error) {
		mu.Lock()
		defer mu.Unlock()
		return buf.Write(p)
	}))
	log.SetFlags(0)
	t.Cleanup(func() {
		log.SetOutput(prevOut)
		log.SetFlags(prevFlags)
	})
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		return buf.String()
	}
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func TestDevStateWriterResendsABatchTheServerDidNotTake(t *testing.T) {
	for _, tc := range []struct {
		name string
		fail int
	}{
		{"status 500", http.StatusInternalServerError},
		{"closed connection", -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			logged := captureLog(t)
			url, stored, _ := stateServer(t, func(n int, _ []byte) int {
				if n == 1 {
					return tc.fail
				}
				return 0
			})
			w := &devStateWriter{server: url, wake: make(chan struct{}, 1)}
			w.write("tab", json.RawMessage(`"billing"`))
			w.write("nsgo:nav:string#0", json.RawMessage(`["root","invoices"]`))
			if w.flush() {
				t.Fatal("flush reported success for a refused POST")
			}
			// A write made after the failed POST wins over the requeued value.
			w.write("tab", json.RawMessage(`"settings"`))
			if !w.flush() {
				t.Fatal("second flush failed")
			}
			want := map[string]json.RawMessage{"tab": json.RawMessage(`"settings"`), "nsgo:nav:string#0": json.RawMessage(`["root","invoices"]`)}
			if got := stored(); !maps.EqualFunc(got, want, func(a, b json.RawMessage) bool { return bytes.Equal(a, b) }) {
				t.Fatalf("stored = %s, want %s", got, want)
			}
			if n := strings.Count(logged(), "saving state for the next restart failed"); n != 1 {
				t.Fatalf("logged the failure %d times, want 1:\n%s", n, logged())
			}
		})
	}
}

func TestDevStateWriterRetriesInTheBackground(t *testing.T) {
	captureLog(t)
	url, stored, posts := stateServer(t, func(n int, _ []byte) int {
		if n <= 2 {
			return http.StatusServiceUnavailable
		}
		return 0
	})
	w := &devStateWriter{server: url, wake: make(chan struct{}, 1)}
	go w.run()
	w.write("tab", json.RawMessage(`"billing"`))
	deadline := time.Now().Add(5 * time.Second)
	for string(stored()["tab"]) != `"billing"` {
		if time.Now().After(deadline) {
			t.Fatalf("state never reached the server after %d POSTs", posts.Load())
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestDevStateWriterKeepsKeysBesideAnOversizedOne(t *testing.T) {
	logged := captureLog(t)
	url, stored, _ := stateServer(t, func(int, []byte) int { return 0 })
	w := &devStateWriter{server: url, wake: make(chan struct{}, 1)}
	huge, _ := json.Marshal(strings.Repeat("x", devStateLimit))
	half, _ := json.Marshal(strings.Repeat("y", devStateLimit/2))
	w.write("document", huge)
	w.write("half1", half)
	w.write("half2", half)
	w.write("tab", json.RawMessage(`"billing"`))
	w.write("nsgo:win:main", json.RawMessage(`{"frame":{"Width":800}}`))
	if !w.flush() {
		t.Fatal("flush failed")
	}
	got := stored()
	if _, ok := got["document"]; ok {
		t.Fatal("the oversized key was posted")
	}
	for _, k := range []string{"half1", "half2", "tab", "nsgo:win:main"} {
		if _, ok := got[k]; !ok {
			t.Fatalf("key %q beside the oversized one was not stored; stored %d keys", k, len(got))
		}
	}
	if !strings.Contains(logged(), `not keeping state "document" across restarts`) {
		t.Fatalf("the oversized key was not reported by name:\n%s", logged())
	}
	// Writing it again does not log it again.
	w.write("document", append(huge[:len(huge)-1:len(huge)-1], 'z', '"'))
	w.flush()
	if n := strings.Count(logged(), `"document"`); n != 1 {
		t.Fatalf("reported the oversized key %d times, want 1", n)
	}
}

func TestDevStateHandoffFlushRetriesBeforeAcknowledging(t *testing.T) {
	captureLog(t)
	url, stored, _ := stateServer(t, func(n int, _ []byte) int {
		if n == 1 {
			return http.StatusBadGateway
		}
		return 0
	})
	w := &devStateWriter{server: url, wake: make(chan struct{}, 1)}
	w.write("tab", json.RawMessage(`"billing"`))
	w.flushForHandoff()
	if got := string(stored()["tab"]); got != `"billing"` {
		t.Fatalf("stored tab = %q after the handoff flush, want \"billing\"", got)
	}
}

func TestDevStateWriterResendsADeletionTheServerDidNotTake(t *testing.T) {
	captureLog(t)
	url, stored, _ := stateServer(t, func(n int, _ []byte) int {
		if n == 2 {
			return http.StatusInternalServerError
		}
		return 0
	})
	w := &devStateWriter{server: url, wake: make(chan struct{}, 1)}
	w.write("nsgo:win:a#0", json.RawMessage(`{"frame":{"Width":800}}`))
	w.write("nsgo:win:b#0", json.RawMessage(`{"frame":{"Width":600}}`))
	if !w.flush() {
		t.Fatal("first flush failed")
	}
	w.write("nsgo:win:a#0", nil)
	w.write("nsgo:win:b#0", nil)
	if w.flush() {
		t.Fatal("flush reported success for a refused DELETE")
	}
	// A write made after the failed DELETE wins over the requeued deletion.
	w.write("nsgo:win:b#0", json.RawMessage(`{"frame":{"Width":700}}`))
	if !w.flush() {
		t.Fatal("third flush failed")
	}
	want := map[string]json.RawMessage{"nsgo:win:b#0": json.RawMessage(`{"frame":{"Width":700}}`)}
	if got := stored(); !maps.EqualFunc(got, want, func(a, b json.RawMessage) bool { return bytes.Equal(a, b) }) {
		t.Fatalf("stored = %s, want %s", got, want)
	}
}
