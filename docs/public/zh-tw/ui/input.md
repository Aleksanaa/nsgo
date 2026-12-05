---
title: 輸入框
description: 平台的文字欄位，以及焦點和鍵盤。
group: 元件
order: 43
---

`ui.Input` 是平台的文字欄位。用 `Value` 和 `OnChange` 時，文字由應用程式儲存。

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "你的名字",
	TestID:      "name",
}
```

`OnSubmit` 在按回車時執行。把值設為 `""` 即可清空：

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "新任務",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

用 `DefaultValue` 代替 `Value` 時，文字欄位自己儲存文字。

## 選項

- `Multiline` 換行並增高；`Masked` 隱藏字元。
- `Readonly` 允許選擇但不能編輯；`Disabled` 禁用。
- `MaxLength` 限制長度。
- `KeyboardType`、`ReturnKeyType` 和 `AutoComplete` 調整手機鍵盤和自動填充。
- `InputSource` 在聚焦時切換鍵盤版面配置，比如程式碼輸入框切到英文。

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## 樣式

`Style` 只替換它設定的部分：高度、字型、顏色。`ui.Field` 是沒有邊框的文字欄位，看起來像普通文字但可以編輯：

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## 焦點與事件

`Ref` 聚焦和取消聚焦文字欄位。`OnFocus`、`OnBlur`、`OnKeyPress`、`OnPaste` 和 `OnSelectionChange` 跟蹤使用者的操作。

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

用 `core.EnvKeyboard` 讓內容停在手機鍵盤上方（[表單](../forms.md#焦點與鍵盤)）。

## 校驗

規則由應用程式決定（[表單](../forms.md#校驗)）：

```go preview=input/validation
err := core.NewSignal(cx, "")
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{Value: email.Get, OnChange: email.Set, Label: "郵箱",
		OnSubmit: func(string) {
			if !strings.Contains(email.Get(), "@") {
				err.Set("請輸入郵箱地址。")
			} else {
				err.Set("")
			}
		}},
	ui.Textf(err.Get, 12, ui.Regular, colors.Danger),
}}
```

## 無障礙

沒有可見標籤的文字欄位請設定 `Label`：佔位文字不是標籤。
