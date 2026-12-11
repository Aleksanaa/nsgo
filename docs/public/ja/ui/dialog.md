---
title: ダイアログ
description: モーダル、シート、アラート。
group: コンポーネント
order: 51
---

`ui.Dialog` はアプリの上に面を表示します。[`ui.SetAdapt`](../ui.md) を使うと小さなウィンドウでは下からのシートになります。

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

## 開閉

開いているかどうかはアプリが持ちます。`OnOpenChange` は Esc や外側のタップなど、閉じる要求をその理由とともに受け取ります。

- `NoCloseOnEscape` と `NoCloseOnBackdropPress` で開いたままにします。
- `Title`、`Description`、`Footer` で中身を埋め、`Bare` は面全体を `Children` に任せます。
- `Leading` と `Trailing` はタイトルの横にキャンセルや完了などのボタンを置きます。
- `Style` と `StyleFunc` で面のスタイルを変えます。

## シート

`ui.Sheet` は下から出るパネルです。外側のタップ、Esc、戻るで `OnClose` が呼ばれ、`CloseOnSwipe` で下スワイプでも閉じます。

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## アラート

`ui.AlertDialog` は確認を求めます。どのアクションでも閉じ、外側のタップでは閉じません。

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

- `Role: core.AlertCancel` は Esc か戻るで実行されます。
- `Default: true` は Return で実行され、フォーカスを受けます。

システムのアラートには `cx.ShowAlert` を使います（[プラットフォームサービス](../services.md#アラートとクリップボード)）。

## アクセシビリティ

ダイアログは開くとタイトルと説明を読み上げます。フォーカスは中に移り、閉じると戻ります。

独自の見た目や iOS の表示方法が必要なら [`base.Dialog` と `base.Sheet`](../authoring/base.md#dialog) を使ってください。
