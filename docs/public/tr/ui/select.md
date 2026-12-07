---
title: Select
description: Açılır menüde veya sayfada bir listeden tek değer.
group: Bileşenler
order: 46
---

`ui.Select` bir listeden tek bir değer seçer; [`ui.SetAdapt`](../ui.md) ile küçük pencerelerde listeyi sayfa olarak açar.

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options: []ui.Option[string]{{Value: "s", Label: "Small"}, {Value: "m", Label: "Medium"}, {Value: "l", Label: "Large"}},
	Value:   size.Get,
	OnChange: size.Set,
	Label:   "Size",
}
```

## Seçenekler ve arama

- Her `ui.Option`'ın bir `Value`'su ve `Label`'ı, isteğe bağlı olarak `Group`, `Icon` veya `Disabled` değeri vardır.
- `OptionsFunc` bir sinyali izler.
- `Searchable` yazdıkça filtreler; `OnClear` bir temizle düğmesi ekler.

```go preview=select/searchable height=400
ui.Select[string]{
	Options:  languages,
	Value:    language.Get,
	OnChange: language.Set,
	Searchable: true,
	SearchPlaceholder: "Search languages",
	OnClear:  func() { language.Set("") },
	Placeholder: "Choose a language",
}
```

## Boyut

Bir select, `Style` aksini söylemedikçe 200 nokta genişliğindedir. Yüksekliği ve yazı tipi `Style`'ı izler, böylece küçük bir düğmeyle hizalanabilir:

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## Klavye

Return, Boşluk ve ok tuşları onu açar; yazmak bir seçeneğe atlar. Escape onu değişiklik olmadan kapatır.

Kendi tetikleyiciniz veya görünümünüz mü gerekiyor? [`base.Select`](../authoring/base.md#select) kullanın.
