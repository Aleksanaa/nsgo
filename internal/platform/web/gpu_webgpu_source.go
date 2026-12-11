//go:build js && wasm

package web

import (
	"fmt"
	"strings"
	"syscall/js"

	"github.com/nsgo-dev/nsgo/internal/driver"
	"github.com/nsgo-dev/nsgo/internal/platform/webgl"
)

const webgpuMipmapWGSL = `
struct VSOut {
	@builtin(position) pos: vec4<f32>,
	@location(0) uv: vec2<f32>,
};

@vertex fn vs_main(@builtin(vertex_index) i: u32) -> VSOut {
	var out: VSOut;
	let u = f32((i & 1u) << 1u);
	let v = f32(i & 2u);
	out.pos = vec4<f32>(u * 2.0 - 1.0, 1.0 - v * 2.0, 0.0, 1.0);
	out.uv = vec2<f32>(u, v);
	return out;
}

@group(0) @binding(0) var srcTex: texture_2d<f32>;
@group(0) @binding(1) var srcSamp: sampler;

@fragment fn fs_main(in: VSOut) -> @location(0) vec4<f32> {
	return textureSample(srcTex, srcSamp, in.uv);
}
`

func (b *webgpuBackend) mipmapPipeline(format driver.GPUTextureFormat) js.Value {
	if b.mipmapPipes == nil {
		b.mipmapPipes = map[driver.GPUTextureFormat]js.Value{}
	}
	if p, ok := b.mipmapPipes[format]; ok && p.Truthy() {
		return p
	}
	if !b.mipmapShader.Truthy() {
		b.mipmapShader = b.device.Call("createShaderModule", map[string]any{
			"code": webgpuMipmapWGSL,
		})
	}
	if !b.mipmapSampler.Truthy() {
		b.mipmapSampler = b.device.Call("createSampler", map[string]any{
			"minFilter":    "linear",
			"magFilter":    "linear",
			"addressModeU": "clamp-to-edge",
			"addressModeV": "clamp-to-edge",
		})
	}
	pipe := b.device.Call("createRenderPipeline", map[string]any{
		"layout": "auto",
		"vertex": map[string]any{
			"module":     b.mipmapShader,
			"entryPoint": "vs_main",
		},
		"fragment": map[string]any{
			"module":     b.mipmapShader,
			"entryPoint": "fs_main",
			"targets": []any{
				map[string]any{"format": wgslTextureFormat(format)},
			},
		},
		"primitive": map[string]any{
			"topology": "triangle-list",
		},
	})
	b.mipmapPipes[format] = pipe
	return pipe
}

func (b *webgpuBackend) generateMipmaps2D(gpuTex js.Value, format driver.GPUTextureFormat, mipLevels uint32) {
	if mipLevels <= 1 {
		return
	}
	pipe := b.mipmapPipeline(format)
	layout := pipe.Call("getBindGroupLayout", 0)
	enc := b.device.Call("createCommandEncoder")
	for mip := uint32(1); mip < mipLevels; mip++ {
		srcView := gpuTex.Call("createView", map[string]any{
			"baseMipLevel":  int(mip - 1),
			"mipLevelCount": 1,
		})
		dstView := gpuTex.Call("createView", map[string]any{
			"baseMipLevel":  int(mip),
			"mipLevelCount": 1,
		})
		bg := b.device.Call("createBindGroup", map[string]any{
			"layout": layout,
			"entries": []any{
				map[string]any{"binding": 0, "resource": srcView},
				map[string]any{"binding": 1, "resource": b.mipmapSampler},
			},
		})
		rp := enc.Call("beginRenderPass", map[string]any{
			"colorAttachments": []any{
				map[string]any{
					"view":       dstView,
					"loadOp":     "clear",
					"storeOp":    "store",
					"clearValue": map[string]any{"r": 0, "g": 0, "b": 0, "a": 0},
				},
			},
		})
		rp.Call("setPipeline", pipe)
		rp.Call("setBindGroup", 0, bg)
		rp.Call("draw", 3, 1, 0, 0)
		rp.Call("end")
	}
	b.queue.Call("submit", []any{enc.Call("finish")})
}

func (b *webgpuBackend) execCreateTextureFromSource(op driver.GPUResourceOp) {
	if op.TextureSource == nil {
		return
	}
	ts := *op.TextureSource
	texID := op.ID
	gen := b.g.ctrl.Generation

	emitErr := func(code driver.GPUErrorCode, imgErr, msg string) {
		if b.destroyed || b.g.ctrl.State == webgl.StateDestroyed || b.g.ctrl.Generation != gen || ts.RequestID == 0 {
			return
		}
		b.g.emitEvent(&driver.GPUEvent{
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
		emitErr(driver.GPUErrorUnsupported, "", "webgpu: createImageBitmap is unavailable")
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
		if b.destroyed || !b.device.Truthy() || b.g.ctrl.State == webgl.StateDestroyed || b.g.ctrl.Generation != gen {
			return
		}
		if !bitmap.Truthy() {
			emitErr(driver.GPUErrorFailed, driver.ImageDecode, "webgpu: createImageBitmap returned empty bitmap")
			return
		}
		w := bitmap.Get("width").Int()
		h := bitmap.Get("height").Int()
		if w <= 0 || h <= 0 {
			emitErr(driver.GPUErrorFailed, driver.ImageDecode, "webgpu: decoded image has empty dimensions")
			return
		}
		maxDim := b.g.ctrl.Limits().MaxTextureDimension2D
		if maxDim > 0 && (uint32(w) > maxDim || uint32(h) > maxDim) {
			emitErr(driver.GPUErrorInvalidDescriptor, "", fmt.Sprintf("webgpu: decoded texture %dx%d exceeds limit %d", w, h, maxDim))
			return
		}
		fullMips := driver.GPUMipLevels(uint32(w), uint32(h))
		mips := ts.MipLevels
		if ts.GenerateMipmaps {
			if mips == 0 {
				mips = fullMips
			} else if mips > fullMips {
				emitErr(driver.GPUErrorInvalidDescriptor, "", fmt.Sprintf("webgpu: texture mip levels %d exceed maximum %d for %dx%d", mips, fullMips, w, h))
				return
			}
		} else {
			if mips == 0 {
				mips = 1
			} else if mips > fullMips {
				emitErr(driver.GPUErrorInvalidDescriptor, "", fmt.Sprintf("webgpu: texture mip levels %d exceed maximum %d for %dx%d", mips, fullMips, w, h))
				return
			}
		}

		if old, ok := b.textures[texID]; ok {
			old.gpuTex.Call("destroy")
			delete(b.textures, texID)
		}

		// WebGPU copyExternalImageToTexture requires COPY_DST and RENDER_ATTACHMENT; mipmap generation also needs TEXTURE_BINDING.
		usage := webgpuTextureUsage(ts.Usage, 1, false) | webgpuTexCopyDst | webgpuTexRenderAttachment | webgpuTexBinding
		texDescMap := map[string]any{
			"size":          []any{w, h, 1},
			"mipLevelCount": int(mips),
			"sampleCount":   1,
			"dimension":     "2d",
			"format":        wgslTextureFormat(ts.Format),
			"usage":         int(usage),
		}
		if ts.Label != "" {
			texDescMap["label"] = ts.Label
		}
		gpuTex := b.device.Call("createTexture", texDescMap)
		gpuView := gpuTex.Call("createView", map[string]any{"dimension": "2d"})

		b.queue.Call("copyExternalImageToTexture",
			map[string]any{"source": bitmap, "flipY": false},
			map[string]any{
				"texture":            gpuTex,
				"mipLevel":           0,
				"origin":             []any{0, 0, 0},
				"colorSpace":         "srgb",
				"premultipliedAlpha": ts.AlphaMode != driver.GPUAlphaStraight,
			},
			[]any{w, h},
		)

		if ts.GenerateMipmaps && mips > 1 {
			b.generateMipmaps2D(gpuTex, ts.Format, mips)
		}

		desc := driver.GPUTextureDesc{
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
		b.textures[texID] = &webgpuTexture{gpuTex: gpuTex, gpuView: gpuView, desc: desc}
		b.rebuildBindGroupsForTexture(texID)

		if ts.RequestID != 0 {
			b.g.emitEvent(&driver.GPUEvent{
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
		if b.destroyed || b.g.ctrl.State == webgl.StateDestroyed || b.g.ctrl.Generation != gen {
			return
		}
		p := g.Call("createImageBitmap", blob, bitmapOpts)
		b.g.promiseThen(p, uploadBitmap, func(errVal js.Value) {
			emitErr(driver.GPUErrorFailed, driver.ImageDecode, "webgpu: image decode failed: "+jsErrorMessage(errVal))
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
		emitErr(driver.GPUErrorInvalidDescriptor, "", "webgpu: empty image source")
		return
	}
	isDataURI := strings.HasPrefix(uri, "data:")
	fetchURL := uri
	if path, ok := strings.CutPrefix(uri, "asset:"); ok {
		fetchURL = resourceURL(path)
	}
	fetchErrKind := driver.ImageNetwork
	if isDataURI {
		fetchErrKind = driver.ImageDecode
	}
	fetchPromise := g.Call("fetch", fetchURL)
	b.g.promiseThen(fetchPromise, func(resp js.Value) {
		if b.destroyed || b.g.ctrl.State == webgl.StateDestroyed || b.g.ctrl.Generation != gen {
			return
		}
		if !resp.Truthy() || !resp.Get("ok").Bool() {
			status := 0
			if resp.Truthy() {
				status = resp.Get("status").Int()
			}
			emitErr(driver.GPUErrorFailed, fetchErrKind, fmt.Sprintf("webgpu: HTTP %d fetching image", status))
			return
		}
		b.g.promiseThen(resp.Call("blob"), decodeBlob, func(errVal js.Value) {
			emitErr(driver.GPUErrorFailed, fetchErrKind, "webgpu: failed reading image response: "+jsErrorMessage(errVal))
		})
	}, func(errVal js.Value) {
		emitErr(driver.GPUErrorFailed, fetchErrKind, "webgpu: failed fetching image: "+jsErrorMessage(errVal))
	})
}
