---
title: Navigasi
description: Tumpukan navigasi, header, modal, menu, dan bilah tab.
group: Konsep inti
order: 27
---

## Tumpukan

`base.NewNav` menyimpan tumpukan halaman: `Push` membuka satu, `Pop` kembali, `PopToRoot` kembali ke yang pertama, `Replace` mengganti yang teratas. Halaman di bawahnya tetap terpasang bersama state-nya. `ui.NavPage` memberi halaman latar dan `ui.NavHeader`.

```go
nav := base.NewNav(cx, "inbox")

return nav.Stack(core.Style{FlexGrow: 1}, func(cx *core.Scope, route string, depth func() int) base.NavPage {
	if route == "inbox" {
		return ui.NavPage(cx, base.NavPage{Title: "Inbox", Children: []core.Node{
			ui.Button{Text: "Open a message", OnPress: func() { nav.Push("message") }},
		}}, ui.NavHeader{})
	}
	return ui.NavPage(cx, base.NavPage{Title: "Message"}, ui.NavHeader{
		OnBack: func() { nav.Pop(1) }, BackLabel: "Inbox",
		Trailing: []core.Node{ui.IconButton{Icon: lucide.Archive, Label: "Archive", Variant: ui.IconButtonGhost, OnPress: archive}},
	})
})
```

Di iOS dan Android, sistem menggambar header, tombol kembalinya, dan transisinya. Di tempat lain, `ui` yang menggambarnya.

- `Header` milik halaman menggantikan judul, misalnya dengan kolom pencarian.
- `HeaderLargeTitle` menampilkan judul besar yang menciut saat halaman digulir.
- `HeaderTitleStyle` mengatur font judul.
- `cx.OnBackPress` berjalan sebelum kembali, untuk perubahan yang belum disimpan. `NoPopOnSwipe` mematikan geser kembali di iOS.

## Layar penuh

`mobile.Immersive(cx, true)` menyembunyikan bilah sistem di ponsel, dan `false` memunculkannya kembali. Halaman atau dialog bisa memintanya selama tampil dengan `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}`.

## Modal

`ui.Dialog` menampilkan permukaan di atas aplikasi; `ui.Sheet` menggeser panel ke atas. Keduanya tertutup dengan Escape atau tekan di luar.

```go
ui.Dialog{
	Open:         dialog.Get,
	OnOpenChange: func(open bool, _ base.Reason) { dialog.Set(open) },
	Title:        "Rename",
	Description:  "The new name shows everywhere.",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "Cancel", Variant: ui.ButtonSecondary, OnPress: func() { dialog.Set(false) }},
		ui.Button{Text: "Save", OnPress: save},
	},
}
```

`ui.AlertDialog` meminta konfirmasi, dan `cx.ShowAlert` menampilkan peringatan sistem ([Dialog](ui/dialog.md)).

## Menu

`ui.Menu` membuka item dari tombol. `ui.ContextMenu` membukanya dengan klik kanan atau tekan lama. `ui.Popover`, `ui.HoverCard`, dan `ui.Tooltip` menampilkan konten lain di samping kontrol.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

`OnPress` milik popover bisa mengembalikan false agar tetap tertutup, untuk aksi yang hanya kadang meminta konfirmasi lebih dulu:

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## Tab

- `ui.Tabs` adalah kontrol tersegmentasi atau daftar tab.
- `ui.Sidebar` memuat bagian-bagian sidebar desktop.
- `ui.TabShell` menjaga bagian tingkat atas di samping bilah tab. Dengan ikon sistem, ia memakai bilah sistem di iOS dan Android, dan menggambar sendiri di tempat lain. `BarHidden` menyembunyikannya di halaman detail.
- `mobile.TabBar` adalah bilah tab sistem di iOS dan Android, bergaya Liquid Glass atau Material. `Badge` menampilkan angka atau titik.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` memberi tahu apakah bilah sistem tampil; di tempat lain gunakan `ui.Tabs`.
