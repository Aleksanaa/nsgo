---
title: Stilsiz bileşenler
description: Parça parça stil vermek veya üzerine stilli bir kitaplık kurmak için NSGo'nun görünümsüz denetimleri.
group: Bileşen yazma
order: 103
---

`base`, `ui`'daki her denetimi davranış, durum ve erişilebilirlikle ama görünümsüz olarak içerir. Her parça bir `Class`, `Style` ve `StyleFunc` alır ([Parçalar ve durumlar](parts.md)); böylece ona kendi tasarımınızı verebilir veya onu `ui`'nin yaptığı gibi sarabilirsiniz ([Görünümler ve temalar](looks.md)). Galeri her birini `ui` biçiminin yanında gösterir.

Denetimler, `aria-invalid:` ile stillenen bir doğrulama sinyalini izlemek için `Invalid` alır.

## Button

`base.Button` görünümünü `Style`'dan, içeriğini `Children`'dan alır:

```go
base.Button{
	Label:   "Save",
	OnPress: func(core.PressEvent) { save() },
	Style: core.Style{Background: core.RGB(0x007aff), Padding: core.Symmetric(8, 14), CornerRadius: 8, AlignSelf: core.AlignStart,
		Active: &core.Style{Opacity: core.Alpha(0.85)}},
	Children: []core.Node{core.Text{Content: "Save", Style: core.Style{Color: core.RGB(0xffffff)}}},
}
```

`Disabled`, `Busy`, `Selected` ve `Expanded` durumu stillere ve ekran okuyuculara bildirir. `OnPressDown` ve `OnPressUp` basış geri bildirimi verir.

## Checkbox

Kutu için bir stil, gösterge için bir stil ve sizin işaretiniz:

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

`checked:` sınıfları göstergeye ulaşır. `OnChangeEvent`, Shift ile aralık seçimi için basışın değiştirici tuşlarını da alır.

## Switch

Bir iz ve bir başparmak, ardından etiket:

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

`base.Slider`, `base.SingleValue(v)` veya `base.RangeValue(low, high)` alır ve izi, göstergeyi ve başparmakları ayrı ayrı stillendirir:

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

`Axis` onu dikey yapar, `Marks` çentikler ekler ve `OnChangeEnd` bir sürükleme bittiğinde bildirir.

## Rating

`base.Rating` her yıldızı 0'dan 1'e ne kadar dolu olduğuna göre çizer:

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

`Half` yarım yıldızlara izin verir. Tek ayarlanabilir bir Tab durağıdır.

## Select

`base.Select` öğeler ve bir `*string` değer alır, hiçbiri için `nil`. Tetikleyiciyi, açılır pencereyi ve satırları stillendirin:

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

Aynı `Group`'a sahip öğeler bir başlığı paylaşır; `SearchField` arama ekler; `Cleanable` bir temizle düğmesi ekler.

## Tabs

`base.Tabs`, `base.Tab`'leri tutar ve göstergeyi `IndicatorStyle`'dan çizer:

```go
base.Tabs{Label: "Sections", IndicatorStyle: core.Style{Height: core.Pt(2), Background: core.RGB(0x007aff)}, Children: []core.Node{
	base.Tab{Label: "Overview", Selected: func() bool { return section.Get() == "overview" },
		OnPress: func(core.PressEvent) { section.Set("overview") }, Children: []core.Node{core.Text{Content: "Overview"}}},
	base.Tab{Label: "Activity", Selected: func() bool { return section.Get() == "activity" },
		OnPress: func(core.PressEvent) { section.Set("activity") }, Children: []core.Node{core.Text{Content: "Activity"}}},
}}
```

## Dialog

`base.Dialog` arka plan, katman ve açılır pencere stilleri, bir `Animation` veya `TransitionShader` ve çocuklarınızı alır. `OnConfirm` Return'de çalışır. `Presentation` bir iOS sunumu seçer. `base.Sheet` herhangi bir kenardan kayar; `base.Popover` bir tetikleyiciye tutturulur. `base.ShowAlertDialog` sistemin uyarısını gösterir:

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

`base.Menu` öğeleri tetikleyicinizden, `base.ContextMenu` işaretçide açar. `Checked` bir öğeyi işaretlenebilir yapar ve `Indicator` işaretini çizer:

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

`base.EmojiPicker`, kategoriler, son kullanılanlar ve ten renkleriyle her emojiyi uygulamanın dillerindeki adlarıyla arar:

```go
base.EmojiPicker{
	Recent:   recent.Get,
	OnSelect: func(e base.Emoji) { insert(e.Emoji) },
	Style:    core.Style{Width: core.Pt(320), Height: core.Pt(360)},
}
```

`ui.EmojiPicker` temalı biçimdir.
