---
title: 选择器
description: 从列表中选一个值，以下拉菜单或底部面板显示。
group: 组件
order: 46
---

`ui.Select` 从列表中选一个值。`Presentation: base.PresentSheet` 改为在底部面板中显示列表。

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options:  []ui.Option[string]{{Value: "s", Label: "小"}, {Value: "m", Label: "中"}, {Value: "l", Label: "大"}},
	Value:    size.Get,
	OnChange: size.Set,
	Label:    "尺寸",
}
```

## 选项与搜索

- 每个 `ui.Option` 有 `Value` 和 `Label`，还可以有 `Group`、`Icon` 或 `Disabled`。
- `OptionsFunc` 跟随 signal。
- `Searchable` 支持输入筛选；`OnClear` 添加清除按钮。

```go preview=select/searchable height=400
ui.Select[string]{
	Options:           languages,
	Value:             language.Get,
	OnChange:          language.Set,
	Searchable:        true,
	SearchPlaceholder: "搜索语言",
	OnClear:           func() { language.Set("") },
	Placeholder:       "选择语言",
}
```

## 尺寸

选择器默认宽 200 点，除非 `Style` 另行设置。它的高度和字体跟随 `Style`，所以能和小按钮对齐：

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## 键盘

回车、空格和方向键打开列表；输入文字跳到对应选项。按 Esc 关闭且不做修改。

需要自己的触发器或外观？用 [`base.Select`](../authoring/base.md#select)。
