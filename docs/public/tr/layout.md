---
title: Yerleşim
description: Flexbox, grid, boyutlar ve konumlar; güvenli alan ve klavye ile.
group: Temel kavramlar
order: 21
---

## Kutular

Her öğe, React Native'deki gibi varsayılan olarak sütun olan bir flexbox içindeki bir kutudur.

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "One"},
		core.Text{Content: "Two"},
	},
}
```

- `Direction`: `Column`, `Row` veya bunların `Reverse` biçimleri; `Wrap` çocukları birden çok satıra dağıtır.
- `JustifyContent` çocukları eksen boyunca, `AlignItems` eksene dik olarak, `AlignSelf` tek bir çocuk için yerleştirir.
- `Gap` onları ayırır. `Padding` ve `Margin`, `core.All`, `core.Symmetric` veya `core.Edges` alır.

## Boyutlar

`Width`, `Height` ve bunların `Min` ve `Max` biçimleri, nokta için `core.Pt` veya üst öğenin yüzdesi için `core.Pct` alır. `FlexGrow` boş alanı alır.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- Boyut verilmezse kutu içeriğinin boyutunu alır.
- Büyüyen bir kutu küçülebilir de; kaydırma görünümleri ve çevresindeki kutular da öyle. Böylece bir liste ne kadar derinde olursa olsun kayar.
- Bir satırdaki metnin sarılması için ona `FlexGrow: 1` veya `FlexShrink: core.Shrink(1)` verin.
- `AspectRatio` genişliğin yüksekliğe oranıdır. `AutoMargin` bir kutuyu bir kenara iter.
- Pencereyi dolduran bir ekran `FlexGrow: 1` kullanır.

## Grid

`DisplayGrid`, CSS iz sözdizimiyle CSS grid kullanır:

```go
core.View{Style: core.Style{
	Display: core.DisplayGrid,
	GridTemplateColumns: "repeat(3, 1fr)",
	GridAutoRows: "44px",
	Gap: 12,
}, Children: []core.Node{
	core.View{Style: core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}},
}}
```

`repeat(auto-fill, minmax(160px, 1fr))` sığdığı kadar sütun oluşturur.

## Konum

`Absolute` bir kutuyu akıştan çıkarır ve en yakın konumlandırılmış üst öğede `Top`, `Right`, `Bottom` ve `Left` ile yerleştirir. `Fixed` onu, ne kayarsa kaysın pencereye yerleştirir; `Sticky` en yakın kaydırma görünümüne sabitler.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` kardeşleri üst üste dizer. `Overflow` çocukları kırpar. `DisplayNone` bir kutuyu yerleşimden kaldırır.

## Güvenli alan ve klavye

`PaddingEnv` bir kenara güvenli alanı veya klavyeyi ekler; böylece içerik çentiklerden uzak durur ve klavye hareket ederken onun üstünde kalır.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` tüm kenarları kapsar. `cx.Env().SafeArea()` ve `cx.Env().KeyboardHeight()` değerleri kodda okur.

Katlanabilir cihazlarda `cx.Env().Geometry()`, bir katlamanın pencereyi böldüğü bölgeleri ve cihazın ne kadar açık olduğunu listeler. Hiçbir şey kendiliğinden değişmez: bölmeleri uygulama seçer.

## Sağdan sola

`LayoutDirection` bir alt ağacı sağdan sola yerleştirir. İç boşluk, dış boşluk ve konumlardaki sol ve sağ başlangıç ve bitiş anlamına gelir, dolayısıyla yer değiştirir; `PhysicalEdges` onları sabit tutar.

## Tailwind sınıfları

`Class`, pencereyi izleyen kesme noktalarıyla Tailwind sınıfları alır:

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` ile `2xl:` arası 40 ile 96 rem genişlikten itibaren geçerlidir. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` ve diğerleri ortamı izler. Sınıflar `Style`'ın altında birleştirilir.
