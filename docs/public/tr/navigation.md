---
title: Gezinme
description: Gezinme yığınları, başlıklar, modallar, menüler ve sekme çubukları.
group: Temel kavramlar
order: 27
---

## Bir yığın

`base.NewNav` bir sayfa yığını tutar: `Push` bir sayfa açar, `Pop` geri gider, `PopToRoot` ilk sayfaya döner, `Replace` en üsttekini değiştirir. Alttaki sayfalar durumlarıyla birlikte bağlı kalır. `ui.NavPage` bir sayfaya arka plan ve bir `ui.NavHeader` verir.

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

iOS ve Android'de başlığı, geri düğmesini ve geçişini sistem çizer. Başka yerlerde `ui` çizer.

- Bir sayfanın kendi `Header`'ı başlığın yerini alır; örneğin bir arama alanıyla.
- `HeaderLargeTitle`, sayfa kaydıkça küçülen büyük bir başlık gösterir.
- `HeaderTitleStyle` başlığın yazı tipini ayarlar.
- `cx.OnBackPress`, kaydedilmemiş değişiklikler için geri gitmeden önce çalışır. `NoPopOnSwipe`, iOS'un kaydırarak geri gitmesini kapatır.

## Tam ekran

`mobile.Immersive(cx, true)` telefonlarda sistem çubuklarını gizler, `false` geri getirir. Bir sayfa veya iletişim kutusu, gösterildiği sürece bunu `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}` ile isteyebilir.

## Modallar

`ui.Dialog` uygulamanın üzerinde bir yüzey gösterir; `ui.Sheet` aşağıdan bir panel kaydırır. İkisi de Escape veya dışarıya basışla kapanır.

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

`ui.AlertDialog` onay ister, `cx.ShowAlert` sistemin uyarısını gösterir ([Dialog](ui/dialog.md)).

## Menüler

`ui.Menu` öğeleri bir düğmeden açar. `ui.ContextMenu` onları sağ tıklama veya uzun basışla açar. `ui.Popover`, `ui.HoverCard` ve `ui.Tooltip` bir denetimin yanında başka içerik gösterir.

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

Bir popover'ın `OnPress`'i kapalı kalmak için false döndürebilir; bu, yalnızca bazen önce soran bir eylem içindir:

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## Sekmeler

- `ui.Tabs` bir bölümlü denetim veya sekme listesidir.
- `ui.Sidebar` bir masaüstü kenar çubuğunun bölümlerini tutar.
- `ui.TabShell` üst düzey bölümleri bir sekme çubuğunun yanında tutar. Sistem simgeleriyle iOS ve Android'de sistemin çubuğunu kullanır, başka yerlerde kendininkini çizer. `BarHidden` onu ayrıntı sayfalarında gizler.
- `mobile.TabBar`, iOS ve Android'de Liquid Glass veya Material görünümlü sistem sekme çubuğudur. `Badge` bir sayı veya nokta gösterir.

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` sistem çubuğunun görünüp görünmediğini söyler; başka yerlerde `ui.Tabs` kullanın.
