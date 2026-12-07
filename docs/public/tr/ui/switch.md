---
title: Switch
description: Açık veya kapalı bir ayar.
group: Bileşenler
order: 45
---

`ui.Switch` hemen uygulanan bir ayardır. Değerini uygulama tutar ve `OnChange` içinde günceller.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Boyutlar

`Size`, `SizeDefault`, `SizeSmall` veya `SizeLarge`'dır:

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

Bir formdaki seçim için bir [onay kutusu](checkbox.md), birkaç seçenekten biri için bir `ui.RadioGroup` veya [select](select.md) kullanın.

## Sistem anahtarı

[`ui.SetAdapt`](../ui.md) içinde `System: ui.SystemAuto`, macOS ve iOS'ta, `ui.SystemOn` ise Android'de de platformun kendi anahtarını kullanır; başka yerlerde varsayılan görünüm kalır.

## Erişilebilirlik

Durumuyla birlikte bir anahtar olarak okunur; adı `Label`'dan gelir. Boşluk onu değiştirir.

Kendi görünümünüz mü gerekiyor? [`base.Switch`](../authoring/base.md#switch) kullanın.
