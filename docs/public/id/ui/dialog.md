---
title: Dialog
description: Modal, sheet, dan peringatan.
group: Komponen
order: 51
---

`ui.Dialog` menampilkan permukaan di atas aplikasi, atau sheet dari bawah di jendela kecil dengan [`ui.SetAdapt`](../ui.md).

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

## Membuka dan menutup

Aplikasi menyimpan apakah ia terbuka. `OnOpenChange` mendengar setiap permintaan menutup, beserta alasannya, seperti Escape atau tekan di luar.

- `NoCloseOnEscape` dan `NoCloseOnBackdropPress` menjaganya tetap terbuka.
- `Title`, `Description`, dan `Footer` mengisinya; `Bare` menyerahkan seluruh permukaan ke `Children`.
- `Leading` dan `Trailing` menaruh tombol, seperti Batal dan Selesai, di samping judul.
- `Style` dan `StyleFunc` mengubah gaya permukaan.

## Sheet

`ui.Sheet` adalah panel dari bawah. Tekan di luar, Escape, atau kembali memanggil `OnClose`; `CloseOnSwipe` menambahkan gesek ke bawah.

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## Peringatan

`ui.AlertDialog` meminta pengguna mengonfirmasi. Setiap aksi menutupnya; tekan di luar tidak.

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

- `Role: core.AlertCancel` berjalan saat Escape atau kembali.
- `Default: true` berjalan saat Return dan mengambil fokus.

Untuk peringatan milik sistem, gunakan `cx.ShowAlert` ([layanan platform](../services.md#peringatan-dan-clipboard)).

## Aksesibilitas

Dialog membacakan judul dan deskripsinya saat terbuka. Fokus masuk dan kembali saat ditutup.

Butuh tampilan sendiri, atau presentasi iOS? Gunakan [`base.Dialog` dan `base.Sheet`](../authoring/base.md#dialog).
