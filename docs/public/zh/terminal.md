---
title: 终端
description: 在终端中运行程序或显示远程会话。
group: 核心概念
order: 35
---

## 会话

`base/terminal` 运行终端会话并显示它；`ui/terminal` 加上 `ui` 的外观、右键菜单和触屏按键栏。会话由应用创建和关闭。

```go
t, err := terminal.New(terminal.Options{CursorBlink: true})
if err != nil {
	return core.Text{Content: err.Error()}
}
cx.Cleanup(func() { t.Close() })
return terminal.View{
	Terminal: t, AutoFocus: true,
	MinimumContrast: 4.5, PaddingColor: terminal.PaddingExtend,
	Style: core.Style{FlexGrow: 1},
}
```

- 桌面运行本地程序；用 `Command` 选择程序。
- 手机和浏览器通过 `Options.Conn` 连接远程程序，它是一个 `io.ReadWriteCloser`，比如 WebSocket 适配器。
- 浏览器版本以 WebAssembly 内嵌 libghostty-vt，不需要安装任何东西。

## 外观

- `Font`、`Theme` 和 `DarkTheme` 设置字体和颜色。
- `MinimumContrast: 4.5` 让文字在任何背景上都清晰。
- `Padding` 和 `PaddingColor` 设置网格周围的空白。
- `Options.Cursor` 和 `CursorBlink` 设置光标。

## 搜索

`Search(text)` 高亮匹配项，`SearchNext` 和 `SearchPrevious` 逐个跳转，`EndSearch` 清除。

## 快捷键与缩放

`Keybinds` 修改快捷键。默认 `mod+=` 和 `mod+-` 缩放，`mod+0` 复原。

```go
ref := &terminal.Ref{}
view := terminal.View{
	Terminal: session, Ref: ref,
	Keybinds: []terminal.Keybind{
		{Key: "ctrl+shift+k", Action: terminal.ClearScreen},
		{Key: "mod+=", Action: terminal.IncreaseFontSize, Amount: 2},
	},
}
```

`Ref.SetFontSize` 和 `Ref.Perform` 从应用自己的控件执行操作。

## 鼠标与菜单

- 请求鼠标的程序能收到点击和拖动；按住 Shift 仍可选择文字。`MouseReporting` 返回 false 时鼠标保留给选择。
- 右键打开复制、粘贴、全选和清除。`RightClickAction` 可以修改。
- 程序可以用 Kitty 协议显示图片；`Options.ImageLimit` 限制占用的内存。

## 链接与剪贴板

- Command 点击（Windows 和 Linux 上是 Control 点击）打开 URL 和本地文件路径。
- 除非 `AllowClipboardRead` 和 `AllowClipboardWrite` 允许，程序不能读写剪贴板。
