---
title: Dialog
description: Modallar, sayfalar ve uyarılar.
group: Bileşenler
order: 51
---

`ui.Dialog`, uygulamanın üzerinde bir yüzey gösterir; [`ui.SetAdapt`](../ui.md) ile küçük pencerelerde alttan bir sayfa olarak.

```go preview=dialog/basic height=360
open := core.NewSignal(cx, false)
ui.Dialog{
	Open:         open.Get,
	OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
	Title:        "Rename the file",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { open.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

## Açmak ve kapatmak

Açık olup olmadığını uygulama tutar. `OnOpenChange`, Escape veya dışarıya basış gibi bir nedenle gelen her kapatma isteğini dinler.

- `NoCloseOnEscape` ve `NoCloseOnBackdropPress` onu açık tutar.
- `Title`, `Description` ve `Footer` onu doldurur; `Bare` tüm yüzeyi `Children`'a bırakır.
- `Leading` ve `Trailing`, İptal ve Bitti gibi düğmeleri başlığın yanına koyar.
- `Style` ve `StyleFunc` yüzeyin stilini değiştirir.

## Sayfalar

`ui.Sheet` alttan gelen bir paneldir. Dışarıya basış, Escape veya geri `OnClose`'u çağırır; `CloseOnSwipe` aşağı kaydırmayı ekler.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Uyarılar

`ui.AlertDialog` kullanıcıdan onay ister. Her eylem onu kapatır; dışarıya basış kapatmaz.

```go preview=dialog/alert height=320
ui.AlertDialog{
	Open:         confirm.Get,
	OnOpenChange: func(v bool, _ base.Reason) { confirm.Set(v) },
	Title:        "Delete the note?",
	Description:  "This cannot be undone.",
	Actions: []ui.AlertAction{
		{Text: "Cancel", Variant: ui.ButtonSecondary, Role: core.AlertCancel},
		{Text: "Delete", Variant: ui.ButtonDanger, Role: core.AlertDestructive, Default: true, OnPress: remove},
	},
}
```

- `Role: core.AlertCancel` Escape veya geride çalışır.
- `Default: true` Return'de çalışır ve odağı alır.

Sistemin kendi uyarısı için `cx.ShowAlert` kullanın ([platform servisleri](../services.md#uyarılar-ve-pano)).

## Erişilebilirlik

İletişim kutuları açılırken başlıklarını ve açıklamalarını okur. Odak içeri girer ve kapandıklarında geri döner.

Kendi görünümünüz veya iOS sunumları mı gerekiyor? [`base.Dialog` ve `base.Sheet`](../authoring/base.md#dialog) kullanın.
