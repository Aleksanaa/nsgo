//go:build darwin

package apple

import (
	"fmt"
	"sync"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/nsgo-dev/nsgo/internal/driver"
)

// Importing IOSurfaces and the CVPixelBuffers they back, such as VideoToolbox's frames, as textures (gpu.ExternalIOSurface, #2740).

const (
	mtlPixelFormatR16Unorm  = 20
	mtlPixelFormatRG16Unorm = 60
)

var (
	ioSurfacesLoaded  sync.Once
	ioSurfacesFailure error
	cfTypeOf          func(uintptr) uintptr
	ioSurfaceTypeID   uintptr
	cvPixelBufferType uintptr
	cvPixelBufferSurf func(uintptr) uintptr
	ioSurfacePlanes   func(uintptr) uintptr
	ioSurfaceWidth    func(uintptr) uintptr
	ioSurfaceHeight   func(uintptr) uintptr
	ioSurfacePlaneW   func(uintptr, uintptr) uintptr
	ioSurfacePlaneH   func(uintptr, uintptr) uintptr
	ioSurfaceFormat   func(uintptr) uint32
)

func loadIOSurfaces() error {
	ioSurfacesLoaded.Do(func() {
		cf, err := purego.Dlopen("/System/Library/Frameworks/CoreFoundation.framework/CoreFoundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			ioSurfacesFailure = err
			return
		}
		ios, err := purego.Dlopen("/System/Library/Frameworks/IOSurface.framework/IOSurface", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			ioSurfacesFailure = err
			return
		}
		cv, err := purego.Dlopen("/System/Library/Frameworks/CoreVideo.framework/CoreVideo", purego.RTLD_NOW|purego.RTLD_GLOBAL)
		if err != nil {
			ioSurfacesFailure = err
			return
		}
		reg := purego.RegisterLibFunc
		registerSyscall(&cfTypeOf, cf, "CFGetTypeID")
		var typeID func() uintptr
		reg(&typeID, ios, "IOSurfaceGetTypeID")
		ioSurfaceTypeID = typeID()
		reg(&typeID, cv, "CVPixelBufferGetTypeID")
		cvPixelBufferType = typeID()
		registerSyscall(&cvPixelBufferSurf, cv, "CVPixelBufferGetIOSurface")
		registerSyscall(&ioSurfacePlanes, ios, "IOSurfaceGetPlaneCount")
		registerSyscall(&ioSurfaceWidth, ios, "IOSurfaceGetWidth")
		registerSyscall(&ioSurfaceHeight, ios, "IOSurfaceGetHeight")
		reg(&ioSurfacePlaneW, ios, "IOSurfaceGetWidthOfPlane")
		reg(&ioSurfacePlaneH, ios, "IOSurfaceGetHeightOfPlane")
		reg(&ioSurfaceFormat, ios, "IOSurfaceGetPixelFormat")
	})
	return ioSurfacesFailure
}

// fourCC is a Core Video pixel format type, such as '420v'.
func fourCC(s string) uint32 {
	return uint32(s[0])<<24 | uint32(s[1])<<16 | uint32(s[2])<<8 | uint32(s[3])
}

// ioSurfacePlaneFormat is the format a plane of an IOSurface in Core Video pixel format pixel samples as, or GPUFormatUndefined for a format Metal cannot import.
func ioSurfacePlaneFormat(pixel uint32, plane uint32) driver.GPUTextureFormat {
	switch pixel {
	case fourCC("420v"), fourCC("420f"), fourCC("422v"), fourCC("422f"), fourCC("444v"), fourCC("444f"):
		// 8-bit bi-planar Y'CbCr, as NV12 is.
		return [2]driver.GPUTextureFormat{driver.GPUFormatR8Unorm, driver.GPUFormatRG8Unorm}[min(plane, 1)]
	case fourCC("x420"), fourCC("xf20"), fourCC("x422"), fourCC("xf22"), fourCC("x444"), fourCC("xf44"):
		// 10-bit bi-planar Y'CbCr in the high bits of 16, as P010 is.
		return [2]driver.GPUTextureFormat{driver.GPUFormatR16Unorm, driver.GPUFormatRG16Unorm}[min(plane, 1)]
	case fourCC("BGRA"):
		return driver.GPUFormatBGRA8Unorm
	case fourCC("RGBA"):
		return driver.GPUFormatRGBA8Unorm
	case fourCC("L008"):
		return driver.GPUFormatR8Unorm
	case fourCC("2C08"):
		return driver.GPUFormatRG8Unorm
	case fourCC("L016"):
		return driver.GPUFormatR16Unorm
	case fourCC("2C16"):
		return driver.GPUFormatRG16Unorm
	}
	return driver.GPUFormatUndefined
}

// importTexture makes a texture of the plane of the IOSurface ext names. The texture holds the surface, and the command buffers that sample it hold the texture, so the surface outlives the frames already committed when GPUOpDestroyTexture releases it.
func importTexture(dev objc.ID, ext *driver.GPUExternalTextureDesc) (objc.ID, error) {
	if dev == 0 {
		return 0, fmt.Errorf("metal: no active Metal device")
	}
	if ext.Kind != driver.GPUExternalIOSurface {
		return 0, fmt.Errorf("metal: only IOSurfaces can be imported, not textures of kind %d", ext.Kind)
	}
	if err := loadIOSurfaces(); err != nil {
		return 0, fmt.Errorf("metal: IOSurfaces cannot be imported: %v", err)
	}
	surface := ext.Handle
	switch cfTypeOf(surface) {
	case ioSurfaceTypeID:
	case cvPixelBufferType:
		if surface = cvPixelBufferSurf(surface); surface == 0 {
			return 0, fmt.Errorf("metal: the imported CVPixelBuffer is not backed by an IOSurface")
		}
	default:
		return 0, fmt.Errorf("metal: the imported handle is neither an IOSurface nor a CVPixelBuffer")
	}
	pixel := ioSurfaceFormat(surface)
	planes := uint32(ioSurfacePlanes(surface))
	w, h := uint32(ioSurfaceWidth(surface)), uint32(ioSurfaceHeight(surface))
	if planes > 0 {
		if ext.Plane >= planes {
			return 0, fmt.Errorf("metal: the imported IOSurface has %d planes, not plane %d", planes, ext.Plane)
		}
		w, h = uint32(ioSurfacePlaneW(surface, uintptr(ext.Plane))), uint32(ioSurfacePlaneH(surface, uintptr(ext.Plane)))
	} else if ext.Plane != 0 {
		return 0, fmt.Errorf("metal: the imported IOSurface has one plane, not plane %d", ext.Plane)
	}
	if f := ioSurfacePlaneFormat(pixel, ext.Plane); f != ext.Format {
		return 0, fmt.Errorf("metal: plane %d of an IOSurface in pixel format %q cannot be sampled as %s", ext.Plane, string([]byte{byte(pixel >> 24), byte(pixel >> 16), byte(pixel >> 8), byte(pixel)}), ext.Format)
	}
	if w != ext.Width || h != ext.Height {
		return 0, fmt.Errorf("metal: plane %d of the imported IOSurface is %dx%d, not %dx%d", ext.Plane, w, h, ext.Width, ext.Height)
	}
	d := objc.ID(Class("MTLTextureDescriptor")).Send(selNew)
	defer d.Send(selRelease)
	d.Send(sel("setTextureType:"), uint(mtlTextureType2D))
	d.Send(sel("setPixelFormat:"), gpuPixelFormat(ext.Format))
	d.Send(sel("setWidth:"), uint(w))
	d.Send(sel("setHeight:"), uint(h))
	d.Send(sel("setUsage:"), uint(mtlTextureUsageShaderRead))
	// The descriptor keeps its default storage mode, managed on macOS and shared on iOS, which IOSurface textures need.
	t := dev.Send(sel("newTextureWithDescriptor:iosurface:plane:"), d, surface, uint(ext.Plane))
	if t == 0 {
		return 0, fmt.Errorf("metal: no texture could be made of plane %d of the imported IOSurface", ext.Plane)
	}
	return t, nil
}
