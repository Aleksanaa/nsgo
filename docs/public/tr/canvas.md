---
title: Tuval ve shader'lar
description: 2B grafik çizin ve bir görünümü GPU shader'ıyla doldurun.
group: Temel kavramlar
order: 31
---

## Bir tuval

`core.Canvas`, bir web sayfasının `<canvas>`'ı gibi 2B grafik çizer. `Draw`, okuduğu bir sinyal veya tuvalin boyutu değiştiğinde yeniden çalışır.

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

Çizim API'si web'in `CanvasRenderingContext2D`'sini izler: yollar, dolgular, çizgiler, gradyanlar, kırpma, gölgeler, metin ve görseller.

```go
d.SetFillGradient(core.CanvasLinear(0, 0, float32(size.Width), 0,
	core.GradientStop{Offset: 0, Color: core.RGB(0x4da3ff)},
	core.GradientStop{Offset: 1, Color: core.RGB(0x007aff)},
)).FillRect(0, 0, float32(size.Width), 40)
```

- `core.ParsePath` SVG yol verisini okur. Bir `Path` kendini ölçebilir, kırpabilir ve örnekleyebilir; böylece onun boyunca animasyon yapılabilir.
- `FillFromView` ve `StrokeFromView` renkleri temadan alır.
- `Em`, tuvali yazı tipinin em biriminde boyutlandırır; böylece metinle birlikte ölçeklenir.

## Metin ve görseller

- `FillTextBox` metni bir genişlikte sarar; `MeasureText` onu uygulamanın yazı tipleriyle ölçer.
- `DrawImage` ve `DrawSVGIn` görsel çizer:

```go
badge := core.MustParseSVG([]byte(`<svg viewBox="0 0 120 40">
	<rect width="120" height="40" rx="8" fill="#007aff"/>
	<text x="60" y="25" text-anchor="middle" font-size="14" fill="#fff">Live</text>
</svg>`))

d.DrawSVGIn(badge, 12, 12, 180, 60)
```

- `SetImageSmoothing(false)` piksel sanatını keskin tutar.
- `DrawAtlas` tek bir görselden çok sayıda sprite çizer; `DrawVertices` dokulu bir ağ çizer; `DrawTintedImage` bir görseli renklendirir.
- `SetTextRendering(core.TextRenderingGeometricPrecision)`, hareketli metnin piksellere oturmak yerine akıcı kaymasını sağlar.

## Erişilebilirlik

`Drawing.Node`, ekran okuyucuların ve testlerin bulabilmesi için çizimin bir parçasını, örneğin bir grafiğin çubuğunu veya bir kaydırıcıyı adlandırır:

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

## Çözünürlük

`ResolutionScale`, bir oyunun kalite ayarı gibi daha az pikselle çizer ve onları gerer:

```go
core.Canvas{
	Style:               core.Style{FlexGrow: 1},
	ResolutionScaleFunc: func() float32 { return quality.Get() }, // 0.5 on low
	Sampling:            core.ImageSamplingNearest,
	Draw:                drawScene,
}
```

## Ekran dışı görseller

`cx.NewOffscreenImage`, sonraki karelerin `Invalidate()`'e kadar yeniden kullandığı bir görsele bir kez çizer:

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

## Animasyonlu argümanlar

`Drawing.Bind` bir argümanı animasyonlu bir değere bağlar; böylece platform onu `Draw`'u çalıştırmadan her karede yeniden çizer:

```go
needle := core.NewAnimatedValue(cx, 0)
d.Save().Translate(cx, cy).Rotate(0).Bind(core.ArgA, needle).
	BeginPath().MoveTo(-14, -3).LineTo(80, 0).LineTo(-14, 3).ClosePath().Fill().Restore()
```

## Shader

`core.Shader`, bir görünümü Go sözdizimiyle veya WGSL ile yazılmış bir GPU fragment shader'ıyla doldurur. `Uniforms` değişkenlerini ayarlar ve `Images` ona en fazla dört doku verir.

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

- Bir tuval de gölgelendirebilir: `d.DrawShader` bir dikdörtgeni gölgelendirir, `d.SetShader` ise ondan sonra çizilen görselleri, örneğin bir mesafe alanı atlasından glifleri gölgelendirir:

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

- `core.ShaderEffect` çocuklarını bir shader üzerinden çizer; `core.ShaderTransition` ve `core.TransitionShader`, gezinme ve iletişim kutuları için iki görüntü arasında animasyon yapar.
- Android, HarmonyOS, watchOS ve mini programlar tuvalleri gölgelendirmez.

## Bir çizimi dışa aktarmak

`cx.RenderDrawing(d, size, scale, done)` bir çizimi pencere olmadan, PNG olarak kaydetmeye hazır bir `image.Image`'a dönüştürür. `cx.Env().CanRenderDrawings()` platformun bunu destekleyip desteklemediğini söyler.
