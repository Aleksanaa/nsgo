---
title: Tabs
description: Sekme listeleri, bölümlü denetimler ve sekme çubukları.
group: Bileşenler
order: 50
---

`ui.Tabs`, bölümlü bir denetim veya sekme listesi olarak birkaç değerden birini seçer. Uygulama seçilen değerin içeriğini gösterir.

```go preview=tabs/basic
section := core.NewSignal(cx, "overview")
ui.Tabs[string]{
	Options: []ui.Option[string]{
		{Value: "overview", Label: "Overview"},
		{Value: "activity", Label: "Activity"},
		{Value: "settings", Label: "Settings"},
	},
	Value:    section.Get,
	OnChange: section.Set,
	Label:    "Sections",
}
```

## Varyantlar ve boyutlar

- `Variant`: `TabsSegmented` (varsayılan) veya `TabsUnderline`.
- `Size`: `SizeDefault`, `SizeSmall` veya `SizeLarge`.
- `Equal` sekmeleri eşit genişlikte yapar.
- Bir seçeneğin `Icon`, `Disabled` veya kendi `Content` değeri olabilir.

```go preview=tabs/underline
ui.Tabs[string]{Variant: ui.TabsUnderline, Equal: true, Size: ui.SizeSmall, Options: tabs, Value: section.Get, OnChange: section.Set}
```

## Sekme çubukları

`ui.TabShell`, bir uygulamanın üst düzey bölümlerini altta veya yanda bir sekme çubuğunun yanında tutar. Sistem simgeleriyle iOS ve Android'de sistemin çubuğunu kullanır, başka yerlerde kendininkini çizer. Bölüm değiştirmek her birinin durumunu korur.

`mobile.TabBar`, iOS ve Android'de yalnızca sistem sekme çubuğudur; başka yerlerde yer kaplamaz.

[Gezinme](../navigation.md#sekmeler) bölümüne bakın.

## Klavye

Sekme listesi tek bir Tab durağıdır; ok tuşları sekmeler arasında geçer.

Kendi görünümünüz mü gerekiyor? [`base.Tabs`](../authoring/base.md#tabs) kullanın.
