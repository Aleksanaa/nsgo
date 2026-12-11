//go:build js && wasm

package webstorage

import (
	"maps"
	"slices"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func installMockLocalStorage(t *testing.T) map[string]string {
	t.Helper()
	g := js.Global()
	had := g.Get("Reflect").Call("has", g, "localStorage").Bool()
	prev := js.Undefined()
	if had {
		prev = g.Get("Reflect").Call("get", g, "localStorage")
	}
	t.Cleanup(func() {
		if had {
			g.Set("localStorage", prev)
		} else {
			g.Delete("localStorage")
		}
	})

	data := map[string]string{}
	keys := func() []string {
		out := make([]string, 0, len(data))
		for k := range data {
			out = append(out, k)
		}
		slices.Sort(out)
		return out
	}

	ls := g.Get("Object").New()
	var funcs []js.Func
	addFn := func(name string, fn func(js.Value, []js.Value) any) {
		f := js.FuncOf(fn)
		funcs = append(funcs, f)
		ls.Set(name, f)
	}
	t.Cleanup(func() {
		for _, f := range funcs {
			f.Release()
		}
	})
	addFn("getItem", func(_ js.Value, args []js.Value) any {
		v, ok := data[args[0].String()]
		if !ok {
			return nil
		}
		return v
	})
	addFn("setItem", func(_ js.Value, args []js.Value) any {
		data[args[0].String()] = args[1].String()
		ls.Set("length", len(data))
		return nil
	})
	addFn("removeItem", func(_ js.Value, args []js.Value) any {
		delete(data, args[0].String())
		ls.Set("length", len(data))
		return nil
	})
	addFn("key", func(_ js.Value, args []js.Value) any {
		ks := keys()
		i := args[0].Int()
		if i < 0 || i >= len(ks) {
			return nil
		}
		return ks[i]
	})
	ls.Set("length", 0)
	g.Set("localStorage", ls)
	return data
}

func TestLocalStorageRoundTripAndIsolation(t *testing.T) {
	raw := installMockLocalStorage(t)

	appA := NewLocal("dev.example.a")
	appB := NewLocal("dev.example.b")
	appDefault := NewLocal("")

	if err := appA.WriteErr(driver.StorageChange{Op: driver.StorageSet, Key: "theme", Value: "dark"}); err != nil {
		t.Fatal(err)
	}
	if err := appA.WriteErr(driver.StorageChange{Op: driver.StorageSet, Key: "token", Value: "abc"}); err != nil {
		t.Fatal(err)
	}
	if err := appB.WriteErr(driver.StorageChange{Op: driver.StorageSet, Key: "theme", Value: "light"}); err != nil {
		t.Fatal(err)
	}
	if err := appDefault.WriteErr(driver.StorageChange{Op: driver.StorageSet, Key: "k", Value: "v"}); err != nil {
		t.Fatal(err)
	}

	if got := raw["nsgo:dev.example.a:theme"]; got != "dark" {
		t.Fatalf("raw key for appA = %q, want dark", got)
	}
	if got := raw["nsgo:default:k"]; got != "v" {
		t.Fatalf("raw key for empty ID = %q, want v", got)
	}

	gotA, err := NewLocal("dev.example.a").Load()
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(gotA, map[string]string{"theme": "dark", "token": "abc"}) {
		t.Fatalf("appA entries = %v", gotA)
	}

	if err := appA.WriteErr(driver.StorageChange{Op: driver.StorageRemove, Key: "token"}); err != nil {
		t.Fatal(err)
	}
	if err := appA.WriteErr(driver.StorageChange{Op: driver.StorageClear}); err != nil {
		t.Fatal(err)
	}
	gotA, err = NewLocal("dev.example.a").Load()
	if err != nil || len(gotA) != 0 {
		t.Fatalf("appA after clear = %v, %v", gotA, err)
	}
	gotB, err := NewLocal("dev.example.b").Load()
	if err != nil || !maps.Equal(gotB, map[string]string{"theme": "light"}) {
		t.Fatalf("appB after clearing appA = %v, %v", gotB, err)
	}
}

func TestLocalStorageUnavailable(t *testing.T) {
	g := js.Global()
	had := g.Get("Reflect").Call("has", g, "localStorage").Bool()
	prev := js.Undefined()
	if had {
		prev = g.Get("Reflect").Call("get", g, "localStorage")
	}
	g.Delete("localStorage")
	t.Cleanup(func() {
		if had {
			g.Set("localStorage", prev)
		}
	})

	l := NewLocal("dev.example.missing")
	if _, err := l.Load(); err == nil {
		t.Fatal("Load succeeded without localStorage")
	}
	if err := l.WriteErr(driver.StorageChange{Op: driver.StorageSet, Key: "a", Value: "1"}); err == nil {
		t.Fatal("WriteErr succeeded without localStorage")
	}
}
