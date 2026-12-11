package imageload

import (
	"bytes"
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

func TestConcurrentLoadsShareOneFetch(t *testing.T) {
	var hits atomic.Int32
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		<-release
		w.Write([]byte("png-bytes"))
	}))
	defer srv.Close()
	src := core.Src(srv.URL + "/a.png")
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if data, err := Load(context.Background(), src, nil); err != nil || string(data) != "png-bytes" {
				t.Errorf("Load = %q, %v", data, err)
			}
		})
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if hits.Load() != 1 {
		t.Fatalf("fetched %d times, want once", hits.Load())
	}
	if _, err := Load(context.Background(), src, nil); err != nil || hits.Load() != 1 {
		t.Fatalf("a cached load fetched again (%d) or failed: %v", hits.Load(), err)
	}
}

func TestDataURIAndCancel(t *testing.T) {
	data, err := Load(context.Background(), core.Src("data:image/png;base64,aGk="), nil)
	if err != nil || string(data) != "hi" {
		t.Fatalf("data URI = %q, %v", data, err)
	}
	block := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-block:
		case <-r.Context().Done():
		}
	}))
	defer srv.Close()
	defer close(block)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if _, err := Load(ctx, core.Src(srv.URL+"/slow.png"), nil); err == nil {
		t.Fatal("a cancelled load succeeded")
	}
}

// A load right after the only waiter of a fetch cancelled it, as a canvas cache evicting and drawing a source again does, fetches anew instead of joining the cancelled fetch, and the cancelled fetch, returning later, leaves the new one in flight.
func TestLoadAfterCancelFetchesAnew(t *testing.T) {
	saved := HTTP
	defer func() { HTTP = saved }()
	var hits atomic.Int32
	first, second := make(chan struct{}), make(chan struct{})
	HTTP = func(ctx context.Context, url string, header Header, progress Progress) (*Response, error) {
		switch hits.Add(1) {
		case 1:
			<-first
			return nil, ctx.Err()
		default:
			<-second
			return &Response{Status: 200, Body: []byte("png-bytes")}, nil
		}
	}
	src := core.Src("https://example.invalid/load-after-cancel.png")
	waitFor := func(what string, ok func() bool) {
		t.Helper()
		for deadline := time.Now().Add(5 * time.Second); !ok(); time.Sleep(time.Millisecond) {
			if time.Now().After(deadline) {
				t.Fatal(what)
			}
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancelled := make(chan error, 1)
	go func() {
		_, err := Load(ctx, src, nil)
		cancelled <- err
	}()
	waitFor("the first fetch did not start", func() bool { return hits.Load() == 1 })
	mu.Lock()
	old := inflight[src.URI]
	mu.Unlock()
	cancel()
	if err := <-cancelled; err != context.Canceled {
		t.Fatalf("cancelled Load = %v", err)
	}
	type result struct {
		data []byte
		err  error
	}
	results := make(chan result, 2)
	load := func() {
		data, err := Load(context.Background(), src, nil)
		results <- result{data, err}
	}
	go load()
	waitFor("a load after a cancel joined the cancelled fetch", func() bool { return hits.Load() == 2 })
	close(first)
	<-old.done
	mu.Lock()
	current := inflight[src.URI]
	mu.Unlock()
	if current == nil || current == old {
		t.Fatal("the cancelled fetch's end dropped the new fetch")
	}
	go load()
	time.Sleep(20 * time.Millisecond)
	close(second)
	for range 2 {
		if r := <-results; r.err != nil || string(r.data) != "png-bytes" {
			t.Fatalf("Load = %q, %v", r.data, r.err)
		}
	}
	if n := hits.Load(); n != 2 {
		t.Fatalf("fetched %d times, want 2", n)
	}
}

func TestInfoKeepsTheBytesForViews(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Write([]byte("abc"))
	}))
	defer srv.Close()
	it := &driver.MountItem{Kind: driver.ItemImageInfo, Count: 7, Payload: &driver.ImageConfig{Source: core.Src(srv.URL + "/b.png")}}
	ev := Info(it, func(data []byte) (driver.Size, error) {
		return driver.Size{Width: driver.Points(len(data)), Height: 1}, nil
	})
	if ev.Kind != driver.EventImageInfo || ev.Count != 7 || ev.Size != (driver.Size{Width: 3, Height: 1}) || ev.Text != "" {
		t.Fatalf("Info = %+v", ev)
	}
	if data, err := Load(context.Background(), it.Image().Source, nil); err != nil || string(data) != "abc" || hits.Load() != 1 {
		t.Fatalf("a view's load after Info = %q, %v, after %d fetches", data, err, hits.Load())
	}
	if ev := Info(&driver.MountItem{Count: 8, Payload: &driver.ImageConfig{}}, nil); ev.Count != 8 || ev.Text == "" {
		t.Fatalf("Info of no source = %+v, want an error", ev)
	}
}

func isolatedCache(t *testing.T) {
	t.Helper()
	mu.Lock()
	saved := cache
	cache = newLRU(driver.DefaultImageCacheLimit)
	mu.Unlock()
	t.Cleanup(func() {
		mu.Lock()
		cache = saved
		mu.Unlock()
	})
}

func TestCacheBudgetLRUKeepAndClamping(t *testing.T) {
	isolatedCache(t)
	savedHTTP := HTTP
	defer func() { HTTP = savedHTTP }()

	fetches := map[string]int{}
	var fetchMu sync.Mutex
	payloads := map[string][]byte{
		"https://example.invalid/a.png": make([]byte, 100),
		"https://example.invalid/b.png": make([]byte, 100),
		"https://example.invalid/c.png": make([]byte, 100),
		"https://example.invalid/big":   make([]byte, 300),
	}
	HTTP = func(ctx context.Context, url string, header Header, progress Progress) (*Response, error) {
		fetchMu.Lock()
		fetches[url]++
		fetchMu.Unlock()
		return &Response{Status: 200, Body: payloads[url]}, nil
	}
	load := func(u string) {
		t.Helper()
		if _, err := Load(context.Background(), core.Src(u), nil); err != nil {
			t.Fatalf("Load(%s): %v", u, err)
		}
	}

	if got := CacheLimit(); got != driver.DefaultImageCacheLimit {
		t.Fatalf("default CacheLimit = %d, want %d", got, driver.DefaultImageCacheLimit)
	}

	// Budget 250 bytes: holds 2 x 100B images, evicts LRU on the 3rd.
	SetCacheLimit(250)
	load("https://example.invalid/a.png")
	load("https://example.invalid/b.png")
	// Touch a.png so b.png becomes LRU.
	load("https://example.invalid/a.png")
	if fetches["https://example.invalid/a.png"] != 1 {
		t.Fatalf("a.png fetched %d times, want 1", fetches["https://example.invalid/a.png"])
	}
	load("https://example.invalid/c.png")
	if got := UnkeptCacheSize(); got != 200 {
		t.Fatalf("UnkeptCacheSize = %d, want 200", got)
	}
	// a.png and c.png should be cached; b.png should have been evicted.
	load("https://example.invalid/a.png")
	load("https://example.invalid/c.png")
	if fetches["https://example.invalid/a.png"] != 1 || fetches["https://example.invalid/c.png"] != 1 {
		t.Fatalf("MRU entries were evicted: fetches=%v", fetches)
	}
	load("https://example.invalid/b.png")
	if fetches["https://example.invalid/b.png"] != 2 {
		t.Fatalf("LRU entry b.png was not evicted: fetches=%v", fetches)
	}

	// Unkept entry larger than budget is not cached.
	load("https://example.invalid/big")
	load("https://example.invalid/big")
	if fetches["https://example.invalid/big"] != 2 {
		t.Fatalf("oversized unkept entry was cached: fetches=%v", fetches)
	}

	// Keep pins entries out of budget even when larger than the limit.
	ownerA, ownerB := new(int), new(int)
	Keep(ownerA, "https://example.invalid/big")
	Keep(ownerB, "https://example.invalid/big")
	load("https://example.invalid/big")
	load("https://example.invalid/big")
	if fetches["https://example.invalid/big"] != 3 {
		t.Fatalf("kept big entry was not cached: fetches=%v", fetches)
	}
	if CacheSize() != UnkeptCacheSize()+300 {
		t.Fatalf("CacheSize=%d UnkeptCacheSize=%d, want diff 300", CacheSize(), UnkeptCacheSize())
	}

	// Lowering the budget immediately evicts unkept entries down to the new budget while keeping pinned entries.
	SetCacheLimit(100)
	if UnkeptCacheSize() != 100 || CacheSize() != 400 {
		t.Fatalf("after shrinking to 100: unkept=%d total=%d", UnkeptCacheSize(), CacheSize())
	}

	// Negative budget clamps to 0, evicting all unkept entries while keeping pinned entries.
	SetCacheLimit(-42)
	if CacheLimit() != 0 {
		t.Fatalf("negative limit = %d, want 0", CacheLimit())
	}
	if UnkeptCacheSize() != 0 || CacheSize() != 300 {
		t.Fatalf("after zero limit: unkept=%d total=%d", UnkeptCacheSize(), CacheSize())
	}

	// Zero budget prevents caching new unkept entries.
	beforeA := fetches["https://example.invalid/a.png"]
	load("https://example.invalid/a.png")
	load("https://example.invalid/a.png")
	if fetches["https://example.invalid/a.png"] != beforeA+2 {
		t.Fatalf("zero budget cached unkept entry: fetches=%v", fetches)
	}

	// Releasing ownerA leaves ownerB's pin intact; releasing ownerB trims big immediately.
	ReleaseOwner(ownerA)
	if CacheSize() != 300 {
		t.Fatalf("big evicted while ownerB still kept it: total=%d", CacheSize())
	}
	Release(ownerB, "https://example.invalid/big")
	if CacheSize() != 0 || UnkeptCacheSize() != 0 {
		t.Fatalf("released big not trimmed at limit 0: total=%d unkept=%d", CacheSize(), UnkeptCacheSize())
	}
}

func TestTrimDropsUnkeptAndPreservesLimitAndKept(t *testing.T) {
	isolatedCache(t)
	SetCacheLimit(1024)
	owner := new(int)
	Keep(owner, "kept")
	mu.Lock()
	cache.put("kept", make([]byte, 200), nil, false)
	cache.put("a", make([]byte, 100), nil, false)
	cache.put("b", make([]byte, 150), nil, false)
	mu.Unlock()
	if UnkeptCacheSize() != 250 || CacheSize() != 450 {
		t.Fatalf("before Trim: unkept=%d total=%d", UnkeptCacheSize(), CacheSize())
	}
	Trim()
	if CacheLimit() != 1024 {
		t.Fatalf("Trim changed CacheLimit to %d, want 1024", CacheLimit())
	}
	if UnkeptCacheSize() != 0 || CacheSize() != 200 {
		t.Fatalf("after Trim: unkept=%d total=%d, want 0 and 200", UnkeptCacheSize(), CacheSize())
	}
}

type chunkCancelReader struct {
	reads   int
	cancel  context.CancelFunc
	payload []byte
	pos     int
}

func (r *chunkCancelReader) Read(p []byte) (int, error) {
	r.reads++
	if r.pos >= len(r.payload) {
		return 0, io.EOF
	}
	n := copy(p, r.payload[r.pos:])
	r.pos += n
	if r.reads == 1 && r.cancel != nil {
		r.cancel()
	}
	return n, nil
}

func TestFileReadRespectsCancellationAndProgress(t *testing.T) {
	isolatedCache(t)

	// 1. Mid-read cancellation stops reading after the first chunk and suppresses progress after cancel.
	ctx, cancel := context.WithCancel(context.Background())
	payload := bytes.Repeat([]byte("a"), fileReadChunk*3+17)
	cr := &chunkCancelReader{cancel: cancel, payload: payload}
	var cancelledProgress int
	if _, err := readContext(ctx, cr, int64(len(payload)), func(loaded, total int64) {
		cancelledProgress++
	}); !errors.Is(err, context.Canceled) {
		t.Fatalf("readContext cancelled err = %v, want context.Canceled", err)
	}
	if cr.reads != 1 {
		t.Fatalf("readContext performed %d reads after cancel on chunk 1, want 1", cr.reads)
	}
	if cancelledProgress != 0 {
		t.Fatalf("readContext reported progress %d times after cancel, want 0", cancelledProgress)
	}

	// 2. Local file: load reports progress across chunks and returns exact bytes.
	dir := t.TempDir()
	bigPath := filepath.Join(dir, "big.bin")
	if err := os.WriteFile(bigPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	fileURI := driver.CanonicalFileURL(bigPath, runtime.GOOS == "windows")
	var progressCalls int
	var lastLoaded, lastTotal int64
	got, err := Load(context.Background(), core.Src(fileURI), func(loaded, total int64) {
		if loaded < lastLoaded {
			t.Errorf("progress went backwards: %d < %d", loaded, lastLoaded)
		}
		progressCalls++
		lastLoaded, lastTotal = loaded, total
	})
	if err != nil {
		t.Fatalf("Load(file) err = %v", err)
	}
	if !bytes.Equal(got, payload) {
		t.Fatalf("Load(file) returned %d bytes, want %d", len(got), len(payload))
	}
	if progressCalls < 2 || lastLoaded != int64(len(payload)) || lastTotal != int64(len(payload)) {
		t.Fatalf("progress = (%d calls, %d/%d), want >=2 calls ending at %d/%d", progressCalls, lastLoaded, lastTotal, len(payload), len(payload))
	}

	// 3. Pre-cancelled file: load returns immediately without starting a fetch or polluting the LRU cache.
	otherPath := filepath.Join(dir, "other.bin")
	if err := os.WriteFile(otherPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	otherURI := driver.CanonicalFileURL(otherPath, runtime.GOOS == "windows")
	beforeSize := CacheSize()
	cancelledCtx, cancelNow := context.WithCancel(context.Background())
	cancelNow()
	if _, err := Load(cancelledCtx, core.Src(otherURI), nil); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Load(file) err = %v, want context.Canceled", err)
	}
	mu.Lock()
	_, stillInflight := inflight[otherURI]
	mu.Unlock()
	if stillInflight {
		t.Fatal("pre-cancelled Load started an in-flight fetch")
	}
	if gotSize := CacheSize(); gotSize != beforeSize {
		t.Fatalf("cancelled file load polluted LRU cache: size %d -> %d", beforeSize, gotSize)
	}

	// 4. Empty file reads cleanly without retaining a large backing buffer.
	emptyPath := filepath.Join(dir, "empty.bin")
	if err := os.WriteFile(emptyPath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	emptyData, err := readFile(context.Background(), emptyPath, nil)
	if err != nil || len(emptyData) != 0 || cap(emptyData) != 0 {
		t.Fatalf("readFile(empty) = len %d cap %d, %v; want len 0 cap 0, nil", len(emptyData), cap(emptyData), err)
	}

	// 5. Initial buffer capacity guards against int64 overflow.
	if got := fileReadInitCap(math.MaxInt64); got != fileReadMaxInitCap {
		t.Fatalf("fileReadInitCap(MaxInt64) = %d, want %d", got, fileReadMaxInitCap)
	}
	if got := fileReadInitCap(0); got != 32<<10 {
		t.Fatalf("fileReadInitCap(0) = %d, want %d", got, 32<<10)
	}
	if got := fileReadInitCap(100); got != 101 {
		t.Fatalf("fileReadInitCap(100) = %d, want 101", got)
	}
}

func TestCancelledFetchDoesNotCacheCompletedResponse(t *testing.T) {
	isolatedCache(t)
	savedHTTP := HTTP
	defer func() { HTTP = savedHTTP }()

	started := make(chan struct{})
	HTTP = func(ctx context.Context, url string, header Header, progress Progress) (*Response, error) {
		close(started)
		<-ctx.Done()
		// Return a 200 response with err == nil after ctx cancellation to exercise
		// call.fetch's ctx.Err() == nil cache guard deterministically.
		return &Response{Status: 200, Body: []byte("late-bytes")}, nil
	}

	uri := "https://example.invalid/cancelled-late-response.png"
	beforeSize := CacheSize()
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, err := Load(ctx, core.Src(uri), nil)
		errCh <- err
	}()

	<-started
	mu.Lock()
	c := inflight[uri]
	mu.Unlock()
	if c == nil {
		t.Fatal("expected in-flight call")
	}

	cancel()
	if err := <-errCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Load err = %v, want context.Canceled", err)
	}
	<-c.done

	if gotSize := CacheSize(); gotSize != beforeSize {
		t.Fatalf("cancelled fetch with nil err polluted LRU cache: size %d -> %d", beforeSize, gotSize)
	}
}

func TestAssetURIConfinement(t *testing.T) {
	if runtime.GOOS == "js" {
		t.Skip("no local filesystem on js")
	}
	isolatedCache(t)

	base := t.TempDir()
	deep := filepath.Join(base, "a", "resources")
	outside := filepath.Join(base, "outside")
	if err := os.MkdirAll(filepath.Join(deep, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(outside, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deep, "ok.png"), []byte("ok-asset"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(deep, "sub", "nested.png"), []byte("nested-asset"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "a", "secret"), []byte("secret-parent"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(base, "secret"), []byte("secret-grandparent"), 0o644); err != nil {
		t.Fatal(err)
	}
	outsideFile := filepath.Join(outside, "secret")
	if err := os.WriteFile(outsideFile, []byte("secret-outside"), 0o644); err != nil {
		t.Fatal(err)
	}

	hasSymlinks := true
	if err := os.Symlink("ok.png", filepath.Join(deep, "inroot.png")); err != nil {
		hasSymlinks = false
	} else {
		if err := os.Symlink(outsideFile, filepath.Join(deep, "escape.png")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(deep, "escape_dir")); err != nil {
			t.Fatal(err)
		}
	}

	savedRoot := ResourceRoot
	ResourceRoot = deep
	t.Cleanup(func() { ResourceRoot = savedRoot })

	denyAll := func(raw string) error {
		return core.AccessDenied(core.AccessFS, raw)
	}

	for _, mode := range []struct {
		name  string
		check func(string) error
	}{
		{"unrestricted", nil},
		{"restricted", denyAll},
	} {
		t.Run(mode.name, func(t *testing.T) {
			makeSrc := func(uri string) driver.ImageSource {
				src := core.Src(uri)
				if mode.check != nil {
					driver.SetImageSourceCheck(&src, mode.check)
				}
				return src
			}

			for uri, want := range map[string]string{
				"asset:ok.png":          "ok-asset",
				"asset:/ok.png":         "ok-asset",
				"ASSET:/sub/nested.png": "nested-asset",
			} {
				got, err := Load(context.Background(), makeSrc(uri), nil)
				if err != nil || string(got) != want {
					t.Errorf("Load(%q) = %q, %v; want %q, nil", uri, got, err, want)
				}
			}
			if hasSymlinks {
				got, err := Load(context.Background(), makeSrc("asset:inroot.png"), nil)
				if err != nil || string(got) != "ok-asset" {
					t.Errorf("Load(asset:inroot.png) = %q, %v; want ok-asset, nil", got, err)
				}
			}

			badURIs := []string{
				"asset:../secret",
				"asset:/../../secret",
				"asset:sub/../../secret",
				"asset:/sub/%2e%2e/%2e%2e/secret",
				"asset://host/ok.png",
				"asset:///ok.png",
				`asset:..\secret`,
				"ASSET:../secret",
				"asset:",
				"asset:/",
			}
			if hasSymlinks {
				badURIs = append(badURIs, "asset:escape.png", "asset:escape_dir/secret")
			}
			for _, uri := range badURIs {
				if data, err := Load(context.Background(), makeSrc(uri), nil); err == nil {
					t.Errorf("Load(%q) succeeded with %q, want error", uri, data)
				}
			}
		})
	}

	if got, err := ReadResource("ok.png"); err != nil || string(got) != "ok-asset" {
		t.Fatalf("ReadResource(ok.png) = %q, %v; want ok-asset", got, err)
	}
	if got, err := ReadAsset(context.Background(), "ok.png"); err != nil || string(got) != "ok-asset" {
		t.Fatalf("ReadAsset(ok.png) = %q, %v; want ok-asset", got, err)
	}
	badPaths := []string{"../secret", "/../../secret", "/ok.png", `..\secret`}
	if hasSymlinks {
		badPaths = append(badPaths, "escape.png", "escape_dir/secret")
	}
	for _, p := range badPaths {
		if data, err := ReadResource(p); err == nil {
			t.Errorf("ReadResource(%q) succeeded with %q, want error", p, data)
		}
		if data, err := ReadAsset(context.Background(), p); err == nil {
			t.Errorf("ReadAsset(%q) succeeded with %q, want error", p, data)
		}
	}
}
