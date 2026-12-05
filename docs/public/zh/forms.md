---
title: 表单
description: 文本框、焦点、键盘、选项和校验。
group: 核心概念
order: 28
---

## 文本框

`ui.Input` 是平台的文本框。用 `Value` 和 `OnChange` 时，文本由应用保存：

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

- `Masked` 隐藏字符；`Multiline` 换行并随内容增高。
- `Readonly` 允许选择但不能编辑；`Disabled` 禁用。
- `KeyboardType` 选择手机键盘，比如 `core.KeyboardEmail`。
- `AutoComplete` 告诉系统要自动填充什么。
- `MaxLength` 限制长度。
- `OnKeyPress` 和 `OnPaste` 接收按键和粘贴。
- `Suggest` 配合 `ui.SuggestList`，在 `@` 或其他触发字符后提供补全。

## 焦点与键盘

`Ref.Focus()` 聚焦文本框；`cx.DismissKeyboard()` 收起手机键盘。`OnFocus` 和 `OnBlur` 跟踪焦点。

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

用 `core.EnvKeyboard` 让内容停在手机键盘上方，并随键盘动画移动：

```go
core.View{Style: core.Style{
	Padding:    core.All(16),
	PaddingEnv: core.EnvEdges{Bottom: core.EnvKeyboard},
	Gap:        12,
}, Children: form}
```

滚动视图可以在拖动时收起键盘：

```go
core.Scroll{Behavior: core.ScrollBehavior{
	KeyboardDismissMode:       core.KeyboardDismissOnDrag,
	KeyboardShouldPersistTaps: core.KeyboardTapsHandled,
}, Children: []core.Node{form}}
```

## 选项

- `ui.Switch`：立即生效的设置。
- `ui.Checkbox`：选中、未选中或部分选中。
- `ui.RadioGroup` 和 `ui.Radio`：几项中选一项。
- `ui.Select`：多项中选一项，用下拉菜单或底部面板。
- `ui.NumberInput`：数字，带 `Min`、`Max`、`Step` 和 `Precision`。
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

## 分组行

`ui.FormSection` 把行放在卡片上，上方有标题，下方有脚注，行之间有分隔线。`ui.FormRow` 是一行：标题、详情、图标或控件。

- `CardStyle` 修改卡片；`DividerInset` 调整分隔线。
- `LeadingWidth`、`TileSize` 和 `MinHeight` 调整行的尺寸。
- 单选时，用 `base.RadioGroup` 包住分组，并给行设置 `Role: core.RoleRadio`。

## 校验

规则由应用决定：把错误放在 signal 里，在 `OnSubmit` 或 `OnBlur` 中设置，用 `core.Show` 显示：

```go
address := core.NewSignal(cx, "")
err := core.NewSignal(cx, "")
colors := ui.ColorsOf(cx)
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{
		Value:    address.Get,
		OnChange: func(v string) { address.Set(v); err.Set("") },
		Label:    "邮箱",
		OnSubmit: func(string) {
			if !strings.Contains(address.Get(), "@") {
				err.Set("请输入邮箱地址。")
			}
		},
	},
	core.Show{
		When: func() bool { return err.Get() != "" },
		Then: func(*core.Scope) core.Node { return ui.Textf(err.Get, 12, ui.Regular, colors.Danger) },
	},
}}
```

`cx.AnimateLayout` 让提示以动画出现。
