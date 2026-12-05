---
title: Checkbox
description: İşaretli, işaretsiz veya belirsiz bir onay kutusu.
group: Bileşenler
order: 44
---

`ui.Checkbox` etiketli bir kutudur. İşaretli olup olmadığını uygulama tutar ve `OnChange` içinde günceller.

```go preview=checkbox/basic
done := core.NewSignal(cx, false)
ui.Checkbox{Checked: done.Get, OnChange: done.Set, Text: "Remember me"}
```

## Durumlar

- `Indeterminate`, kısmi bir seçimin üzerindeki "tümünü seç" gibi karışık bir durum gösterir.
- `Disabled` basışları ve odağı durdurur.

```go preview=checkbox/indeterminate height=220
ui.Checkbox{
	Checked:       func() bool { return chosen.Get() == len(files) },
	Indeterminate: func() bool { return chosen.Get() > 0 && chosen.Get() < len(files) },
	OnChange:      chooseAll,
	Text:          "Select all",
}
```

## Aralık seçmek için Shift

`OnChangeEvent`, `OnChange`'in yerini alır ve basışı da değiştirici tuşlarıyla birlikte alır:

```go
ui.Checkbox{Checked: done.Get, Text: "Remember me", OnChangeEvent: func(next bool, press core.PressEvent) {
	if press.Modifiers.Shift {
		chooseRange(next)
		return
	}
	done.Set(next)
}}
```

## Erişilebilirlik

Durumuyla birlikte bir onay kutusu olarak okunur; adı `Text` veya `Label`'dan gelir. Boşluk onu değiştirir.

Kendi görünümünüz mü gerekiyor? [`base.Checkbox`](../authoring/base.md#checkbox) kullanın.
