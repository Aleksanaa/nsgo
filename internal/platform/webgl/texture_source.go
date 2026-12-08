//go:build js && wasm

package webgl

import (
	"fmt"
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
)

func (b *Backend) registerFunc(fn js.Func) *js.Func {
	f := fn
	b.pendingFuncs[&f] = struct{}{}
	return &f
}

func (b *Backend) releaseFunc(f *js.Func) {
	if f == nil {
		return
	}
	if _, ok := b.pendingFuncs[f]; ok {
		delete(b.pendingFuncs, f)
		f.Release()
	}
}

func (b *Backend) promiseThen(p js.Value, onResolve func(js.Value), onReject func(js.Value)) {
	if !p.Truthy() || b.destroyed {
		if onReject != nil {
			onReject(js.ValueOf("invalid promise"))
		}
		return
	}
	var resPtr, rejPtr *js.Func
	resFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		b.releaseFunc(resPtr)
		b.releaseFunc(rejPtr)
		var v js.Value
		if len(args) > 0 {
			v = args[0]
		}
		if onResolve != nil {
			onResolve(v)
		}
		return nil
	})
	rejFn := js.FuncOf(func(_ js.Value, args []js.Value) any {
		b.releaseFunc(resPtr)
		b.releaseFunc(rejPtr)
		var v js.Value
		if len(args) > 0 {
			v = args[0]
		}
		if onReject != nil {
			onReject(v)
		}
		return nil
	})
	resPtr = b.registerFunc(resFn)
	rejPtr = b.registerFunc(rejFn)
	p.Call("then", *resPtr, *rejPtr)
}

func (b *Backend) execCreateTextureFromSource(op driver.GPUResourceOp) {
	if op.TextureSource == nil {
		return
	}
	ts := *op.TextureSource
	texID := op.ID
	gen := b.ctrl.Generation

	emitErr := func(code driver.GPUErrorCode, imgErr, msg string) {
		if b.destroyed || b.ctrl.Generation != gen || ts.RequestID == 0 {
			return
		}
		b.report(&driver.GPUEvent{
			Kind:       driver.GPUEventTextureSource,
			Generation: gen,
			RequestID:  ts.RequestID,
			TextureID:  texID,
			ErrorCode:  code,
			ImageError: imgErr,
			Message:    msg,
		})
	}

	g := js.Global()
	if !g.Get("createImageBitmap").Truthy() {
		emitErr(driver.GPUErrorUnsupported, "", "webgl2: createImageBitmap is unavailable")
		return
	}

	premult := "premultiply"
	if ts.AlphaMode == driver.GPUAlphaStraight {
		premult = "none"
	}
	bitmapOpts := map[string]any{
		"premultiplyAlpha":     premult,
		"colorSpaceConversion": "default",
	}

	uploadBitmap := func(bitmap js.Value) {
		if bitmap.Truthy() {
			defer bitmap.Call("close")
		}
		if b.destroyed || !b.gl.Truthy() || b.ctrl.Generation != gen {
			return
		}
		if !bitmap.Truthy() {
			emitErr(driver.GPUErrorFailed, driver.ImageDecode, "webgl2: createImageBitmap returned empty bitmap")
			return
		}
		w := bitmap.Get("width").Int()
		h := bitmap.Get("height").Int()
		if w <= 0 || h <= 0 {
			emitErr(driver.GPUErrorFailed, driver.ImageDecode, "webgl2: decoded image has empty dimensions")
			return
		}
		maxDim := b.ctrl.Limits().MaxTextureDimension2D
		if maxDim > 0 && (uint32(w) > maxDim || uint32(h) > maxDim) {
			emitErr(driver.GPUErrorInvalidDescriptor, "", fmt.Sprintf("webgl2: decoded texture %dx%d exceeds limit %d", w, h, maxDim))
			return
		}
		fullMips := driver.GPUMipLevels(uint32(w), uint32(h))
		mips := ts.MipLevels
		if ts.GenerateMipmaps {
			if mips == 0 {
				mips = fullMips
			} else if mips > fullMips {
				emitErr(driver.GPUErrorInvalidDescriptor, "", fmt.Sprintf("webgl2: texture mip levels %d exceed maximum %d for %dx%d", mips, fullMips, w, h))
				return
			}
		} else {
			if mips == 0 {
				mips = 1
			} else if mips > fullMips {
				emitErr(driver.GPUErrorInvalidDescriptor, "", fmt.Sprintf("webgl2: texture mip levels %d exceed maximum %d for %dx%d", mips, fullMips, w, h))
				return
			}
		}

		gl := b.gl
		if old, ok := b.textures[texID]; ok {
			if old.isRB {
				gl.Call("deleteRenderbuffer", old.glRB)
			} else {
				gl.Call("deleteTexture", old.glTex)
			}
			delete(b.textures, texID)
		}

		info := glFormatInfo(ts.Format)
		glTex := gl.Call("createTexture")
		gl.Call("bindTexture", int(glTexture2D), glTex)
		gl.Call("texStorage2D", int(glTexture2D), int(mips), int(info.InternalFormat), w, h)
		gl.Call("pixelStorei", int(glUnpackAlignment), 1)
		gl.Call("pixelStorei", int(glUnpackRowLength), 0)
		gl.Call("texSubImage2D", int(glTexture2D), 0, 0, 0, w, h, int(info.Format), int(info.Type), bitmap)
		if ts.GenerateMipmaps && mips > 1 {
			gl.Call("generateMipmap", int(glTexture2D))
		}
		gl.Call("texParameteri", int(glTexture2D), int(glTextureMinFilter), int(glNearest))
		gl.Call("texParameteri", int(glTexture2D), int(glTextureMagFilter), int(glNearest))
		gl.Call("texParameteri", int(glTexture2D), int(glTextureWrapS), int(glClampToEdge))
		gl.Call("texParameteri", int(glTexture2D), int(glTextureWrapT), int(glClampToEdge))
		gl.Call("bindTexture", int(glTexture2D), js.Null())

		texDesc := driver.GPUTextureDesc{
			Label:       ts.Label,
			Dimension:   driver.GPUDim2D,
			Width:       uint32(w),
			Height:      uint32(h),
			Layers:      1,
			MipLevels:   mips,
			SampleCount: 1,
			Format:      ts.Format,
			Usage:       ts.Usage,
		}
		b.textures[texID] = &gl2Texture{glTex: glTex, target: glTexture2D, info: info, desc: texDesc}

		if ts.RequestID != 0 {
			b.report(&driver.GPUEvent{
				Kind:       driver.GPUEventTextureSource,
				Generation: gen,
				RequestID:  ts.RequestID,
				TextureID:  texID,
				Width:      w,
				Height:     h,
				MipLevels:  mips,
			})
		}
	}

	decodeBlob := func(blob js.Value) {
		if b.destroyed || b.ctrl.Generation != gen {
			return
		}
		p := g.Call("createImageBitmap", blob, bitmapOpts)
		b.promiseThen(p, uploadBitmap, func(errVal js.Value) {
			emitErr(driver.GPUErrorFailed, driver.ImageDecode, "webgl2: image decode failed: "+jsValError(errVal))
		})
	}

	if len(ts.Source.Data) > 0 {
		arr := g.Get("Uint8Array").New(len(ts.Source.Data))
		js.CopyBytesToJS(arr, ts.Source.Data)
		blob := g.Get("Blob").New([]any{arr})
		decodeBlob(blob)
		return
	}

	uri := ts.Source.URI
	if uri == "" {
		emitErr(driver.GPUErrorInvalidDescriptor, "", "webgl2: empty image source")
		return
	}
	isDataURI := strings.HasPrefix(uri, "data:")
	fetchURL := uri
	if path, ok := strings.CutPrefix(uri, "asset:"); ok {
		if b.resolveAsset != nil {
			fetchURL = b.resolveAsset(path)
		} else {
			fetchURL = strings.TrimPrefix(path, "/")
		}
	}
	fetchErrKind := driver.ImageNetwork
	if isDataURI {
		fetchErrKind = driver.ImageDecode
	}
	fetchPromise := g.Call("fetch", fetchURL)
	b.promiseThen(fetchPromise, func(resp js.Value) {
		if b.destroyed || b.ctrl.Generation != gen {
			return
		}
		if !resp.Truthy() || !resp.Get("ok").Bool() {
			status := 0
			if resp.Truthy() {
				status = resp.Get("status").Int()
			}
			emitErr(driver.GPUErrorFailed, fetchErrKind, fmt.Sprintf("webgl2: HTTP %d fetching image", status))
			return
		}
		b.promiseThen(resp.Call("blob"), decodeBlob, func(errVal js.Value) {
			emitErr(driver.GPUErrorFailed, fetchErrKind, "webgl2: failed reading image response: "+jsValError(errVal))
		})
	}, func(errVal js.Value) {
		emitErr(driver.GPUErrorFailed, fetchErrKind, "webgl2: failed fetching image: "+jsValError(errVal))
	})
}

func jsValError(v js.Value) string {
	if !v.Truthy() {
		return "unknown error"
	}
	if v.Type() == js.TypeString {
		return v.String()
	}
	if msg := v.Get("message"); msg.Type() == js.TypeString && msg.String() != "" {
		return msg.String()
	}
	return v.String()
}
