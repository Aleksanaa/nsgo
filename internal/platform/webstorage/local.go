//go:build js && wasm

// Package webstorage implements key-value persistence over the browser's Web
// Storage APIs, shared by the web backend and the HarmonyOS fallback for older
// hosts without a sandbox file bridge.
package webstorage

import (
	"fmt"
	"log"
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Local keeps an app's entries in globalThis.localStorage, each under its key
// prefixed with "nsgo:<app id>:", so apps sharing an origin stay isolated.
type Local struct {
	prefix string
}

// AppID normalizes an empty app identifier to "default".
func AppID(id string) string {
	if id == "" {
		return "default"
	}
	return id
}

// NewLocal returns a Local storage backend scoped to app id.
func NewLocal(id string) *Local {
	return &Local{prefix: "nsgo:" + AppID(id) + ":"}
}

// Global reads a property from globalThis through Reflect.get so exceptions
// thrown by restricted contexts (such as opaque-origin frames reading
// localStorage or indexedDB) panic as a catchable js.Error instead of aborting.
func Global(name string) js.Value {
	return js.Global().Get("Reflect").Call("get", js.Global(), name)
}

// Catch recovers a js.Error panic during op and stores it in *err.
func Catch(op string, err *error) {
	if r := recover(); r != nil {
		if e, ok := r.(js.Error); ok {
			*err = fmt.Errorf("%s: %s", op, e.Value.Call("toString").String())
			return
		}
		panic(r)
	}
}

func localStorageValue() (js.Value, error) {
	ls := Global("localStorage")
	if !ls.Truthy() {
		return ls, fmt.Errorf("localStorage is unavailable")
	}
	return ls, nil
}

// Load reads every entry belonging to this app from localStorage.
func (l *Local) Load() (entries map[string]string, err error) {
	defer Catch("localStorage load", &err)
	ls, err := localStorageValue()
	if err != nil {
		return nil, err
	}
	entries = map[string]string{}
	for _, k := range l.keys(ls) {
		if v := ls.Call("getItem", k); !v.IsNull() {
			entries[k[len(l.prefix):]] = v.String()
		}
	}
	return entries, nil
}

// keys returns the stored keys with the app's prefix.
func (l *Local) keys(ls js.Value) []string {
	var keys []string
	for i, n := 0, ls.Get("length").Int(); i < n; i++ {
		k := ls.Call("key", i).String()
		if strings.HasPrefix(k, l.prefix) {
			keys = append(keys, k)
		}
	}
	return keys
}

// Write applies c to localStorage, logging any error.
func (l *Local) Write(c driver.StorageChange) {
	if err := l.WriteErr(c); err != nil {
		log.Printf("nsgo: the app's storage could not be written: %v", err)
	}
}

// WriteErr applies c to localStorage and returns any error reported by the host.
func (l *Local) WriteErr(c driver.StorageChange) (err error) {
	defer Catch("localStorage write", &err)
	ls, err := localStorageValue()
	if err != nil {
		return err
	}
	switch c.Op {
	case driver.StorageSet:
		ls.Call("setItem", l.prefix+c.Key, c.Value)
	case driver.StorageRemove:
		ls.Call("removeItem", l.prefix+c.Key)
	case driver.StorageClear:
		for _, k := range l.keys(ls) {
			ls.Call("removeItem", k)
		}
	}
	return nil
}
