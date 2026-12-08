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
- `Options.OnOutput` 在终端锁外接收每批原始输出字节的副本（可用于解析自定义 OSC 序列），`Options.OnDir` 在 shell 通过 OSC 7 报告工作目录变化时触发。
- `Terminal.AltScreen`、`Terminal.Modes`（活动屏幕、括号粘贴、光标/小键盘模式、鼠标跟踪、同步输出、焦点事件、modifyOtherKeys 和 Kitty 键盘标志）、`Terminal.VT`（包含屏幕、回滚区和模式的 VT/ANSI 快照）以及 `Terminal.Reset` 可在不停止程序的情况下检查和重置会话。

## 外观与网格尺寸

- `Font`、`Theme` 和 `DarkTheme` 设置字体和颜色。
- `MinimumContrast: 4.5` 让文字在任何背景上都清晰。
- `Padding` 和 `PaddingColor` 设置网格周围的空白。
- `Options.Cursor` 和 `CursorBlink` 设置初始光标；`Terminal.SetCursor` 和 `Terminal.SetCursorBlink` 可在运行中的终端上实时更新。
- 已挂载的 `View` 默认按像素大小自动计算行列数。在 `View` 上设置 `Cols` 或 `Rows`，或调用 `Ref.SetGridSize(cols, rows)`，即可为视图和底层 PTY 指定固定网格尺寸；设为 0 则恢复该轴的自动计算。

## 搜索与命令标记

- `Search(text)` 高亮忽略 ASCII 大小写的字面量匹配项，`SearchWith(query, opts)` 通过 `SearchOptions`（`CaseSensitive`、`Regex`、`WholeWord`）支持区分大小写、正则表达式和全词匹配，并在正则表达式无效时返回编译错误且不改变现有搜索状态；`SearchNext` 和 `SearchPrevious` 逐个跳转，`SearchStatus` 读取进度和计数，`EndSearch` 清除。
- 当 shell 输出 OSC 133 集成标记时，`Options.OnCommandMark` 会以结构化的 `CommandMark` 事件报告提示符开始（`A`）、输入开始（`B`）、输出开始（`C`）和命令结束（`D`），包含可用的命令文本和退出状态。
- `Terminal.CommandMarks` 返回当前回滚区和屏幕中的命令标记；`Terminal.PreviousCommandMark` 和 `Terminal.NextCommandMark`（以及 `Keybinds` / `Ref.Perform` 中的同名 `Action`）可在回滚区中跳转到上一个或下一个命令提示符。

## 快捷键与缩放

`Keybinds` 修改快捷键。默认 `mod+=` 和 `mod+-` 缩放，`mod+0` 复原。在 `View` 上设置 `OptionAsMeta: true` 可让 macOS 上的 Option 组合键发送 Meta/ESC 前缀序列，默认 `false` 保留输入组合/重音字符的文本行为。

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

`Ref.SetFontSize` 和 `Ref.Perform` 从应用自己的控件执行操作。`Ref.ScrollToTop`、`Ref.ScrollToBottom`、`Ref.ScrollLines` 和 `Ref.ScrollPages`（以及 `ScrollToTop`、`ScrollToBottom`、`ScrollPageUp`、`ScrollPageDown` 动作）用于在主屏幕上滚动视口。

如需以编程方式编码或发送命名按键（如 `"ctrl+shift+left"`、`"alt+b"` 或 `"enter"`），可调用 `terminal.EncodeKey(name, modes)` 并传入 `KeyModes`（或 `term.Modes().KeyModes()`），或直接调用 `term.EncodeKey(name)` / `term.SendKey(name)` 使用运行中终端的实时模式。

## 鼠标与菜单

- 请求鼠标的程序能收到点击和拖动；按住 Shift 仍可选择文字。`MouseReporting` 返回 false 时鼠标保留给选择。
- 右键打开复制、粘贴、全选和清除。`RightClickAction` 可以修改。
- 程序可以用 Kitty 协议显示图片；`Options.ImageLimit` 限制占用的内存。

## 链接与剪贴板

- Command 点击（Windows 和 Linux 上是 Control 点击）激活 OSC 8 超链接、识别到的 URL 和存在的本地文件路径，默认分别用 `Scope.OpenURL` 和 `Scope.OpenFile` 打开。在 `View` 上设置 `OnOpenLink` 可先拦截激活并收到 `Link`（包含 `URL`、解析后的绝对 `Path`，以及存在末尾 `:line[:col]` 后缀时的 1-based `Line` 和 `Column`）；返回 `true` 表示已处理或阻止打开，返回 `false` 或留空则回退到默认行为。在 `View` 上设置 `NoLinkHighlight: true` 可关闭悬停下划线，同时保持修饰键点击激活功能独立可用。
- 除非 `AllowClipboardRead` 和 `AllowClipboardWrite` 允许，程序不能读写剪贴板。
