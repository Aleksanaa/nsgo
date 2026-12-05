---
title: 表單
description: 文字欄位、焦點、鍵盤、選項和校驗。
group: 核心概念
order: 28
---

## 文字欄位

`ui.Input` 是平台的文字欄位。用 `Value` 和 `OnChange` 時，文字由應用程式儲存：

```go
name, email := core.NewSignal(cx, ""), &core.Ref{}

ui.Input{
	Value:         name.Get,
	OnChange:      name.Set,
	Placeholder:   "你的名字",
	ReturnKeyType: core.ReturnKeyNext,
	OnSubmit:      func(string) { email.Focus() },
}
```

- `Masked` 隱藏字元；`Multiline` 換行並隨內容增高。
- `Readonly` 允許選擇但不能編輯；`Disabled` 禁用。
- `KeyboardType` 選擇手機鍵盤，比如 `core.KeyboardEmail`。
- `AutoComplete` 告訴系統要自動填充什麼。
- `MaxLength` 限制長度。
- `OnKeyPress` 和 `OnPaste` 接收按鍵和貼上。
- `Suggest` 配合 `ui.SuggestList`，在 `@` 或其他觸發字元後提供補全。

## 焦點與鍵盤

`Ref.Focus()` 聚焦文字欄位；`cx.DismissKeyboard()` 收起手機鍵盤。`OnFocus` 和 `OnBlur` 跟蹤焦點。

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

用 `core.EnvKeyboard` 讓內容停在手機鍵盤上方，並隨鍵盤動畫移動：

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

捲動檢視可以在拖動時收起鍵盤：

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## 選項

- `ui.Switch`：立即生效的設定。
- `ui.Checkbox`：選中、未選中或部分選中。
- `ui.RadioGroup` 和 `ui.Radio`：幾項中選一項。
- `ui.Select`：多項中選一項，用下拉選單或底部面板。
- `ui.NumberInput`：數字，帶 `Min`、`Max`、`Step` 和 `Precision`。
- `ui.DatePicker`、`ui.TimeField`、`ui.ColorPicker`、`ui.TagInput` 和 `ui.OtpInput`。

```go
notifications := core.NewSignal(cx, true)
ui.Switch{Checked: notifications.Get, OnChange: notifications.Set, Label: "通知"}

size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options:  []ui.Option[string]{{Value: "s", Label: "小"}, {Value: "m", Label: "中"}, {Value: "l", Label: "大"}},
	Value:    size.Get,
	OnChange: size.Set,
	Label:    "尺寸",
}
```

```go
gravity := core.NewSignal(cx, 9.81)
ui.NumberInput{Value: gravity.Get, OnChange: gravity.Set, Min: 0, Max: 100, Step: 0.1, Precision: 0.01, Label: "重力"}
```

## 分組行

`ui.FormSection` 把行放在卡片上，上方有標題，下方有腳註，行之間有分隔線。`ui.FormRow` 是一行：標題、詳情、圖示或控制項。

- `CardStyle` 修改卡片；`DividerInset` 調整分隔線。
- `LeadingWidth`、`TileSize` 和 `MinHeight` 調整行的尺寸。
- 單選時，用 `base.RadioGroup` 包住分組，並給行設定 `Role: core.RoleRadio`。

## 校驗

規則由應用程式決定：把錯誤放在 訊號 裡，在 `OnSubmit` 或 `OnBlur` 中設定，用 `core.Show` 顯示：

```go
address := core.NewSignal(cx, "")
err := core.NewSignal(cx, "")
colors := ui.ColorsOf(cx)
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{
		Value:    address.Get,
		OnChange: func(v string) { address.Set(v); err.Set("") },
		Label:    "郵箱",
		OnSubmit: func(string) {
			if !strings.Contains(address.Get(), "@") {
				err.Set("請輸入郵箱地址。")
			}
		},
	},
	core.Show{
		When: func() bool { return err.Get() != "" },
		Then: func(*core.Scope) core.Node { return ui.Textf(err.Get, 12, ui.Regular, colors.Danger) },
	},
}}
```

`cx.AnimateLayout` 讓提示以動畫出現。
