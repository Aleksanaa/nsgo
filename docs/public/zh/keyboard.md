---
title: 键盘与指针
description: 键盘快捷键及其录制、轮询按键、鼠标按键和指针锁定。
group: 平台功能
order: 66
---

## 快捷键

应用菜单中的编辑角色会先交给获得焦点的编辑器，再考虑 `OnSelect` 回退。在 macOS 上，撤销和重做按该编辑器的历史启用，剪切按其选区启用，应用处于非活动状态时也如此；没有编辑器时，回退保持启用。

在 iOS 上，可以通过 `cx.OnKeyWith` 的 `core.KeyOptions.Title` 函数为快捷键提供标题。绑定生效时，快捷键会出现在系统的键盘菜单里。`Group` 为 iPadOS 26 及以上版本的菜单组命名。这两个函数可以读取应用的语言目录，让标题随语言切换。测试可以用 `app.KeyCommands()` 查看当前列表。

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

快捷键录制控件让用户自己选这样的按键。`Focusable` 视图的 `OnKeyDown` 在它有焦点时、应用的绑定之前，收到每个按下的键和当时按住的修饰键，单独按下的修饰键也算；返回 `true` 让这个键不再交给绑定，所以录制 Command+S 时不会触发保存。`KeyEvent.Shortcut` 把按键写成 `OnKey` 和 `RegisterHotKey` 接受的形式，每个修饰键用自己的名字（"ctrl+shift+k"、"alt+space"，Command+Shift+K 是 "shift+meta+k"），单独的修饰键为 ""。它的 `OnKeyUp` 收到这些键各自抬起，即使 `OnKeyDown` 已消费该键或焦点已经移走，同时带着仍按住的修饰键。两者在 macOS、Windows、Linux、Web（浏览器不交给页面的快捷键仍归浏览器）、Apple TV 和 `nsgotest` 中可用；Android 异步向有焦点的视图报告硬件键盘事件，`OnKeyDown` 的返回值无法消费按键。iPhone 和 iPad 支持轮询硬件按键。应用自己注册的全局快捷键会先于视图拿到按键，所以录制期间要先注销它。

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## 按键与鼠标按键

游戏或画布则轮询按键。`core.KeysDown(cx)` 列出窗口上按住的键，`core.KeyHeld(cx, "left")` 判断某个键是否按住：二者都是被追踪的读取，`RequestAnimationFrame` 循环也能读取。第一次读取后，平台从此报告每个键，所以读取前已经按住的键要再按一次才会知道；在文本框或网页视图中、或输入法组字时按下的键永远不算按住，窗口失去焦点时仍按住的键会在那时抬起。它们在 `OnKeyUp` 可用的地方都可用，在接了硬件键盘的 iPhone 和 iPad 上也可用。

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

如果操作绑定到物理键位，读取 `KeyEvent.Code`、`core.KeyCodesDown(cx)` 或 `core.KeyCodeHeld(cx, "KeyW")`。键位采用 `KeyboardEvent.code` 命名。在 AZERTY 布局下，QWERTY 键盘 W 所在位置的 `Code` 为 `"KeyW"`，`Key` 为 `"z"`。`core.KeyCodeLabel(cx, "KeyW")` 返回当前布局的显示标签，可用于按键提示。在 iOS、Android、HarmonyOS 和不支持布局映射的浏览器上，它使用该键位最近一次报告的按键名称，在收到事件之前返回空字符串。HarmonyOS 的键位和按键名称都取自 InputKit 的 `KeyCode`，因为 ArkUI 不报告扫描码，所以在非 QWERTY 布局下按键名称暂时不会跟随布局变化。

对于鼠标按键，`View.OnMouseDown` 和 `View.OnMouseUp` 在 macOS、Windows、Linux、Web 和 `nsgotest` 上为五个按键（`core.MouseButtonLeft`、`core.MouseButtonRight`、`core.MouseButtonMiddle`、`core.MouseButtonBack`、`core.MouseButtonForward`）报告 `core.MouseButtonEvent`，且不会把视图变成键盘焦点停靠点。`core.MouseButtonsDown(cx)` 和 `core.MouseButtonHeld(cx, core.MouseButtonRight)` 是对窗口上当前按住的鼠标按键的被追踪读取，窗口失焦时会自动清空。

## 指针锁定

游戏镜头或需要越过屏幕边缘继续拖动时，可在持有该 ref 的视图被按下时调用 `ref.LockPointer()`。锁定期间指针停在原处并隐藏，视图通过 `OnPointerDelta(dx, dy)` 收到相对位移，正值表示向右和向下。

调用返回的函数可以解锁。`ref.PointerLocked()` 报告当前状态，读取它的计算会随状态更新。按 Escape、窗口失去焦点、平台拒绝请求，或者隐藏或移除视图时，`OnPointerUnlock` 会运行一次。应用调用返回的函数时不会运行它。用 `cx.Env().CanLockPointer()` 查看当前窗口是否支持。Web 需要点击等用户操作。Linux 的 Wayland 会话需要合成器支持指针约束和相对位移。
