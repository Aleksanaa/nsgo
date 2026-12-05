---
title: ナビゲーション
description: ナビゲーションスタック、ヘッダー、モーダル、メニュー、タブバー。
group: コアコンセプト
order: 27
---

## スタック

`base.NewNav` はページのスタックを持ちます。`Push` で開き、`Pop` で戻り、`PopToRoot` で最初に戻り、`Replace` で一番上を差し替えます。下のページは状態を保ったままマウントされています。`ui.NavPage` はページに背景と `ui.NavHeader` を付けます。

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

iOS と Android では、ヘッダー、戻るボタン、遷移をシステムが描き、ほかでは `ui` が描きます。

- ページ自身の `Header` はタイトルを置き換えます（検索フィールドなど）。
- `HeaderLargeTitle` は大きなタイトルを表示し、スクロールで畳みます。
- `HeaderTitleStyle` はタイトルのフォントを設定します。
- `cx.OnBackPress` は戻る前に実行され、未保存の変更に使います。`NoPopOnSwipe` は iOS のスワイプで戻る操作を止めます。

## フルスクリーン

`mobile.Immersive(cx, true)` はスマートフォンでシステムバーを隠し、`false` で戻します。ページやダイアログは表示中だけ `StatusBar: core.StatusBarSetting{Immersive: core.ToggleOn}` で要求できます。

## モーダル

`ui.Dialog` はアプリの上に面を表示し、`ui.Sheet` は下からパネルを出します。どちらも Esc か外側のタップで閉じます。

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

`ui.AlertDialog` は確認を求め、`cx.ShowAlert` はシステムのアラートを表示します（[ダイアログ](ui/dialog.md)）。

## メニュー

`ui.Menu` はボタンから項目を開き、`ui.ContextMenu` は右クリックか長押しで開きます。`ui.Popover`、`ui.HoverCard`、`ui.Tooltip` はコントロールの横にほかの内容を表示します。

```go
ui.Menu{Trigger: ui.Button{Text: "Actions", Variant: ui.ButtonSecondary}, Children: []core.Node{
	ui.MenuItem{Text: "Rename", OnSelect: rename},
	ui.MenuItem{Text: "Duplicate", OnSelect: duplicate},
	ui.MenuItem{Text: "Delete", Variant: ui.MenuItemDanger, OnSelect: remove},
}}
```

ポップオーバーの `OnPress` が false を返すと閉じたままになり、場合によってだけ確認する操作に使えます。

```go
ui.Popover{Trigger: ui.Button{Text: "Ship", Disabled: nothingToShip}, OnPress: func() bool {
	if !protected() {
		ship()
	}
	return protected()
}, Children: []core.Node{confirmShip}}
```

## タブ

- `ui.Tabs` はセグメントコントロールかタブリストです。
- `ui.Sidebar` はデスクトップのサイドバーのセクションを持ちます。
- `ui.TabShell` はアプリのトップレベルのセクションをタブバーの横に置きます。システムアイコンを使うと iOS と Android ではシステムのバーを使い、ほかでは自前で描きます。`BarHidden` で詳細ページでは隠します。
- `mobile.TabBar` は iOS と Android のシステムのタブバーで、Liquid Glass か Material の見た目です。`Badge` は数字かドットを表示します。

```go
mobile.TabBar{
	Items: []mobile.TabBarItem{{Title: "Home", Icon: "house"}, {Title: "Search", Icon: "magnifyingglass"}},
	Selected: func() int { return tab.Get() },
	OnChange: func(i int) { tab.Set(i) },
}
```

`mobile.IsAvailable(cx)` はシステムのバーが表示されるかを返します。ほかでは `ui.Tabs` を使ってください。
