---
title: 键盘与指针
description: 键盘快捷键、快捷键录制、轮询按键、鼠标按键和指针锁定。
group: 平台功能
order: 64
---

## 快捷键

`cx.OnKey` 在所属内容显示时绑定快捷键。多键序列也可以：

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` 在 Apple 平台上是 Command，其他平台是 Control。
- `cx.OnKeyWith` 接受选项，比如 `Title` 会把快捷键列入 iPad 的键盘菜单。
- `cx.KeyLabel` 按平台的方式写出快捷键，比如 `⌘K` 或 `Ctrl+K`。
- 应用菜单中的编辑项作用于聚焦的文本框。

## 录制快捷键

`Focusable` 视图的 `OnKeyDown` 最先收到每个按键；返回 `true` 就不会交给应用的快捷键。`KeyEvent.Shortcut()` 按 `OnKey` 接受的格式写出按键：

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

游戏改为轮询按键：在帧循环中用 `core.KeyHeld(cx, "left")` 和 `core.KeysDown(cx)` 读取按住的键：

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

- `core.KeyCodeHeld(cx, "KeyW")` 读取物理位置，与键盘布局无关；`core.KeyCodeLabel` 给出它在用户键盘上的标签。
- `View.OnMouseDown` 和 `OnMouseUp` 在桌面和 Web 上报告每个鼠标按键；`core.MouseButtonHeld` 轮询它们。

## 指针锁定

做游戏视角时，在按下时调用 `ref.LockPointer()`。指针会隐藏并停住，`OnPointerDelta(dx, dy)` 报告移动。调用返回的函数释放锁定；按 Esc 也会释放并调用 `OnPointerUnlock`。`cx.Env().CanLockPointer()` 说明是否支持。
