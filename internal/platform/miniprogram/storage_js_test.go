//go:build js && wasm

package miniprogram

import (
	"maps"
	"strings"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

type fakeWXStorage struct {
	api   js.Value
	state js.Value
}

func newFakeWXStorage(initial map[string]string) *fakeWXStorage {
	factory := js.Global().Get("Function").New("initial", `
		const state = {
			data: Object.assign(Object.create(null), initial || {}),
			infoErr: null,
			getErr: null,
			getErrKey: "",
			setErr: null,
			removeErr: null,
			removeErrKey: "",
			removedKeys: [],
		};
		const api = {
			getStorageInfoSync() {
				if (state.infoErr) throw state.infoErr;
				return { keys: Object.keys(state.data).sort() };
			},
			getStorageSync(k) {
				if (state.getErr && (!state.getErrKey || state.getErrKey === k)) {
					throw state.getErr;
				}
				return state.data[k];
			},
			setStorageSync(k, v) {
				if (state.setErr) throw state.setErr;
				state.data[k] = v;
			},
			removeStorageSync(k) {
				if (state.removeErr && (!state.removeErrKey || state.removeErrKey === k)) {
					throw state.removeErr;
				}
				state.removedKeys.push(k);
				delete state.data[k];
			},
		};
		return { api, state };
	`)
	initObj := js.Global().Get("Object").New()
	for k, v := range initial {
		initObj.Set(k, v)
	}
	res := factory.Invoke(initObj)
	return &fakeWXStorage{
		api:   res.Get("api"),
		state: res.Get("state"),
	}
}

func jsErrorObj(msg string) js.Value {
	return js.Global().Get("Error").New(msg)
}

func wxErrMsgObj(msg string) js.Value {
	o := js.Global().Get("Object").New()
	o.Set("errMsg", msg)
	return o
}

func (f *fakeWXStorage) rawData() map[string]string {
	data := f.state.Get("data")
	keys := js.Global().Get("Object").Call("keys", data)
	out := make(map[string]string, keys.Length())
	for i := range keys.Length() {
		k := keys.Index(i).String()
		out[k] = data.Get(k).String()
	}
	return out
}

func TestStorageRoundTripAndIsolation(t *testing.T) {
	wx := newFakeWXStorage(map[string]string{
		"nsgo:appA:slot":  `{"version":0,"value":"saved"}`,
		"nsgo:appB:slot":  `{"version":0,"value":"other"}`,
		"unrelated:token": "keep-me",
	})

	var backend driver.StorageBackendWithErrors = &storage{api: wx.api, prefix: "nsgo:appA:"}
	root := core.NewRoot(core.RootOptions{Storage: engine.NewStorage(backend)})
	defer root.Dispose()

	p := core.NewPersisted(root, "slot", "default", core.PersistOptions{})

	if err := root.Storage().Err(); err != nil {
		t.Fatalf("Storage.Err = %v, want nil", err)
	}
	if got := p.Get(); got != "saved" {
		t.Fatalf("initial Persisted.Get = %q, want %q", got, "saved")
	}
	if err := p.Set("level-2"); err != nil {
		t.Fatalf("Persisted.Set = %v, want nil", err)
	}
	if got := p.Get(); got != "level-2" {
		t.Fatalf("Persisted.Get after Set = %q, want %q", got, "level-2")
	}
	if err := root.Storage().SetItem("extra", "1"); err != nil {
		t.Fatalf("SetItem = %v, want nil", err)
	}

	root.Storage().RemoveItem("extra")
	if err := root.Storage().Err(); err != nil {
		t.Fatalf("Err after RemoveItem = %v, want nil", err)
	}

	root.Storage().Clear()
	if err := root.Storage().Err(); err != nil {
		t.Fatalf("Err after Clear = %v, want nil", err)
	}

	wantRemaining := map[string]string{
		"nsgo:appB:slot":  `{"version":0,"value":"other"}`,
		"unrelated:token": "keep-me",
	}
	if got := wx.rawData(); !maps.Equal(got, wantRemaining) {
		t.Fatalf("remaining raw storage = %v, want %v", got, wantRemaining)
	}
}

func TestStorageSetFailureKeepsInMemoryValue(t *testing.T) {
	wx := newFakeWXStorage(map[string]string{
		"nsgo:game:save": `{"version":0,"value":"chapter-1"}`,
	})

	st := &storage{api: wx.api, prefix: "nsgo:game:"}
	root := core.NewRoot(core.RootOptions{Storage: engine.NewStorage(st)})
	defer root.Dispose()

	save := core.NewPersisted(root, "save", "new-game", core.PersistOptions{})

	if got := save.Get(); got != "chapter-1" {
		t.Fatalf("initial save = %q, want chapter-1", got)
	}

	// Simulate WeChat exceeding 10 MB storage quota with {errMsg: ...}.
	wx.state.Set("setErr", wxErrMsgObj("setStorageSync:fail exceed storage max size"))
	err := save.Set("chapter-2")
	if err == nil {
		t.Fatal("Persisted.Set succeeded when setStorageSync threw, want error")
	}
	if !strings.Contains(err.Error(), "setStorageSync:fail exceed storage max size") {
		t.Fatalf("error = %q, want WeChat errMsg preserved", err.Error())
	}
	if got := save.Get(); got != "chapter-1" {
		t.Fatalf("in-memory value changed on failed Set: got %q, want chapter-1", got)
	}
	if gotErr := root.Storage().Err(); gotErr == nil {
		t.Fatal("Storage.Err() = nil after failed Set, want error")
	}

	// Simulate standard JS Error thrown by setStorageSync.
	wx.state.Set("setErr", jsErrorObj("QuotaExceededError"))
	if err := save.Set("chapter-3"); err == nil || !strings.Contains(err.Error(), "QuotaExceededError") {
		t.Fatalf("Persisted.Set with JS Error = %v, want QuotaExceededError", err)
	}
	if got := save.Get(); got != "chapter-1" {
		t.Fatalf("in-memory value changed on second failed Set: got %q, want chapter-1", got)
	}

	// Once storage frees up, retry succeeds.
	wx.state.Set("setErr", js.Null())
	if err := save.Set("chapter-2"); err != nil {
		t.Fatalf("retry Persisted.Set = %v, want nil", err)
	}
	if got := save.Get(); got != "chapter-2" {
		t.Fatalf("save after retry = %q, want chapter-2", got)
	}
}

func TestStorageLoadFailurePreventsWrites(t *testing.T) {
	t.Run("getStorageInfoSync throws", func(t *testing.T) {
		wx := newFakeWXStorage(map[string]string{
			"nsgo:game:save": `"precious-save"`,
		})
		wx.state.Set("infoErr", wxErrMsgObj("getStorageInfoSync:fail storage unavailable"))

		st := &storage{api: wx.api, prefix: "nsgo:game:"}
		root := core.NewRoot(core.RootOptions{Storage: engine.NewStorage(st)})
		defer root.Dispose()

		save := core.NewPersisted(root, "save", "new-game", core.PersistOptions{})

		loadErr := root.Storage().Err()
		if loadErr == nil || !strings.Contains(loadErr.Error(), "getStorageInfoSync:fail storage unavailable") {
			t.Fatalf("Storage.Err() = %v, want getStorageInfoSync failure", loadErr)
		}

		// Writes must be refused so the app does not overwrite the real key in WeChat storage.
		if err := save.Set("overwritten"); err == nil {
			t.Fatal("Persisted.Set succeeded after failed Load, want error")
		}
		if err := root.Storage().SetItem("save", `"overwritten"`); err == nil {
			t.Fatal("SetItem succeeded after failed Load, want error")
		}
		if got := wx.rawData()["nsgo:game:save"]; got != `"precious-save"` {
			t.Fatalf("underlying WeChat storage was overwritten: got %q, want %q", got, `"precious-save"`)
		}
	})

	t.Run("getStorageSync throws mid-load", func(t *testing.T) {
		wx := newFakeWXStorage(map[string]string{
			"nsgo:game:a": "1",
			"nsgo:game:b": "2",
		})
		wx.state.Set("getErr", jsErrorObj("read failed on b"))
		wx.state.Set("getErrKey", "nsgo:game:b")

		st := &storage{api: wx.api, prefix: "nsgo:game:"}
		entries, err := st.Load()
		if err == nil || !strings.Contains(err.Error(), "read failed on b") {
			t.Fatalf("Load() = (%v, %v), want error mentioning read failed on b", entries, err)
		}
		if entries != nil {
			t.Fatalf("Load() returned partial entries %v on failure, want nil", entries)
		}
	})
}

func TestStorageClearReportsFirstRemovalError(t *testing.T) {
	wx := newFakeWXStorage(map[string]string{
		"nsgo:game:a": "1",
		"nsgo:game:b": "2",
		"nsgo:game:c": "3",
	})
	wx.state.Set("removeErr", wxErrMsgObj("removeStorageSync:fail locked"))
	wx.state.Set("removeErrKey", "nsgo:game:b")

	st := &storage{api: wx.api, prefix: "nsgo:game:"}
	err := st.WriteErr(driver.StorageChange{Op: driver.StorageClear})
	if err == nil || !strings.Contains(err.Error(), "removeStorageSync:fail locked") {
		t.Fatalf("WriteErr(StorageClear) = %v, want removeStorageSync failure", err)
	}
	// Removal must have stopped at the first failing key ("b"), leaving "b" and "c" untouched.
	raw := wx.rawData()
	if _, hasA := raw["nsgo:game:a"]; hasA {
		t.Error("expected key a (before failing key b) to be removed")
	}
	if _, hasB := raw["nsgo:game:b"]; !hasB {
		t.Error("expected failing key b to remain")
	}
	if _, hasC := raw["nsgo:game:c"]; !hasC {
		t.Error("expected key c (after failing key b) to remain untouched after first error")
	}
}
