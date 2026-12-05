---
title: Kanvas dan shader
description: Gambar grafik 2D, dan isi view dengan shader GPU.
group: Konsep inti
order: 31
---

## Sebuah kanvas

`core.Canvas` menggambar grafik 2D, seperti `<canvas>` di halaman web. `Draw` berjalan lagi saat sinyal yang dibacanya atau ukuran kanvas berubah.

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

API gambarnya mengikuti `CanvasRenderingContext2D` web: path, isian, garis, gradien, clipping, bayangan, teks, dan gambar.

```go
d.SetFillGradient(core.CanvasLinear(0, 0, float32(size.Width), 0,
	core.GradientStop{Offset: 0, Color: core.RGB(0x4da3ff)},
	core.GradientStop{Offset: 1, Color: core.RGB(0x007aff)},
)).FillRect(0, 0, float32(size.Width), 40)
```

- `core.ParsePath` membaca data path SVG. `Path` bisa mengukur, memangkas, dan mengambil sampel dirinya, untuk animasi di sepanjangnya.
- `FillFromView` dan `StrokeFromView` mengambil warna dari tema.
- `Em` mengukur kanvas dalam em font, sehingga ikut berskala dengan teks.

## Teks dan gambar

- `FillTextBox` membungkus teks pada lebar tertentu; `MeasureText` mengukurnya dengan font aplikasi.
- `DrawImage` dan `DrawSVGIn` menggambar gambar:

```go
badge := core.MustParseSVG([]byte(`<svg viewBox="0 0 120 40">
	<rect width="120" height="40" rx="8" fill="#007aff"/>
	<text x="60" y="25" text-anchor="middle" font-size="14" fill="#fff">Live</text>
</svg>`))

d.DrawSVGIn(badge, 12, 12, 180, 60)
```

- `SetImageSmoothing(false)` menjaga pixel art tetap tajam.
- `DrawAtlas` menggambar banyak sprite dari satu gambar; `DrawVertices` menggambar mesh bertekstur; `DrawTintedImage` mewarnai gambar.
- `SetTextRendering(core.TextRenderingGeometricPrecision)` membuat teks bergerak meluncur halus alih-alih menempel ke piksel.

## Aksesibilitas

`Drawing.Node` menamai bagian gambar, seperti batang grafik atau slider, agar pembaca layar dan tes bisa menemukannya:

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

## Resolusi

`ResolutionScale` menggambar dengan piksel lebih sedikit lalu meregangkannya, seperti pengaturan kualitas game:

```go
core.Canvas{
	Style:               core.Style{FlexGrow: 1},
	ResolutionScaleFunc: func() float32 { return quality.Get() }, // 0.5 on low
	Sampling:            core.ImageSamplingNearest,
	Draw:                drawScene,
}
```

## Gambar di luar layar

`cx.NewOffscreenImage` menggambar sekali ke gambar yang dipakai ulang frame berikutnya, sampai `Invalidate()`:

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

## Argumen animasi

`Drawing.Bind` mengikat argumen ke nilai animasi, sehingga platform menggambar ulang setiap frame tanpa menjalankan `Draw`:

```go
needle := core.NewAnimatedValue(cx, 0)
d.Save().Translate(cx, cy).Rotate(0).Bind(core.ArgA, needle).
	BeginPath().MoveTo(-14, -3).LineTo(80, 0).LineTo(-14, 3).ClosePath().Fill().Restore()
```

## Shader

`core.Shader` mengisi view dengan fragment shader GPU, ditulis dalam sintaks Go atau WGSL. `Uniforms` mengatur variabelnya, dan `Images` memberinya hingga empat tekstur.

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

- Kanvas juga bisa memakai shader: `d.DrawShader` mewarnai persegi panjang, dan `d.SetShader` mewarnai gambar yang digambar setelahnya, seperti glyph dari atlas distance field:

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

- `core.ShaderEffect` menggambar anaknya lewat shader; `core.ShaderTransition` dan `core.TransitionShader` menganimasikan perpindahan antara dua gambar, untuk navigasi dan dialog.
- Android, HarmonyOS, watchOS, dan mini program tidak memakai shader untuk kanvas.

## Mengekspor gambar

`cx.RenderDrawing(d, size, scale, done)` mengubah gambar menjadi `image.Image` tanpa jendela, siap disimpan sebagai PNG. `cx.Env().CanRenderDrawings()` memberi tahu apakah platform mendukungnya.
