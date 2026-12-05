---
title: Parçalar ve durumlar
description: Uygulamaya ait durum tutmayın, her parçaya stil verin ve yardımcı teknolojilere bileşenin ne olduğunu söyleyin.
group: Bileşen yazma
order: 101
---

Bu sayfa, açık veya kapalı bir hap olan `Toggle`'ı, `base`'in denetimlerini oluşturduğu gibi oluşturur.

## Denetimli değerler

Bir denetim uygulamaya ait hiçbir değer tutmaz: uygulama onu bir fonksiyon olarak geçirir ve bir geri çağrıda ayarlar.

```go
// Toggle is a pill that is on or off. Its parts are the pill and a dot
// inside it, then its children, the label.
type Toggle struct {
	On       func() bool
	Disabled func() bool
	// OnChange receives the value a press asks for, the opposite of On's.
	OnChange func(on bool)

	Class        string
	Style        core.Style
	StyleFunc    func() core.Style
	DotClass     string
	DotStyle     core.Style
	DotStyleFunc func() core.Style
	Children     []core.Node
	Label        string
}
```

Bir uygulama değeri bir sinyalde tutar: `chips.Toggle{On: bold.Get, OnChange: bold.Set, Label: "Bold"}`.

## Parçalar

Her parça, adını taşıyan bir `Class`, `Style` ve `StyleFunc` alır (`DotClass`, `DotStyle`, `DotStyleFunc`). Bir parça denetimin durumunu `PartStates` ile alır; böylece ekran okuyucular tek bir denetim görürken `checked:` sınıfları ona uygulanır:

```go
func (t Toggle) Render(*core.Scope) core.Node {
	on := func() bool { return t.On != nil && t.On() }
	off := func() bool { return t.Disabled != nil && t.Disabled() }
	shows := func() core.PartStates { return core.PartStates{Checked: on(), Disabled: off()} }
	dot := core.View{Class: t.DotClass, Style: t.DotStyle, StyleFunc: t.DotStyleFunc, PartStates: shows}
	return core.View{
		Class: t.Class, Style: t.Style, StyleFunc: t.StyleFunc,
		Role: core.RoleSwitch, Label: t.Label, Checked: on, Disabled: t.Disabled,
		OnPress: func(core.PressEvent) {
			if t.OnChange != nil {
				t.OnChange(!on())
			}
		},
		Children: append([]core.Node{dot}, t.Children...),
	}
}
```

Bir uygulama ona yalnızca sınıflarla stil verebilir:

```go
chips.Toggle{
	On: bold.Get, OnChange: bold.Set, Label: "Bold",
	Class:    "flex-row items-center gap-2 rounded-full border border-zinc-300 px-3 py-1 checked:bg-blue-50",
	DotClass: "size-2 rounded-full bg-zinc-300 checked:bg-blue-500",
	Children: []core.Node{core.Text{Content: "Bold"}},
}
```

## Erişilebilirlik

Denetimin kökü ne olduğunu söyler: bir `Role`, bir `Label`, bir `Hint` ve `Checked`, `Selected`, `Disabled`, `Invalid` veya `Expanded`. Parçaları sessiz kalır. Ok tuşlarıyla gezilen bir denetim tek bir Tab durağıdır. [Erişilebilirlik](../accessibility.md) bölümüne bakın.

## Neleri aktarmalı

Uygulamaların onu ölçebilmesi, açıklayabilmesi ve test edebilmesi için kök görünüme `OnLayout`, `Tooltip` ve `TestID` aktarın. Geri çağrıları isteğe bağlı tutun: nil bir `OnChange` değeri değiştirmeden gösterir.
