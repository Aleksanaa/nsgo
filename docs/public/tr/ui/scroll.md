---
title: Scroll
description: Sayfalama, yapışma, yakınlaştırma ve yenilemeli platform kaydırma görünümü.
group: Bileşenler
order: 49
---

`core.Scroll` platformun kendi kaydırma görünümüdür. Kapsayıcısını doldurur ve içeriği kayar.

```go preview=scroll/basic height=240
core.Scroll{Style: core.Style{FlexGrow: 1}, Children: []core.Node{
	core.View{Style: core.Style{Padding: core.All(16), Gap: 12}, Children: rows},
}}
```

Kaydırma çubuğunun kenarda kalması için iç boşluğu içeriğe koyun.

## Davranış

`Behavior` sayfalama, yapışma, sekme ve klavyenin ne zaman gizleneceğini ayarlar:

```go preview=scroll/paging height=240
core.Scroll{
	Behavior: core.ScrollBehavior{
		Paging:                    true,
		KeyboardDismissMode:       core.KeyboardDismissOnDrag,
		KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
	},
	Children: pages,
}
```

- `Horizontal` yatay kaydırır.
- `MinZoomScale` ve `MaxZoomScale` iki parmakla yakınlaştırmaya izin verir.
- `HideIndicator` kaydırma çubuğunu gizler; `Bar` kendi çubuğunuzu çizer.

## Yenilemek için çekme

`OnRefresh`'i, iş sürerken de `Refreshing`'i ayarlayın:

```go
refreshing := core.NewSignal(cx, false)
core.Scroll{
	Refreshing: refreshing.Get,
	OnRefresh:  func() { refreshing.Set(true); reload(cx) },
	Children:   content,
}
```

## Koddan kaydırma

`Ref`, `ScrollTo` ve `ScrollToEnd` ile kaydırır. `ScrollBy` kaymayı bir fark kadar taşır ve sürüklemeyi ya da süzülmeyi durdurmaz; tahmininden uzun ölçülen üstteki bir satırı telafi etmek için kullanılır. İçerideki bir görünüm `Reveal` ile kendini görünür alana getirir:

```go
row.Reveal(core.RevealOptions{Vertical: core.ScrollAlignCenter, Animated: true})
```

`OnScroll` kaymayı bildirir; `OffsetValues` onu her karede izler, kaydırdıkça küçülen bir başlık için.

`AnchorContent`, eski sohbet mesajları yüklenirken olduğu gibi üste içerik eklendiğinde okuyucunun yerini korur.

## Kenarlar

Her platform kendi kenar efektini korur: macOS ve iOS'ta lastik bant, Android'de gerilme, Windows ve Linux'ta durma.
