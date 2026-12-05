---
title: Komponen tanpa gaya
description: Kontrol NSGo tanpa tampilan, untuk diberi gaya per bagian atau dijadikan dasar pustaka bergaya.
group: Menulis komponen
order: 103
---

`base` memuat setiap kontrol `ui`, dengan perilaku, state, dan aksesibilitas tetapi tanpa tampilan. Setiap bagian menerima `Class`, `Style`, dan `StyleFunc` ([Bagian dan state](parts.md)), sehingga Anda bisa memberinya desain sendiri, atau membungkusnya seperti `ui` ([Tampilan dan tema](looks.md)). Galeri menampilkan masing-masing di samping bentuk `ui`-nya.

Kontrol menerima `Invalid` untuk mengikuti sinyal validasi, diberi gaya dengan `aria-invalid:`.

## Button

`base.Button` mengambil tampilannya dari `Style` dan isinya dari `Children`:

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected`, dan `Expanded` melaporkan state ke gaya dan pembaca layar. `OnPressDown` dan `OnPressUp` memberi umpan balik tekanan.

## Checkbox

Satu gaya untuk kotak, satu untuk indikator, dan tanda Anda:

```go
base.Checkbox{
	Checked:        done.Get,
	OnChange:       done.Set,
	Label:          "Remember me",
	Style:          core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	IndicatorStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), BorderWidth: 1, CornerRadius: 5},
	Indicator:      core.Icon{SVG: lucide.Check(), Style: core.Style{FontSize: 14}},
	Children:       []core.Node{core.Text{Content: "Remember me"}},
}
```

Kelas `checked:` sampai ke indikator. `OnChangeEvent` juga menerima tombol pengubah tekanan, untuk seleksi rentang dengan Shift.

## Switch

Lintasan dan jempol, lalu label:

```go
base.Switch{
	Checked:    dark.Get,
	OnChange:   dark.Set,
	Label:      "Dark appearance",
	Style:      core.Style{Direction: core.Row, AlignItems: core.AlignCenter, Gap: 8},
	TrackStyle: core.Style{Width: core.Pt(38), Height: core.Pt(22), CornerRadius: 11},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

## Slider

`base.Slider` menerima `base.SingleValue(v)` atau `base.RangeValue(low, high)`, dan memberi gaya lintasan, indikator, dan jempol secara terpisah:

```go
level := core.NewSignal(cx, 3.0)
base.Slider{
	Value:      func() base.SliderValue { return base.SingleValue(level.Get()) },
	OnChange:   func(v base.SliderValue) { level.Set(v.End) },
	Min:        func() float64 { return 0 },
	Max:        func() float64 { return 10 },
	Step:       func() float64 { return 1 },
	Label:      "Level",
	Style:      core.Style{Height: core.Pt(28)},
	TrackStyle: core.Style{Height: core.Pt(4), CornerRadius: 2},
	ThumbStyle: core.Style{Width: core.Pt(18), Height: core.Pt(18), CornerRadius: 9},
}
```

`Axis` membuatnya vertikal, `Marks` menambahkan tanda, dan `OnChangeEnd` melaporkan saat seret berhenti.

## Rating

`base.Rating` menggambar setiap bintang sesuai seberapa penuh, dari 0 sampai 1:

```go
base.Rating{
	Value:    score.Get,
	OnChange: score.Set,
	Half:     true,
	Label:    "Rating",
	Star: func(i int, fill func() float64) core.Node {
		return core.Icon{SVGFunc: func() *core.SVG { return starOf(fill()) }}
	},
}
```

`Half` mengizinkan setengah bintang. Ia adalah satu perhentian Tab yang bisa diatur.

## Select

`base.Select` menerima item dan nilai `*string`, `nil` untuk tidak ada. Beri gaya pemicu, popup, dan baris:

```go
choice := core.NewSignal[*string](cx, nil)
base.Select{
	Items: func() []base.SelectItem {
		return []base.SelectItem{{Value: "s", Title: "Small"}, {Value: "m", Title: "Medium"}}
	},
	Value:      choice.Get,
	OnChange:   choice.Set,
	Label:      "Size",
	Style:      core.Style{Height: core.Pt(28), Padding: core.Symmetric(4, 10), BorderWidth: 1, CornerRadius: 6},
	PopupStyle: core.Style{Padding: core.All(4), CornerRadius: 8},
	ItemStyle:  core.Style{Padding: core.Symmetric(4, 8), CornerRadius: 4},
}
```

Item dengan `Group` sama berbagi header; `SearchField` menambahkan pencarian; `Cleanable` menambahkan tombol hapus.

## Tabs

`base.Tabs` memuat `base.Tab` dan menggambar indikator dari `IndicatorStyle`:

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` menerima gaya backdrop, lapisan, dan popup, sebuah `Animation` atau `TransitionShader`, dan anak-anak Anda. `OnConfirm` berjalan saat Return. `Presentation` memilih presentasi iOS. `base.Sheet` meluncur dari tepi mana pun; `base.Popover` tertambat ke pemicu. `base.ShowAlertDialog` menampilkan peringatan sistem:

```go
base.ShowAlertDialog(cx, base.AlertDialog{
	Title: "Delete the note?",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(label string) {
	if label == "Delete" {
		remove()
	}
})
```

## Menu

`base.Menu` membuka item dari pemicu Anda, dan `base.ContextMenu` di posisi penunjuk. `Checked` membuat item bisa dicentang, dan `Indicator` menggambar tandanya:

```go
base.Menu{Trigger: core.Text{Content: "Actions"}, Children: []core.Node{
	base.MenuItem{Label: "Show sidebar", Checked: sidebar.Get, OnSelect: func() { sidebar.Set(!sidebar.Get()) }},
	base.Submenu{Label: "Share", Children: []core.Node{
		base.MenuItem{Label: "Copy link", OnSelect: copyLink},
		base.MenuItem{Label: "Email", OnSelect: emailLink},
	}},
}}
```

## EmojiPicker

`base.EmojiPicker` mencari setiap emoji berdasarkan namanya dalam bahasa aplikasi, dengan kategori, terbaru, dan warna kulit:

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` adalah bentuk bertemanya.
