---
title: 平台服务
description: 提醒框、剪贴板、链接与文件、菜单、应用生命周期、电池、方向和手势。
group: 平台功能
order: 62
---

## 提醒框与剪贴板

`cx.ShowAlert` 显示系统的提醒框或操作表，并以按下的操作的下标作答：

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "删除这个文件？",
	Message: "此操作无法撤销。",
	Actions: []core.AlertAction{
		{Label: "取消", Role: core.AlertCancel},
		{Label: "删除", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

读写剪贴板；读取是异步应答的：

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` 和 `ReadClipboardImage` 处理图片。
- 在桌面上，`WriteClipboardFiles` 像文件管理器一样复制文件：

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- 在 macOS 和 Windows 上，`ReadClipboardItems` 和 `WriteClipboardItems` 保存和恢复剪贴板上的所有格式；`ClipboardChangeCount` 检测新的复制。

## 打开链接与文件

`cx.OpenURL` 在浏览器或对应的应用中打开链接。`core.CheckURL` 检查 URL 是否可以打开：

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("没有应用能打开这个链接。")
		}
	})
}
```

- `cx.OpenFile` 用默认应用打开文件。
- `cx.Share` 显示文件或文字的分享面板：

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "来自 NSGo 的笔记",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` 接收其他应用分享给你的内容（[接收分享](building/integration.md#接收-ios-分享)）。
- 在桌面上，`desktop.RevealFile` 在访达或资源管理器中显示文件，`desktop.TrashFile` 把它移到废纸篓。
- `desktop.QuickLook` 在 macOS、Windows 和 GNOME 上预览文件：

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` 为选中的文字显示 macOS 词典：

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// 在菜单项或快捷键中：
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## 原生菜单图标

`desktop.MenuItem.Icon` 在应用菜单、程序坞菜单、托盘菜单和弹出菜单中显示图标。单色 SVG 跟随菜单的文字颜色。

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "文件",
	Items: []desktop.MenuItem{
		{Label: "打开文件夹…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "导出", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## 生命周期与设备

- `cx.Env().Lifecycle()` 说明应用处于活跃、非活跃还是后台。
- `cx.OnQuit` 在应用退出时保存工作，有 200 毫秒完成：

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` 可以取消或推迟退出，比如询问未保存的修改。注销时，以及 Windows 安装程序或卸载程序关闭应用时，`Forced()` 为 true，不能等待。
- `cx.OnKey` 绑定快捷键；`core.KeyOptions` 设置它在哪里生效。
- `cx.OnOpenFiles` 接收用应用打开的文档。
- `desktop.FrontmostApp` 说明哪个应用在最前面，用于桌面宠物和时间记录工具。
- `cx.Env().DeviceName()` 和 `DeviceModel()` 识别设备。
- `cx.Env().DisplayServer()` 在 Linux 上按 GDK 的显示返回 `"x11"` 或 `"wayland"`，其他平台为空。
- `cx.Env().ThermalState()` 和 `LowPowerMode()` 帮助应用减轻负载。

## 电池

`cx.Env().Battery()` 给出 0 到 1 的电量以及是否在充电；`cx.OnBatteryChange` 接收变化。

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// 提示连接充电器。
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## 保持屏幕常亮

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` 让屏幕保持常亮，直到你调用它返回的释放函数或 scope 结束。

## 界面方向

`cx.RequestOrientation(core.OrientationLandscape)` 请求横屏（比如全屏播放器），直到它的 scope 结束。在浏览器中，先在按下时用 `desktop.ToggleFullScreen(cx)` 进入全屏。

## 系统边缘手势

在屏幕边缘有控件的游戏，可以在控件活动时请系统推迟边缘手势：

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Android 悬浮窗

`mobile.OpenOverlay` 在 Android 上把视图显示在其他应用之上，比如悬浮的比分。它需要 `android.permissions` 中的 `SYSTEM_ALERT_WINDOW`，并由用户在系统设置中授权：

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
