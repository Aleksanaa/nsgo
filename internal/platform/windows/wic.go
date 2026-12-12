//go:build windows

package windows

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"runtime"
	"syscall"
	"unsafe"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/imagedecode"
)

var (
	wicConvertBitmapSource = syscall.NewLazyDLL("windowscodecs.dll").NewProc("WICConvertBitmapSource")
	wicAllocate            = ole32.NewProc("CoTaskMemAlloc")
	wicFree                = ole32.NewProc("CoTaskMemFree")
	wicFactoryClass        = parseGUID("cacaf262-9370-4615-a13b-9f5539da4c0a")
	wicFactoryInterface    = parseGUID("ec5ec8a9-c395-4314-9c77-54d7a935ff70")
	wicPBGRA               = parseGUID("6fddc324-4e03-4bfe-b185-3d77768dc910")
)

const (
	wicCreateDecoderFromStream = 4
	wicCreateStream            = 14
	wicCreateScaler            = 11
	wicScalerInitialize        = 8
	wicStreamFromMemory        = 16
	wicDecoderFrame            = 13
	wicSourceSize              = 3
	wicSourceCopyPixels        = 7
)

// wicStill keeps APNG on the compositing decoder, including its distinct
// default image when the first animation frame follows IDAT.
func wicStill(data []byte) bool {
	switch imagedecode.Sniff(data) {
	case imagedecode.JPEG:
		return true
	case imagedecode.PNG:
		for b := data[8:]; len(b) >= 12; {
			n := uint64(binary.BigEndian.Uint32(b)) + 12
			if n > uint64(len(b)) {
				return false
			}
			switch string(b[4:8]) {
			case "acTL":
				return false
			case "IDAT":
				return true
			}
			b = b[int(n):]
		}
	}
	return false
}

// wicAdditionalBitmap recognizes BMP, classic TIFF and ICO by signature.
func wicAdditionalBitmap(data []byte) bool {
	return len(data) >= 14 && bytes.HasPrefix(data, []byte("BM")) ||
		len(data) >= 8 && (bytes.HasPrefix(data, []byte("II\x2a\x00")) || bytes.HasPrefix(data, []byte("MM\x00\x2a"))) ||
		len(data) >= 6 && bytes.HasPrefix(data, []byte("\x00\x00\x01\x00")) && binary.LittleEndian.Uint16(data[4:]) != 0
}

// decodeWIC completes the pipeline on one COM thread. Only owned pixels
// cross back to callers, so decoder interfaces never cross apartments.
func decodeWIC(ctx context.Context, data []byte, request imageDecodeRequest) (*picture, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(data) == 0 || uint64(len(data)) > uint64(^uint32(0)) {
		return nil, imagedecode.ErrFormat
	}
	if imagedecode.Sniff(data) == imagedecode.GIF {
		var err error
		data, err = imagedecode.LimitGIF(data, request.still)
		if err != nil {
			return nil, err
		}
	}
	factory, closeFactory, err := openWICFactory()
	if err != nil {
		return nil, err
	}
	defer closeFactory()
	if imagedecode.Sniff(data) == imagedecode.WebP {
		animation, err := imagedecode.ParseWebPAnimation(data, request.still)
		if err != nil {
			return nil, err
		}
		if animation != nil {
			return decodeWICWebP(ctx, factory, animation, request)
		}
	}
	return decodeWICBitmap(ctx, factory, data, request)
}

// openWICFactory keeps its COM apartment on the calling thread until close runs.
func openWICFactory() (*comObject, func(), error) {
	runtime.LockOSThread()
	// A RenderDrawing caller can already own an STA apartment.
	hr, _, _ := coInitializeEx.Call(0, coinitMultithreaded)
	if failed(hr) && hr != rpcEChangedMode {
		runtime.UnlockOSThread()
		return nil, nil, hresultError("windows: initialize image decoder", hr)
	}
	var factory *comObject
	closeFactory := func() {
		factory.release()
		if !failed(hr) {
			coUninitialize.Call()
		}
		runtime.UnlockOSThread()
	}
	if result, _, _ := coCreateInstance.Call(uintptr(unsafe.Pointer(&wicFactoryClass)), 0, clsctxInprocServer,
		uintptr(unsafe.Pointer(&wicFactoryInterface)), uintptr(unsafe.Pointer(&factory))); failed(result) {
		closeFactory()
		return nil, nil, hresultError("windows: create image factory", result)
	}
	return factory, closeFactory, nil
}

// openWICDecoder keeps the bytes backing its stream alive until close runs.
func openWICDecoder(factory *comObject, data []byte) (*comObject, func(), error) {
	if len(data) == 0 || uint64(len(data)) > uint64(^uint32(0)) {
		return nil, nil, imagedecode.ErrFormat
	}
	var stream *comObject
	if hr := factory.call(wicCreateStream, uintptr(unsafe.Pointer(&stream))); failed(hr) {
		return nil, nil, hresultError("windows: create image stream", hr)
	}
	var decoder *comObject
	closeDecoder := func() {
		decoder.release()
		stream.release()
		runtime.KeepAlive(data)
	}
	if hr := stream.call(wicStreamFromMemory, uintptr(unsafe.Pointer(&data[0])), uintptr(len(data))); failed(hr) {
		closeDecoder()
		return nil, nil, hresultError("windows: open image stream", hr)
	}
	if hr := factory.call(wicCreateDecoderFromStream, stream.ptr(), 0, 0, uintptr(unsafe.Pointer(&decoder))); failed(hr) {
		closeDecoder()
		return nil, nil, hresultError("windows: create image decoder", hr)
	}
	return decoder, closeDecoder, nil
}

// wicFirstFrame selects the first TIFF page or first ICO entry consistently
// for both display and size queries, regardless of the view's size.
func wicFirstFrame(decoder *comObject) (*comObject, error) {
	var frame *comObject
	if hr := decoder.call(wicDecoderFrame, 0, uintptr(unsafe.Pointer(&frame))); failed(hr) {
		return nil, hresultError("windows: read image frame", hr)
	}
	return frame, nil
}

func wicFrameSize(frame *comObject) (uint32, uint32, error) {
	var width, height uint32
	if hr := frame.call(wicSourceSize, uintptr(unsafe.Pointer(&width)), uintptr(unsafe.Pointer(&height))); failed(hr) {
		return 0, 0, hresultError("windows: read image size", hr)
	}
	if width == 0 || height == 0 {
		return 0, 0, imagedecode.ErrFormat
	}
	return width, height, nil
}

func wicImageSize(data []byte) (driver.Size, error) {
	if !wicAdditionalBitmap(data) {
		return imagedecode.Size(data)
	}
	factory, closeFactory, err := openWICFactory()
	if err != nil {
		return driver.Size{}, err
	}
	defer closeFactory()
	decoder, closeDecoder, err := openWICDecoder(factory, data)
	if err != nil {
		return driver.Size{}, err
	}
	defer closeDecoder()
	frame, err := wicFirstFrame(decoder)
	if err != nil {
		return driver.Size{}, err
	}
	defer frame.release()
	width, height, err := wicFrameSize(frame)
	return driver.Size{Width: driver.Points(width), Height: driver.Points(height)}, err
}

func decodeWICBitmap(ctx context.Context, factory *comObject, data []byte, request imageDecodeRequest) (*picture, error) {
	decoder, closeDecoder, err := openWICDecoder(factory, data)
	if err != nil {
		return nil, err
	}
	defer closeDecoder()
	if imagedecode.Sniff(data) == imagedecode.GIF {
		return decodeWICGIF(ctx, decoder, data, request)
	}
	frame, err := wicFirstFrame(decoder)
	if err != nil {
		return nil, err
	}
	defer frame.release()
	width, height, err := wicFrameSize(frame)
	if err != nil {
		return nil, err
	}
	if uint64(width)*uint64(height) > imagedecode.MaxBitmapPixels {
		return nil, imagedecode.ErrTooLarge
	}
	var source *comObject
	if hr, _, _ := wicConvertBitmapSource.Call(uintptr(unsafe.Pointer(&wicPBGRA)), frame.ptr(), uintptr(unsafe.Pointer(&source))); failed(hr) {
		return nil, hresultError("windows: convert image pixels", hr)
	}
	defer source.release()
	outputWidth, outputHeight := request.size(int(width), int(height))
	if outputWidth != int(width) || outputHeight != int(height) {
		var scaler *comObject
		if hr := factory.call(wicCreateScaler, uintptr(unsafe.Pointer(&scaler))); failed(hr) {
			return nil, hresultError("windows: create image scaler", hr)
		}
		defer scaler.release()
		const interpolationFant = 3
		// Filter premultiplied colors so transparent RGB never bleeds into edges.
		if hr := scaler.call(wicScalerInitialize, source.ptr(), uintptr(outputWidth), uintptr(outputHeight), interpolationFant); failed(hr) {
			return nil, hresultError("windows: scale image", hr)
		}
		source = scaler
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	pic, err := newWICPicture(outputWidth, outputHeight, 1, driver.Size{Width: driver.Points(width), Height: driver.Points(height)})
	if err != nil {
		return nil, err
	}
	defer runtime.KeepAlive(pic)
	if hr := source.call(wicSourceCopyPixels, 0, uintptr(outputWidth)*4, uintptr(len(pic.frames[0].Pix)), pic.native); failed(hr) {
		pic.free()
		return nil, hresultError("windows: decode image pixels", hr)
	}
	if err := ctx.Err(); err != nil {
		pic.free()
		return nil, err
	}
	return pic, nil
}

func allocateWICPixels(n int) (uintptr, []byte, error) {
	mem, _, _ := wicAllocate.Call(uintptr(n))
	if mem == 0 {
		return 0, nil, errors.New("windows: allocate image pixels")
	}
	return mem, unsafe.Slice(*(**byte)(unsafe.Pointer(&mem)), n), nil
}

func newWICPicture(width, height, count int, size driver.Size) (*picture, error) {
	frameBytes := width * height * 4
	mem, pixels, err := allocateWICPixels(frameBytes * count)
	if err != nil {
		return nil, err
	}
	pic := &picture{width: width, height: height, native: mem, size: size, frames: make([]imagedecode.Frame, count)}
	for i := range pic.frames {
		pic.frames[i].Pix = pixels[i*frameBytes : (i+1)*frameBytes : (i+1)*frameBytes]
	}
	pic.cleanup = runtime.AddCleanup(pic, freeWICPixels, mem)
	return pic, nil
}

func freeWICPixels(mem uintptr) {
	wicFree.Call(mem)
}

func (p *picture) hold() *picture {
	p.refs++
	return p
}

func (p *picture) release() {
	if p != nil && p.native != 0 {
		p.refs--
		if p.refs == 0 {
			p.free()
		}
	}
}

func (p *picture) free() {
	if p != nil && p.native != 0 {
		p.cleanup.Stop()
		freeWICPixels(p.native)
		p.native = 0
		p.frames = nil
	}
}
