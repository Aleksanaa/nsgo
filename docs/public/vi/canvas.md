---
title: Canvas và shader
description: Vẽ đồ họa 2D, và tô một view bằng shader GPU.
group: Khái niệm cốt lõi
order: 31
---

## Một canvas

`core.Canvas` vẽ đồ họa 2D, như `<canvas>` của trang web. `Draw` chạy lại khi signal nó đọc hoặc kích thước canvas thay đổi.

```go
core.Canvas{
	Style: core.Style{Height: core.Pt(220)},
	Draw: func(d *core.Drawing, size core.Size) {
		d.SetFillColor(core.RGB(0xf1f5f9)).FillRect(0, 0, float32(size.Width), float32(size.Height))
		d.SetStrokeColor(core.RGB(0x007aff)).SetLineWidth(2).SetLineCap(core.CapRound)
		d.BeginPath().MoveTo(24, 160).LineTo(90, 80).LineTo(160, 120).LineTo(230, 40).Stroke()
	},
}
```

API vẽ theo `CanvasRenderingContext2D` của web: đường, tô, nét, gradient, cắt, đổ bóng, văn bản và ảnh.

```go
d.SetFillGradient(core.CanvasLinear(0, 0, float32(size.Width), 0,
	core.GradientStop{Offset: 0, Color: core.RGB(0x4da3ff)},
	core.GradientStop{Offset: 1, Color: core.RGB(0x007aff)},
)).FillRect(0, 0, float32(size.Width), 40)
```

- `core.ParsePath` đọc dữ liệu path SVG. Một `Path` có thể tự đo, cắt và lấy mẫu, để tạo hoạt ảnh dọc theo nó.
- `FillFromView` và `StrokeFromView` lấy màu từ chủ đề.
- `Em` định kích thước canvas theo em của phông chữ, để nó co giãn cùng văn bản.

## Văn bản và ảnh

- `FillTextBox` xuống dòng văn bản theo chiều rộng; `MeasureText` đo nó bằng phông chữ của ứng dụng.
- `DrawImage` và `DrawSVGIn` vẽ ảnh:

```go
badge := core.MustParseSVG([]byte(`<svg viewBox="0 0 120 40">
	<rect width="120" height="40" rx="8" fill="#007aff"/>
	<text x="60" y="25" text-anchor="middle" font-size="14" fill="#fff">Live</text>
</svg>`))

d.DrawSVGIn(badge, 12, 12, 180, 60)
```

- `SetImageSmoothing(false)` giữ pixel art sắc nét.
- `DrawAtlas` vẽ nhiều sprite từ một ảnh; `DrawVertices` vẽ lưới có texture; `DrawTintedImage` nhuộm màu ảnh.
- `SetTextRendering(core.TextRenderingGeometricPrecision)` cho văn bản chuyển động trượt mượt thay vì bám theo pixel.

## Trợ năng

`Drawing.Node` đặt tên cho một phần của hình vẽ, như cột của biểu đồ hay thanh trượt, để trình đọc màn hình và kiểm thử tìm thấy:

```go
d.Node(core.CanvasNode{
	ID:        "volume",
	Bounds:    core.Bounds{Origin: core.Point{X: x, Y: y}, Size: core.Size{Width: w, Height: h}},
	Role:      core.RoleAdjustable,
	Label:     "Volume",
	Hint:      "Swipe up or down to adjust",
	Value:     level,
	Min:       0,
	Max:       100,
	Step:      10,
	ValueText: fmt.Sprintf("%.0f%%", level),
})
```

## Độ phân giải

`ResolutionScale` vẽ bằng ít pixel hơn rồi giãn chúng ra, như cài đặt chất lượng trong game:

```go
core.Canvas{
	Style:               core.Style{FlexGrow: 1},
	ResolutionScaleFunc: func() float32 { return quality.Get() }, // 0.5 on low
	Sampling:            core.ImageSamplingNearest,
	Draw:                drawScene,
}
```

## Ảnh ngoài màn hình

`cx.NewOffscreenImage` vẽ một lần vào ảnh mà các khung hình sau dùng lại, cho đến khi gọi `Invalidate()`:

```go
tiles := cx.NewOffscreenImage(core.Size{Width: 512, Height: 512}, 0, func(d *core.Drawing) {
	// Drawn once into the offscreen image until tiles.Invalidate() is called.
	for y := range 16 {
		for x := range 16 {
			d.SetFillColor(tileColor(x, y)).FillRect(float32(x*32), float32(y*32), 32, 32)
		}
	}
})

core.Canvas{
	Style: core.Style{Width: core.Pt(320), Height: core.Pt(240)},
	Draw: func(d *core.Drawing, _ core.Size) {
		// Reuses the cached surface in a single DrawImage operation per frame.
		d.DrawImage(tiles.Source(), -cameraX.Get(), -cameraY.Get())
	},
}
```

## Đối số hoạt ảnh

`Drawing.Bind` gắn một đối số với giá trị hoạt ảnh, để nền tảng vẽ lại mỗi khung hình mà không chạy `Draw`:

```go
needle := core.NewAnimatedValue(cx, 0)
d.Save().Translate(cx, cy).Rotate(0).Bind(core.ArgA, needle).
	BeginPath().MoveTo(-14, -3).LineTo(80, 0).LineTo(-14, 3).ClosePath().Fill().Restore()
```

## Shader

`core.Shader` tô một view bằng fragment shader GPU, viết bằng cú pháp Go hoặc WGSL. `Uniforms` đặt biến của nó, và `Images` cho nó tối đa bốn texture.

```go
var program = core.MustCompileShader(`
package main

var Tint vec4

func Fragment(dst vec4, pos vec2) vec4 {
	v := 0.5 + 0.5*sin(pos.x/40)
	return Tint * vec4(v, v, v, 1)
}
`)

core.Shader{
	Program:  program,
	Uniforms: core.Uniforms{"Tint": core.RGB(0x007aff)},
	Style:    core.Style{Height: core.Pt(220), CornerRadius: 16},
}
```

- Canvas cũng dùng shader được: `d.DrawShader` tô một hình chữ nhật, và `d.SetShader` tô các ảnh vẽ sau đó, như glyph từ atlas trường khoảng cách:

```go
var sdf = core.MustCompileShader(`
package main

var Color vec4
var Glow float

func Fragment(dst vec4, pos vec2) vec4 {
	d := image0At(dst.xy).a
	w := fwidth(d)
	return vec4(Color.rgb*Color.a, Color.a) * smoothstep(0.5-w-Glow, 0.5+w, d)
}
`)

d.SetShader(sdf.Paint(core.Uniforms{"Color": core.RGB(0xff3b30), "Glow": pulse}))
d.DrawAtlas(glyphs, rects, xforms, nil)
d.ClearShader()
```

- `core.ShaderEffect` vẽ các con qua một shader; `core.ShaderTransition` và `core.TransitionShader` tạo hoạt ảnh giữa hai hình, cho điều hướng và hộp thoại.
- Android, HarmonyOS, watchOS và mini program không dùng shader cho canvas.

## Xuất hình vẽ

`cx.RenderDrawing(d, size, scale, done)` biến hình vẽ thành `image.Image` mà không cần cửa sổ, sẵn sàng lưu PNG. `cx.Env().CanRenderDrawings()` cho biết nền tảng có hỗ trợ không.
