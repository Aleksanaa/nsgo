---
title: Switch
description: Pengaturan yang menyala atau mati.
group: Komponen
order: 45
---

`ui.Switch` adalah pengaturan yang langsung berlaku. Aplikasi menyimpan nilainya dan memperbaruinya di `OnChange`.

```go preview=switch/basic
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "Notifications"}
```

## Ukuran

`Size` adalah `SizeDefault`, `SizeSmall`, atau `SizeLarge`:

```go preview=switch/small
ui.Switch{Checked: sync.Get, OnChange: sync.Set, Label: "Sync automatically", Size: ui.SizeSmall}
```

Untuk pilihan dalam formulir, gunakan [kotak centang](checkbox.md); untuk satu dari beberapa, `ui.RadioGroup` atau [select](select.md).

## Switch sistem

[`ui.SetAdapt`](../ui.md) dengan `System: ui.SystemAuto` memakai switch milik platform di macOS dan iOS, dan dengan `ui.SystemOn` juga di Android; di tempat lain tetap tampilan bawaan.

## Aksesibilitas

Dibaca sebagai switch beserta state-nya, dinamai oleh `Label`. Space mengubahnya.

Butuh tampilan sendiri? Gunakan [`base.Switch`](../authoring/base.md#switch).
