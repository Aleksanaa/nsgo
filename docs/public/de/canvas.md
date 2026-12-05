---
title: Leinwand und Shader
description: 2D-Grafik zeichnen und eine View mit einem GPU-Shader füllen.
group: Kernkonzepte
order: 31
---

## Eine Leinwand

`core.Canvas` zeichnet 2D-Grafik, wie das `<canvas>` einer Webseite. `Draw` läuft erneut, wenn sich ein gelesenes Signal oder die Größe der Leinwand ändert.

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

Die Zeichen-API folgt dem `CanvasRenderingContext2D` des Webs: Pfade, Füllungen, Konturen, Verläufe, Beschneidung, Schatten, Text und Bilder.

```go
d.SetFillGradient(core.CanvasLinear(0, 0, float32(size.Width), 0,
	core.GradientStop{Offset: 0, Color: core.RGB(0x4da3ff)},
	core.GradientStop{Offset: 1, Color: core.RGB(0x007aff)},
)).FillRect(0, 0, float32(size.Width), 40)
```

- `core.ParsePath` liest SVG-Pfaddaten. Ein `Path` kann sich vermessen, kürzen und abtasten, um entlang zu animieren.
- `FillFromView` und `StrokeFromView` nehmen Farben aus dem Theme.
- `Em` bemisst eine Leinwand in Em der Schrift, sodass sie mit dem Text skaliert.

## Text und Bilder

- `FillTextBox` bricht Text bei einer Breite um; `MeasureText` misst ihn mit den Schriften der App.
- `DrawImage` und `DrawSVGIn` zeichnen Bilder:

```go
badge := core.MustParseSVG([]byte(`<svg viewBox="0 0 120 40">
	<rect width="120" height="40" rx="8" fill="#007aff"/>
	<text x="60" y="25" text-anchor="middle" font-size="14" fill="#fff">Live</text>
</svg>`))

d.DrawSVGIn(badge, 12, 12, 180, 60)
```

- `SetImageSmoothing(false)` hält Pixel-Art scharf.
- `DrawAtlas` zeichnet viele Sprites aus einem Bild; `DrawVertices` zeichnet ein texturiertes Netz; `DrawTintedImage` tönt eines.
- `SetTextRendering(core.TextRenderingGeometricPrecision)` lässt bewegten Text gleiten, statt an Pixeln einzurasten.

## Barrierefreiheit

`Drawing.Node` benennt einen Teil der Zeichnung, etwa den Balken eines Diagramms oder einen Schieberegler, damit Screenreader und Tests ihn finden:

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

## Auflösung

`ResolutionScale` zeichnet mit weniger Pixeln und streckt sie, wie die Qualitätseinstellung eines Spiels:

```go
core.Canvas{
	Style:               core.Style{FlexGrow: 1},
	ResolutionScaleFunc: func() float32 { return quality.Get() }, // 0.5 on low
	Sampling:            core.ImageSamplingNearest,
	Draw:                drawScene,
}
```

## Offscreen-Bilder

`cx.NewOffscreenImage` zeichnet einmal in ein Bild, das spätere Frames wiederverwenden, bis `Invalidate()`:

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

## Animierte Argumente

`Drawing.Bind` bindet ein Argument an einen animierten Wert, sodass die Plattform es in jedem Frame neu zeichnet, ohne `Draw` auszuführen:

```go
needle := core.NewAnimatedValue(cx, 0)
d.Save().Translate(cx, cy).Rotate(0).Bind(core.ArgA, needle).
	BeginPath().MoveTo(-14, -3).LineTo(80, 0).LineTo(-14, 3).ClosePath().Fill().Restore()
```

## Shader

`core.Shader` füllt eine View mit einem GPU-Fragment-Shader, geschrieben in Go-Syntax oder WGSL. `Uniforms` setzt seine Variablen, und `Images` gibt ihm bis zu vier Texturen.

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

- Auch eine Leinwand kann schattieren: `d.DrawShader` schattiert ein Rechteck, und `d.SetShader` schattiert die danach gezeichneten Bilder, etwa Glyphen aus einem Distanzfeld-Atlas:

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

- `core.ShaderEffect` zeichnet seine Kinder durch einen Shader; `core.ShaderTransition` und `core.TransitionShader` animieren zwischen zwei Bildern, für Navigation und Dialoge.
- Android, HarmonyOS, watchOS und Miniprogramme schattieren keine Leinwände.

## Eine Zeichnung exportieren

`cx.RenderDrawing(d, size, scale, done)` macht aus einer Zeichnung ohne Fenster ein `image.Image`, bereit zum Speichern als PNG. `cx.Env().CanRenderDrawings()` sagt, ob die Plattform es unterstützt.
