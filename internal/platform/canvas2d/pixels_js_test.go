//go:build js && wasm

package canvas2d

import (
	"image"
	"slices"
	"syscall/js"
	"testing"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

// foreignCanvas returns a stand-in canvas whose 2D context, like WeChat DevTools' mini game simulator's, is made in another realm: its ImageData's data is a Uint8ClampedArray that this realm's instanceof does not recognize. The context's getImageData answers pixels, and put is the data last passed to putImageData.
func foreignCanvas(t *testing.T, w, h int, pixels []byte) js.Value {
	t.Helper()
	factory := js.Global().Get("require").Invoke("vm").Call("runInNewContext", `(function (w, h, bytes) {
		const pixels = Uint8ClampedArray.from(bytes);
		const ctx = {
			drawImage() {},
			getImageData() { return { data: pixels } },
			createImageData(w, h) { return { data: new Uint8ClampedArray(w * h * 4) } },
			putImageData(d) { ctx.put = d.data },
		};
		return { width: w, height: h, getContext() { return ctx }, ctx };
	})`)
	bytes := js.Global().Get("Array").New()
	for _, b := range pixels {
		bytes.Call("push", int(b))
	}
	canvas := factory.Invoke(w, h, bytes)
	if canvas.Get("ctx").Call("getImageData").Get("data").InstanceOf(js.Global().Get("Uint8ClampedArray")) {
		t.Fatal("the stand-in ImageData is of this realm")
	}
	return canvas
}

// putBytes returns the bytes the canvas's context was last given through putImageData.
func putBytes(t *testing.T, canvas js.Value) []byte {
	t.Helper()
	put := canvas.Get("ctx").Get("put")
	if !put.Truthy() {
		t.Fatal("putImageData was not called")
	}
	out := make([]byte, put.Get("length").Int())
	for i := range out {
		out[i] = byte(put.Index(i).Int())
	}
	return out
}

func TestTintedImageReadsForeignImageData(t *testing.T) {
	src := []byte{255, 255, 255, 255, 200, 100, 50, 255, 0, 0, 0, 0, 10, 20, 30, 128}
	var scratch js.Value
	p := &Player{NewCanvas: func(w, h int) js.Value {
		scratch = foreignCanvas(t, w, h, src)
		return scratch
	}}
	tint := driver.Color(0xff8040ff)
	got := p.tintedImage(js.Global().Get("Object").New(), 2, 2, tint, driver.ImageColorSpaceSRGB)
	if !got.Truthy() {
		t.Fatal("tintedImage returned no canvas")
	}
	want := slices.Clone(src)
	driver.TintImagePixels(want, want, tint, false, false)
	if b := putBytes(t, scratch); !slices.Equal(b, want) {
		t.Errorf("tinted pixels = %v, want %v", b, want)
	}
}

func TestReadTextureReadsForeignImageData(t *testing.T) {
	src := []byte{255, 255, 255, 255, 200, 100, 50, 0}
	canvas := foreignCanvas(t, 2, 1, src)
	img := js.Global().Get("Object").New()
	img.Set("width", 2)
	img.Set("height", 1)
	tex := ReadTexture(canvas, img, 1)
	if want := []byte{255, 255, 255, 255, 0, 0, 0, 0}; !slices.Equal(tex.Pix, want) {
		t.Errorf("texture = %v, want %v", tex.Pix, want)
	}
}

func TestWritePixelsWritesForeignImageData(t *testing.T) {
	canvas := foreignCanvas(t, 0, 0, nil)
	pix := image.NewRGBA(image.Rect(0, 0, 2, 1))
	copy(pix.Pix, []byte{255, 0, 0, 255, 64, 32, 0, 128})
	if !WritePixels(canvas, pix) {
		t.Fatal("WritePixels reported no ImageData")
	}
	if b, want := putBytes(t, canvas), []byte{255, 0, 0, 255, 127, 63, 0, 128}; !slices.Equal(b, want) {
		t.Errorf("written pixels = %v, want %v", b, want)
	}
}
