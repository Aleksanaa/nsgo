//go:build linux && !android

package linux

import (
	"image"
	"image/png"
	"os"
	"testing"
	"time"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/canvastest"
)

// TestCanvasSamples plays the shared samples into an image surface at
// canvastest.Scale, once their image loaded. NSGO_CANVAS_PNG names a
// directory to write them to.
func TestCanvasSamples(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	logo := canvastest.Logo("../../..")
	w := &window{animator: driver.NewAnimator(nil), env: driver.Environment{PixelRatio: canvastest.Scale}}
	s := w.canvasImage(driver.ImageSource{Data: logo}, &view{})
	// The load lands on the window's task queue, which no loop runs here.
	for deadline := time.Now().Add(5 * time.Second); s.pic == nil; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the image did not load")
		}
		w.mu.Lock()
		tasks := w.tasks
		w.tasks = nil
		w.mu.Unlock()
		for _, fn := range tasks {
			fn()
		}
	}
	for _, s := range append(canvastest.Samples(w, logo), canvastest.Sampling(w), canvastest.AtlasSampling(w)) {
		t.Run(s.Name, func(t *testing.T) {
			img := playImage(w, s.Drawing, s.Width, s.Height)
			if dir := os.Getenv("NSGO_CANVAS_PNG"); dir != "" {
				if f, err := os.Create(dir + "/linux-" + s.Name + ".png"); err == nil {
					png.Encode(f, img)
					f.Close()
				}
			}
			for _, f := range s.Check(img) {
				t.Error(f)
			}
		})
	}
}

// playImage plays d into a width by height image surface at
// canvastest.Scale over white.
func playImage(w *window, d *driver.Drawing, width, height int) *image.RGBA {
	pw, ph := width*canvastest.Scale, height*canvastest.Scale
	surface := cairoImageSurfaceCreate(0, int32(pw), int32(ph))
	defer cairoSurfaceDestroy(surface)
	cr := cairoCreate(surface)
	cairoSetSourceRGBA(cr, 1, 1, 1, 1)
	cairoPaint(cr)
	cairoScale(cr, canvastest.Scale, canvastest.Scale)
	w.playCanvas(&view{drawing: d}, cr, rect{w: float64(width), h: float64(height)})
	cairoDestroy(cr)
	cairoSurfaceFlush(surface)
	img := image.NewRGBA(image.Rect(0, 0, pw, ph))
	data, stride := cairoImageSurfaceGetData(surface), int(cairoImageSurfaceGetStride(surface))
	rows := unsafe.Slice((*byte)(cPointer(data)), stride*ph)
	for y := range ph {
		for x := range pw {
			b := rows[y*stride+x*4:]
			// Premultiplied BGRA over white: alpha 0 reads white.
			img.Pix[y*img.Stride+x*4+0] = b[2] + 255 - b[3]
			img.Pix[y*img.Stride+x*4+1] = b[1] + 255 - b[3]
			img.Pix[y*img.Stride+x*4+2] = b[0] + 255 - b[3]
			img.Pix[y*img.Stride+x*4+3] = 255
		}
	}
	return img
}

// TestPathPairs plays each pair of canvastest.PathPairs and compares
// their pixels: a trimmed path against a dash over the same part, and a
// path rebuilt from its segments against the path.
func TestPathPairs(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{animator: driver.NewAnimator(nil), env: driver.Environment{PixelRatio: canvastest.Scale}}
	for _, s := range canvastest.PathPairs(w) {
		t.Run(s.Name, func(t *testing.T) {
			want, got := playImage(w, s.Want, s.Width, s.Height), playImage(w, s.Got, s.Width, s.Height)
			if dir := os.Getenv("NSGO_CANVAS_PNG"); dir != "" {
				for name, img := range map[string]*image.RGBA{"want": want, "got": got} {
					if f, err := os.Create(dir + "/linux-" + s.Name + "-" + name + ".png"); err == nil {
						png.Encode(f, img)
						f.Close()
					}
				}
			}
			if msg := s.Compare(want, got); msg != "" {
				t.Error(msg)
			}
		})
	}
}

func TestAtlasBatchMatchesImages(t *testing.T) {
	if err := openLibs(); err != nil {
		t.Skip(err)
	}
	w := &window{animator: driver.NewAnimator(nil), env: driver.Environment{PixelRatio: canvastest.Scale}}
	p := canvastest.AtlasBatchPair(w)
	want, got := playImage(w, p.Want, p.Width, p.Height), playImage(w, p.Got, p.Width, p.Height)
	if msg := p.Compare(want, got); msg != "" {
		t.Error(msg)
	}
}
