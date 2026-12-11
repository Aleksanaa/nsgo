---
title: 對話框
description: 模態框、底部面板和提醒框。
group: 元件
order: 51
---

`ui.Dialog` 在應用程式上方顯示一個介面，搭配 [`ui.SetAdapt`](../ui.md) 在小視窗中是從底部彈出的面板。

```go preview=dialog/basic height=360
open := core.NewSignal(cx, false)
ui.Dialog{
	Open:         open.Get,
	OnOpenChange: func(v bool, _ base.Reason) { open.Set(v) },
	Title:        "重新命名檔案",
	Description:  "新名稱會顯示在所有地方。",
	Children:     []core.Node{ui.Input{Value: name.Get, OnChange: name.Set}},
	Footer: []core.Node{
		ui.Button{Text: "取消", Variant: ui.ButtonSecondary, OnPress: func() { open.Set(false) }},
		ui.Button{Text: "儲存", OnPress: save},
	},
}
```

## 開啟與關閉

是否開啟由應用程式儲存。`OnOpenChange` 接收每次關閉請求及其原因，比如按 Esc 或點選外部。

- `NoCloseOnEscape` 和 `NoCloseOnBackdropPress` 讓它保持開啟。
- `Title`、`Description` 和 `Footer` 填充內容；`Bare` 把整個介面交給 `Children`。
- `Leading` 和 `Trailing` 在標題兩側放按鈕，比如"取消"和"完成"。
- `Style` 和 `StyleFunc` 修改介面樣式。

## 底部面板

`ui.Sheet` 是從底部滑出的面板。點選外部、按 Esc 或返回會呼叫 `OnClose`；`CloseOnSwipe` 增加向下滑動關閉。

```go preview=dialog/sheet height=320
ui.Sheet{Open: filters.Get, OnClose: func() { filters.Set(false) }, Children: filterControls}
```

## 提醒框

`ui.AlertDialog` 請使用者確認。每個操作都會關閉它；點選外部不會。

```go preview=dialog/alert height=320
ui.AlertDialog{
	Open:         confirm.Get,
	OnOpenChange: func(v bool, _ base.Reason) { confirm.Set(v) },
	Title:        "刪除這條筆記？",
	Description:  "此操作無法撤銷。",
	Actions: []ui.AlertAction{
		{Text: "取消", Variant: ui.ButtonSecondary, Role: core.AlertCancel},
		{Text: "刪除", Variant: ui.ButtonDanger, Role: core.AlertDestructive, Default: true, OnPress: remove},
	},
}
```

- `Role: core.AlertCancel` 在按 Esc 或返回時執行。
- `Default: true` 在按回車時執行，並獲得焦點。

要使用系統自己的提醒框，用 `cx.ShowAlert`（[平台服務](../services.md#提醒框與剪貼簿)）。

## 無障礙

對話框開啟時會讀出標題和描述。焦點移入，關閉後返回。

需要自己的外觀，或 iOS 的呈現方式？用 [`base.Dialog` 和 `base.Sheet`](../authoring/base.md#dialog)。
