//go:build js && wasm

package miniprogram

import (
	"bytes"
	"context"
	"encoding/base64"
	"log"
	"strings"
	"syscall/js"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/engine"
)

// standInPackageBridge mimics runtime.js's resource subpackage bridge methods:
// assetPath, assetRoots, assetSubpackage and loadSubpackage.
func standInPackageBridge(t *testing.T, subOf map[string]string, failMsg map[string]string) (js.Value, *[]string) {
	t.Helper()
	loaded := map[string]bool{}
	var loads []string
	var funcs []js.Func
	add := func(fn func(js.Value, []js.Value) any) js.Func {
		f := js.FuncOf(fn)
		funcs = append(funcs, f)
		return f
	}
	t.Cleanup(func() {
		for _, f := range funcs {
			f.Release()
		}
	})
	folder := func(p string) string {
		if sub, ok := subOf[p]; ok {
			return "subpackages/" + sub + "/resources/"
		}
		return "resources/"
	}
	bridge := js.Global().Get("Object").New()
	bridge.Set("tick", add(func(js.Value, []js.Value) any { return nil }))
	bridge.Set("assetPath", add(func(_ js.Value, args []js.Value) any {
		p := args[0].String()
		return "/" + folder(p) + p
	}))
	bridge.Set("assetRoots", add(func(_ js.Value, args []js.Value) any {
		f := folder(args[0].String())
		arr := js.Global().Get("Array").New(2)
		arr.SetIndex(0, "/"+f)
		arr.SetIndex(1, f)
		return arr
	}))
	bridge.Set("assetSubpackage", add(func(_ js.Value, args []js.Value) any {
		if sub, ok := subOf[args[0].String()]; ok && !loaded[sub] {
			return sub
		}
		return js.Null()
	}))
	bridge.Set("loadSubpackage", add(func(_ js.Value, args []js.Value) any {
		name := args[0].String()
		done := args[1]
		loads = append(loads, name)
		var later js.Func
		later = js.FuncOf(func(js.Value, []js.Value) any {
			later.Release()
			if msg := failMsg[name]; msg != "" {
				done.Invoke(msg)
				return nil
			}
			loaded[name] = true
			done.Invoke(js.Null())
			return nil
		})
		js.Global().Call("setTimeout", later, 0)
		return nil
	}))
	return bridge, &loads
}

type noopPlatform struct{ core.ApproxTextEngine }

func (noopPlatform) Mount(*driver.MountBatch)  {}
func (noopPlatform) RequestFrame()             {}
func (noopPlatform) SubmitGPU(driver.GPUFrame) {}

func TestMiniProgramAssetReaderLoadsSubpackage(t *testing.T) {
	files := &standInFiles{files: map[string][]byte{
		"/subpackages/art/resources/data/level.yaml": []byte("hp: 9\n"),
	}}
	bridge, loads := standInPackageBridge(t,
		map[string]string{"data/level.yaml": "art", "data/broken.yaml": "broken"},
		map[string]string{"broken": "loadSubpackage:fail network"},
	)
	assets := gameAssets{bridge: bridge}
	reader := &assetReader{api: files.api(t), locate: assets.locate}

	data, err := reader.read(context.Background(), "data/level.yaml")
	if err != nil || string(data) != "hp: 9\n" {
		t.Fatalf("read from subpackage = %q, %v", data, err)
	}
	if len(*loads) != 1 || (*loads)[0] != "art" {
		t.Fatalf("loads = %v, want [art]", *loads)
	}
	if _, err := reader.read(context.Background(), "data/broken.yaml"); err == nil || !strings.Contains(err.Error(), "subpackage broken, which holds data/broken.yaml, did not load: loadSubpackage:fail network") {
		t.Fatalf("failed subpackage read err = %v", err)
	}
}

func TestMiniProgramImageInfoLoadsSubpackage(t *testing.T) {
	bridge, loads := standInPackageBridge(t,
		map[string]string{"sprites/hero.png": "art", "sprites/bad.png": "broken"},
		map[string]string{"broken": "loadSubpackage:fail timeout"},
	)
	assets := gameAssets{bridge: bridge}
	var gotSrc string
	getImageInfo := js.FuncOf(func(_ js.Value, args []js.Value) any {
		o := args[0]
		gotSrc = o.Get("src").String()
		o.Call("success", map[string]any{"width": 64, "height": 48})
		return nil
	})
	defer getImageInfo.Release()
	api := js.Global().Get("Object").New()
	api.Set("getImageInfo", getImageInfo)

	events := make(chan driver.Event, 8)
	s := &surface{
		bridge:     bridge,
		api:        api,
		files:      map[string]string{},
		assetPath:  assets.path,
		assetRoots: assets.roots,
		assetNeed:  assets.need,
		assetReady: assets.ready,
	}
	s.engine = engine.Start(noopPlatform{}, func(*core.Scope) core.Node { return core.View{} }, engine.Options{
		Event: func(_ uint32, ev driver.Event) { events <- ev },
	})
	defer s.engine.Close()
	s.EnableImageSizes()

	wait := func() driver.Event {
		select {
		case ev := <-events:
			return ev
		case <-time.After(5 * time.Second):
			t.Fatal("timed out waiting for EventImageInfo")
			return driver.Event{}
		}
	}

	s.imageInfo(&driver.MountItem{Kind: driver.ItemImageInfo, Count: 1, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: "asset:sprites/hero.png"}}})
	ev := wait()
	if ev.Count != 1 || ev.Text != "" || ev.Size != (driver.Size{Width: 64, Height: 48}) {
		t.Fatalf("imageInfo success = %+v", ev)
	}
	if gotSrc != "/subpackages/art/resources/sprites/hero.png" {
		t.Errorf("getImageInfo src = %q, want /subpackages/art/resources/sprites/hero.png", gotSrc)
	}
	if len(*loads) != 1 || (*loads)[0] != "art" {
		t.Errorf("loads = %v, want [art]", *loads)
	}

	s.imageInfo(&driver.MountItem{Kind: driver.ItemImageInfo, Count: 2, Payload: &driver.ImageConfig{Source: driver.ImageSource{URI: "asset:sprites/bad.png"}}})
	ev = wait()
	if ev.Count != 2 || !strings.Contains(ev.Text, "subpackage broken, which holds sprites/bad.png, did not load: loadSubpackage:fail timeout") {
		t.Fatalf("imageInfo failure = %+v, want subpackage error", ev)
	}
}

func TestMiniProgramRegisterFontsLoadsSubpackage(t *testing.T) {
	bridge, loads := standInPackageBridge(t,
		map[string]string{"fonts/bad.ttf": "broken", "fonts/ok.ttf": "fonts"},
		map[string]string{"broken": "loadSubpackage:fail offline"},
	)
	assets := gameAssets{bridge: bridge}
	files := &standInFiles{files: map[string][]byte{
		"/subpackages/fonts/resources/fonts/ok.ttf": []byte("not-a-ttf"),
	}}
	reader := &assetReader{api: files.api(t), locate: assets.locate}
	s := &surface{bridge: bridge, api: files.api(t)}

	var buf bytes.Buffer
	prev := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(prev)

	s.registerFonts([]string{"fonts/bad.ttf", "fonts/ok.ttf"}, reader.read)
	logged := buf.String()
	if !strings.Contains(logged, "subpackage broken, which holds fonts/bad.ttf, did not load: loadSubpackage:fail offline") {
		t.Errorf("log missing subpackage error:\n%s", logged)
	}
	if len(*loads) != 2 || (*loads)[0] != "broken" || (*loads)[1] != "fonts" {
		t.Errorf("loads = %v, want [broken fonts]", *loads)
	}
	if len(files.asked) != 1 || files.asked[0] != "/subpackages/fonts/resources/fonts/ok.ttf" {
		t.Errorf("files asked = %v, want [/subpackages/fonts/resources/fonts/ok.ttf]", files.asked)
	}
}

func TestMiniProgramImageMaskURLReadsSubpackage(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\nmask")
	readFileSync := js.FuncOf(func(_ js.Value, args []js.Value) any {
		if args[0].String() != "/subpackages/art/resources/icons/star.png" {
			js.Global().Get("Function").New("throw new Error('not found')").Invoke()
		}
		buf := js.Global().Get("Uint8Array").New(len(png))
		js.CopyBytesToJS(buf, png)
		return buf.Get("buffer")
	})
	defer readFileSync.Release()
	fsm := js.Global().Get("Object").New()
	fsm.Set("readFileSync", readFileSync)
	getFSM := js.FuncOf(func(js.Value, []js.Value) any { return fsm })
	defer getFSM.Release()
	api := js.Global().Get("Object").New()
	api.Set("getFileSystemManager", getFSM)

	bridge, _ := standInPackageBridge(t, map[string]string{"icons/star.png": "art"}, nil)
	assets := gameAssets{bridge: bridge}
	s := &surface{bridge: bridge, api: api, assetPath: assets.path, assetRoots: assets.roots}

	got := s.imageMaskURL(driver.ImageSource{URI: "asset:icons/star.png"})
	want := "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)
	if got != want {
		t.Fatalf("imageMaskURL = %q, want %q", got, want)
	}
}
