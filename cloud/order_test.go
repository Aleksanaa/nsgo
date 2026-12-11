package cloud

import (
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

func newPlatformTestScope(t *testing.T) (*core.Scope, chan func()) {
	t.Helper()
	posted := make(chan func(), 256)
	root := core.NewRoot(core.RootOptions{
		Post: func(fn func()) {
			posted <- fn
		},
	})
	t.Cleanup(root.Dispose)
	return root, posted
}

func drainPosted(t *testing.T, posted <-chan func(), want int) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for i := range want {
		select {
		case fn := <-posted:
			fn()
		case <-deadline:
			t.Fatalf("timed out waiting for callback %d/%d", i+1, want)
		}
	}
}

func swapPlatformHooks(t *testing.T) {
	t.Helper()
	origGet := cloudGet
	origSet := cloudSet
	origDelete := cloudDelete
	origKeys := cloudKeys
	origRead := cloudReadFile
	origWrite := cloudWriteFile
	origDelFile := cloudDeleteFile
	origList := cloudListFiles
	t.Cleanup(func() {
		cloudGet = origGet
		cloudSet = origSet
		cloudDelete = origDelete
		cloudKeys = origKeys
		cloudReadFile = origRead
		cloudWriteFile = origWrite
		cloudDeleteFile = origDelFile
		cloudListFiles = origList
	})
}

func TestPlatformMutationsOrderedSet(t *testing.T) {
	swapPlatformHooks(t)
	root, posted := newPlatformTestScope(t)

	var mu sync.Mutex
	store := map[string]string{}
	var active int
	var overlapped bool
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})

	cloudSet = func(key string, value []byte) error {
		mu.Lock()
		active++
		if active > 1 {
			overlapped = true
		}
		mu.Unlock()
		if string(value) == "v1" {
			close(firstStarted)
			<-releaseFirst
		}
		mu.Lock()
		store[key] = string(value)
		active--
		mu.Unlock()
		return nil
	}

	var doneOrder []int
	Set(root, "save", []byte("v1"), func(err error) {
		if err != nil {
			t.Errorf("Set v1: %v", err)
		}
		doneOrder = append(doneOrder, 1)
	})
	<-firstStarted
	Set(root, "save", []byte("v2"), func(err error) {
		if err != nil {
			t.Errorf("Set v2: %v", err)
		}
		doneOrder = append(doneOrder, 2)
	})
	// Give the second call a chance to race ahead if mutations were unordered.
	time.Sleep(20 * time.Millisecond)
	close(releaseFirst)

	drainPosted(t, posted, 2)

	mu.Lock()
	got := store["save"]
	hadOverlap := overlapped
	mu.Unlock()
	if hadOverlap {
		t.Fatal("concurrent platformSet calls overlapped instead of running in FIFO order")
	}
	if got != "v2" {
		t.Fatalf("final value for save = %q, want %q", got, "v2")
	}
	if !slices.Equal(doneOrder, []int{1, 2}) {
		t.Fatalf("done callback order = %v, want [1 2]", doneOrder)
	}
}

func TestPlatformMutationsOrderedWriteAndDeleteFile(t *testing.T) {
	swapPlatformHooks(t)
	root, posted := newPlatformTestScope(t)

	var mu sync.Mutex
	files := map[string]string{}
	firstStarted := make(chan struct{})
	releaseFirst := make(chan struct{})

	cloudWriteFile = func(name string, data []byte) error {
		if name == "slot1" {
			close(firstStarted)
			<-releaseFirst
		}
		mu.Lock()
		files[name] = string(data)
		mu.Unlock()
		return nil
	}
	cloudDeleteFile = func(name string) error {
		if name == "slot2" {
			close(firstStarted)
			<-releaseFirst
		}
		mu.Lock()
		delete(files, name)
		mu.Unlock()
		return nil
	}

	// WriteFile followed by DeleteFile on the same name leaves the file absent.
	var order1 []int
	WriteFile(root, "slot1", []byte("a"), func(err error) {
		if err != nil {
			t.Errorf("WriteFile slot1: %v", err)
		}
		order1 = append(order1, 1)
	})
	<-firstStarted
	DeleteFile(root, "slot1", func(err error) {
		if err != nil {
			t.Errorf("DeleteFile slot1: %v", err)
		}
		order1 = append(order1, 2)
	})
	time.Sleep(20 * time.Millisecond)
	close(releaseFirst)
	drainPosted(t, posted, 2)

	mu.Lock()
	_, slot1Exists := files["slot1"]
	mu.Unlock()
	if slot1Exists {
		t.Fatal("slot1 still present after WriteFile followed by DeleteFile")
	}
	if !slices.Equal(order1, []int{1, 2}) {
		t.Fatalf("WriteFile/DeleteFile done order = %v, want [1 2]", order1)
	}

	// DeleteFile followed by WriteFile on the same name leaves it present with the new data.
	firstStarted = make(chan struct{})
	releaseFirst = make(chan struct{})
	mu.Lock()
	files["slot2"] = "old"
	mu.Unlock()

	var order2 []int
	DeleteFile(root, "slot2", func(err error) {
		if err != nil {
			t.Errorf("DeleteFile slot2: %v", err)
		}
		order2 = append(order2, 1)
	})
	<-firstStarted
	WriteFile(root, "slot2", []byte("new"), func(err error) {
		if err != nil {
			t.Errorf("WriteFile slot2: %v", err)
		}
		order2 = append(order2, 2)
	})
	time.Sleep(20 * time.Millisecond)
	close(releaseFirst)
	drainPosted(t, posted, 2)

	mu.Lock()
	gotSlot2, slot2Exists := files["slot2"]
	mu.Unlock()
	if !slot2Exists || gotSlot2 != "new" {
		t.Fatalf("slot2 = (%q, %v), want (%q, true)", gotSlot2, slot2Exists, "new")
	}
	if !slices.Equal(order2, []int{1, 2}) {
		t.Fatalf("DeleteFile/WriteFile done order = %v, want [1 2]", order2)
	}
}

func TestPlatformMutationsOrderedSetAndDeleteBurst(t *testing.T) {
	swapPlatformHooks(t)
	root, posted := newPlatformTestScope(t)

	var mu sync.Mutex
	kv := map[string]string{}
	files := map[string]string{}

	cloudSet = func(key string, value []byte) error {
		time.Sleep(time.Millisecond)
		mu.Lock()
		kv[key] = string(value)
		mu.Unlock()
		return nil
	}
	cloudDelete = func(key string) error {
		mu.Lock()
		delete(kv, key)
		mu.Unlock()
		return nil
	}
	cloudWriteFile = func(name string, data []byte) error {
		time.Sleep(time.Millisecond)
		mu.Lock()
		files[name] = string(data)
		mu.Unlock()
		return nil
	}
	cloudDeleteFile = func(name string) error {
		mu.Lock()
		delete(files, name)
		mu.Unlock()
		return nil
	}

	const n = 20
	var gotOrder []int
	var wantOrder []int
	for i := range n {
		idx := i
		wantOrder = append(wantOrder, idx)
		switch i % 4 {
		case 0:
			Set(root, "k", []byte("v-even"), func(error) { gotOrder = append(gotOrder, idx) })
		case 1:
			Delete(root, "k", func(error) { gotOrder = append(gotOrder, idx) })
		case 2:
			WriteFile(root, "f", []byte("file-data"), func(error) { gotOrder = append(gotOrder, idx) })
		case 3:
			DeleteFile(root, "f", func(error) { gotOrder = append(gotOrder, idx) })
		}
	}
	// End with final Set and WriteFile so final state is deterministic.
	wantOrder = append(wantOrder, n, n+1)
	Set(root, "k", []byte("final-k"), func(error) { gotOrder = append(gotOrder, n) })
	WriteFile(root, "f", []byte("final-f"), func(error) { gotOrder = append(gotOrder, n+1) })

	drainPosted(t, posted, n+2)

	if !slices.Equal(gotOrder, wantOrder) {
		t.Fatalf("callback order = %v, want %v", gotOrder, wantOrder)
	}
	mu.Lock()
	finalK := kv["k"]
	finalF := files["f"]
	mu.Unlock()
	if finalK != "final-k" || finalF != "final-f" {
		t.Fatalf("final state kv[k]=%q files[f]=%q, want final-k and final-f", finalK, finalF)
	}
}
