//go:build darwin

package apple

import (
	"errors"
	"math"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/objcblock"
)

var (
	cgPDFDocumentCreateWithProvider func(provider uintptr) uintptr
	cgPDFDocumentGetPage            func(doc uintptr, number uintptr) uintptr
	cgPDFPageGetBoxRect             func(page uintptr, box int32) CGRect
	cgContextDrawPDFPage            func(ctx, page uintptr)
)

var loadPDFOnce sync.Once

func loadPDF() {
	loadPDFOnce.Do(func() {
		cg := load("/System/Library/Frameworks/CoreGraphics.framework/CoreGraphics")
		purego.RegisterLibFunc(&cgPDFDocumentCreateWithProvider, cg, "CGPDFDocumentCreateWithProvider")
		purego.RegisterLibFunc(&cgPDFDocumentGetPage, cg, "CGPDFDocumentGetPage")
		purego.RegisterLibFunc(&cgPDFPageGetBoxRect, cg, "CGPDFPageGetBoxRect")
		purego.RegisterLibFunc(&cgContextDrawPDFPage, cg, "CGContextDrawPDFPage")
	})
}

// Snapshot renders the page to a PNG and calls done on the main thread, or on a worker once it has the pixels: its viewport through takeSnapshotWithConfiguration, or its whole document through createPDFWithConfiguration, a single page as tall as the document, drawn at scale pixels a point. WebKit renders the page in its own process, so neither needs the view on screen. Call it on the main thread.
func (w *Web) Snapshot(opts driver.WebSnapshot, scale float64, done func([]byte, error)) {
	if w.web == 0 {
		done(nil, errors.New("apple: the web view has no page"))
		return
	}
	if scale <= 0 {
		scale = 1
	}
	if opts.FullPage {
		w.snapshotDocument(scale, done)
		return
	}
	answer := objcblock.New(func(_ objc.Block, image, failure objc.ID) {
		if image == 0 {
			done(nil, snapshotError(failure))
			return
		}
		var cg uintptr
		if objc.Send[bool](image, sel("respondsToSelector:"), sel("CGImage")) {
			cg = uintptr(image.Send(sel("CGImage"))) // UIImage
		} else {
			cg = uintptr(image.Send(sel("CGImageForProposedRect:context:hints:"), uintptr(0), objc.ID(0), objc.ID(0))) // NSImage
		}
		if cg == 0 {
			done(nil, errors.New("apple: the web view rendered no pixels"))
			return
		}
		cg = Retain(cg)
		go func() {
			defer Release(cg)
			done(PNGImage(cg))
		}()
	})
	defer answer.Release()
	w.web.Send(sel("takeSnapshotWithConfiguration:completionHandler:"), objc.ID(0), answer)
}

func (w *Web) snapshotDocument(scale float64, done func([]byte, error)) {
	answer := objcblock.New(func(_ objc.Block, pdf, failure objc.ID) {
		if pdf == 0 {
			done(nil, snapshotError(failure))
			return
		}
		data := Bytes(pdf)
		go func() { done(rasterizePDF(data, scale)) }()
	})
	defer answer.Release()
	w.web.Send(sel("createPDFWithConfiguration:completionHandler:"), objc.ID(0), answer)
}

func snapshotError(failure objc.ID) error {
	if failure == 0 {
		return errors.New("apple: the web view rendered no pixels")
	}
	return errors.New("apple: " + GoString(failure.Send(sel("localizedDescription"))))
}

// rasterizePDF draws the first page of pdf at scale pixels a point and encodes it as a PNG.
func rasterizePDF(pdf []byte, scale float64) ([]byte, error) {
	if len(pdf) == 0 {
		return nil, errors.New("apple: the web view rendered no page")
	}
	loadPDF()
	cfData := cfDataCreate(0, &pdf[0], len(pdf))
	defer Release(cfData)
	provider := cgDataProviderCreateWithData(cfData)
	defer Release(provider)
	doc := cgPDFDocumentCreateWithProvider(provider)
	if doc == 0 {
		return nil, errors.New("apple: the web view's page does not read as a PDF")
	}
	defer Release(doc)
	page := cgPDFDocumentGetPage(doc, 1)
	if page == 0 {
		return nil, errors.New("apple: the web view rendered no page")
	}
	const mediaBox = 0 // kCGPDFMediaBox
	box := cgPDFPageGetBoxRect(page, mediaBox)
	width, height := int(math.Ceil(box.Size.Width*scale)), int(math.Ceil(box.Size.Height*scale))
	if width <= 0 || height <= 0 {
		return nil, errors.New("apple: the web view's page has no size")
	}
	bitmapsLoaded.Do(loadBitmaps)
	const premultipliedFirst, byteOrder32Little = 2, 2 << 12
	ctx := cgBitmapContextCreate(0, uintptr(width), uintptr(height), 8, uintptr(width*4), srgb, premultipliedFirst|byteOrder32Little)
	if ctx == 0 {
		return nil, errors.New("apple: the web view's page is too large to render")
	}
	defer Release(ctx)
	cgContextScaleCTM(ctx, scale, scale)
	cgContextTranslateCTM(ctx, -box.Origin.X, -box.Origin.Y)
	cgContextDrawPDFPage(ctx, page)
	image := cgBitmapContextCreateImage(ctx)
	defer Release(image)
	return PNGImage(image)
}
