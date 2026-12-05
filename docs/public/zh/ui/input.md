---
title: 输入框
description: 平台的文本框，以及焦点和键盘。
group: 组件
order: 43
---

`ui.Input` 是平台的文本框。用 `Value` 和 `OnChange` 时，文本由应用保存。

```go preview=input/basic
name := core.NewSignal(cx, "")
ui.Input{
	Value:       name.Get,
	OnChange:    name.Set,
	Placeholder: "你的名字",
	TestID:      "name",
}
```

`OnSubmit` 在按回车时运行。把值设为 `""` 即可清空：

```go preview=input/submit
draft := core.NewSignal(cx, "")
ui.Input{Value: draft.Get, OnChange: draft.Set, Placeholder: "新任务",
	OnSubmit: func(string) { add(); draft.Set("") }}
```

用 `DefaultValue` 代替 `Value` 时，文本框自己保存文本。

## 选项

- `Multiline` 换行并增高；`Masked` 隐藏字符。
- `Readonly` 允许选择但不能编辑；`Disabled` 禁用。
- `MaxLength` 限制长度。
- `KeyboardType`、`ReturnKeyType` 和 `AutoComplete` 调整手机键盘和自动填充。
- `InputSource` 在聚焦时切换键盘布局，比如代码输入框切到英文。

```go
ui.Input{Masked: true, Value: password.Get, OnChange: password.Set,
	AutoComplete: core.AutoCompletePassword}
```

## 样式

`Style` 只替换它设置的部分：高度、字体、颜色。`ui.Field` 是没有边框的文本框，看起来像普通文字但可以编辑：

```go
ui.Input{Placeholder: "Filter", Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
ui.Field{DefaultValue: "Untitled", Style: core.Style{FontSize: 24, FontWeight: ui.Bold,
	Background: core.Transparent, BorderWidth: core.Zero}}
```

## 焦点与事件

`Ref` 聚焦和取消聚焦文本框。`OnFocus`、`OnBlur`、`OnKeyPress`、`OnPaste` 和 `OnSelectionChange` 跟踪用户的操作。

```go
email := &core.Ref{}
ui.Input{Ref: email, Placeholder: "you@example.com"}
email.Focus()
```

用 `core.EnvKeyboard` 让内容停在手机键盘上方（[表单](../forms.md#焦点与键盘)）。

## 校验

规则由应用决定（[表单](../forms.md#校验)）：

```go preview=input/validation
err := core.NewSignal(cx, "")
core.View{Style: core.Style{Gap: 4}, Children: []core.Node{
	ui.Input{Value: email.Get, OnChange: email.Set, Label: "邮箱",
		OnSubmit: func(string) {
			if !strings.Contains(email.Get(), "@") {
				err.Set("请输入邮箱地址。")
			} else {
				err.Set("")
			}
		}},
	ui.Textf(err.Get, 12, ui.Regular, colors.Danger),
}}
```

## 无障碍

没有可见标签的文本框请设置 `Label`：占位文字不是标签。
