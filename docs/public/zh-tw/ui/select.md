---
title: 選擇器
description: 從清單中選一個值，以下拉選單或底部面板顯示。
group: 元件
order: 46
---

`ui.Select` 從清單中選一個值。`Presentation: base.PresentSheet` 改為在底部面板中顯示清單。

```go preview=select/basic height=280
size := core.NewSignal(cx, "m")
ui.Select[string]{
	Options:  []ui.Option[string]{{Value: "s", Label: "小"}, {Value: "m", Label: "中"}, {Value: "l", Label: "大"}},
	Value:    size.Get,
	OnChange: size.Set,
	Label:    "尺寸",
}
```

## 選項與搜尋

- 每個 `ui.Option` 有 `Value` 和 `Label`，還可以有 `Group`、`Icon` 或 `Disabled`。
- `OptionsFunc` 跟隨 訊號。
- `Searchable` 支援輸入篩選；`OnClear` 新增清除按鈕。

```go preview=select/searchable height=400
ui.Select[string]{
	Options:           languages,
	Value:             language.Get,
	OnChange:          language.Set,
	Searchable:        true,
	SearchPlaceholder: "搜尋語言",
	OnClear:           func() { language.Set("") },
	Placeholder:       "選擇語言",
}
```

## 尺寸

選擇器預設寬 200 點，除非 `Style` 另行設定。它的高度和字型跟隨 `Style`，所以能和小按鈕對齊：

```go
ui.Select[string]{Options: sizes, Value: size.Get, OnChange: size.Set, Label: "Size",
	Style: core.Style{Height: core.Pt(ui.SizeSmall.Height()), FontSize: 12}}
```

## 鍵盤

回車、空格和方向鍵開啟清單；輸入文字跳到對應選項。按 Esc 關閉且不做修改。

需要自己的觸發器或外觀？用 [`base.Select`](../authoring/base.md#select)。
