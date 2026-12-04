---
title: 平台服务
description: 警告框、剪贴板、打开链接和文件、菜单图标、应用生命周期、电池、屏幕方向和系统手势。
group: 平台功能
order: 64
---

## 警告框与剪贴板

`cx.ShowAlert` 显示平台的警告框或操作表。`Actions` 按下标返回，角色会让平台用对应方式绘制取消和危险按钮。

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

`SetClipboard` 写入文本，`SetClipboardImage` 写入图片。`ReadClipboard`、`ReadClipboardImage` 和 `ReadClipboardFiles` 异步回答，`HasClipboardText` 和 `HasClipboardImage` 只读取剪贴板内容，不会触发粘贴提示。`core.FileFromURL` 把 `ReadClipboardFiles` 和 `View.OnFileDrop` 给出的 URL 打开为 `core.File`：`file:` URL，以及 Web 上的 `blob:` URL。

tvOS 没有公开的剪贴板接口。写入操作被忽略，读取结果为空，内容检查返回 false。

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

在 macOS、Windows 和 Linux 上，`WriteClipboardFiles` 像文件管理器的复制那样把文件放到剪贴板上，粘贴到 Finder、资源管理器或 Linux 文件管理器时会复制这些文件，`ReadClipboardFiles` 回答它们的 `file:` URL。它接受绝对路径，以及一个接收写入错误的可选回调；其他平台报告 `CodeUnavailable`。

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

在 macOS 和 Windows 上，`ReadClipboardItems` 获取剪贴板中可读取的字节表示快照，总计最多 48 MiB。每一项包含有序的 `ClipboardRepresentation`，其中 `Type` 是原生格式名，`Data` 是原始字节，也包括数据为空的仅存在格式。`ClipboardFormats` 只列出原生格式名，不复制其内容。用 `WriteClipboardItems` 恢复快照，可同时传入回调以接收写入错误。传入空切片会清空剪贴板。比较 `ClipboardChangeCount` 的返回值是否相等，可以检测新的复制操作，即使复制的文本相同。

macOS 保留项目边界和粘贴板类型名。Windows 使用单个项目，并保留基于字节的 Win32 格式（例如 `CF_HDROP`）与注册格式（例如 `Rich Text Format`），写入时合并格式各不相同的项目，并为零长度数据写入一个零字节。GDI 句柄、所有者显示格式和私有数字格式被省略。其他平台的读写回调收到 `CodeUnavailable`，计数回调收到 `-1`。

## 打开链接与文件

`cx.OpenURL` 用系统的浏览器或应用打开链接，`core.CheckURL` 说明它会拒绝什么：没有 scheme、超过 16 KiB、包含空格、Web 地址没有 host，以及 `javascript:`、`data:`、`blob:`、`file:`、`about:` 和 `asset:`。

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("没有应用能打开这个链接。")
		}
	})
}
```

`cx.OpenFile` 用系统关联的应用打开应用持有的文件，`cx.Share` 在 macOS、iOS、Android、Windows、Linux（通过桌面门户或文件管理器）与 Web（`navigator.share`）上显示系统分享面板，可以分享文件、文本或两者。`core.SharedFile` 是磁盘上的路径——在 Web 上或应用持有内存字节时也可以直接通过 `Data` 传入——以及另一个应用看到的名称和类型。在 Android 上，也可以在 `URI` 中传入应用已经持有的 `content://` URI，交给 `OpenFile` 或 `Share`；其他目标会拒绝此字段。在桌面上，`desktop.RevealFile` 在访达、资源管理器或文件管理器中选中显示一个文件或文件夹，`desktop.TrashFile` 把它移到废纸篓或回收站；它从不永久删除，卷没有废纸篓或废纸篓容不下该项目（例如比回收站还大的文件）时回答 `core.ErrNoTrash`，项目留在原处。

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "来自 NSGo 的笔记",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` 接收 [`android.share_types`](building/integration.md#接收-android-分享) 或 [`apple.share_types`](building/integration.md#接收-ios-分享) 声明的文本和文件。Android 分享可以启动应用；iOS 将批次保存在 App Group 中，等应用处于活动状态或用户下次正常打开。待处理的分享会等到第一个处理函数注册。iOS 在回调返回之前保留批次；跨进程退出时按至少一次语义交付。文本放在 `Text`，文件会复制到缓存，并带有 `Path`、`Name` 和 `MIME`。如需长期保留文件，请移到或复制到持久存储。

`desktop.LookUp` 为一段文本显示系统词典面板，如 macOS 上三指轻点所做，文本绘制在某个视图中的一个框上：通常是选区的文本和边界框，加上其 `Selectable` 视图的 `Ref`。`desktop.CanLookUp` 说明能否显示，即在 macOS 的窗口中；Windows、Linux 和 Web 没有这样的面板。测试中，在 `nsgotest.Environment` 设置了 `CanLookUp` 时，`nsgotest.App.LookUps` 列出显示过的面板。

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// 在菜单项或快捷键中：
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` 请求从指定序号开始预览文件，面板打开时再次调用会更新文件。`desktop.CanQuickLook` 在 macOS 和 Windows 的应用自有窗口中可用；Linux 需要会话中存在已运行或可激活的 GNOME Sushi D-Bus 服务。Windows 使用文件类型注册的预览处理程序，支持的格式由已安装的处理程序或预览器决定。返回 true 仅表示已向平台发出请求，不代表文件已经显示。

空格或 Escape 关闭面板。Windows 上可用方向键切换请求中的文件，X11 上能报告选择和所属窗口的 Sushi 版本也支持。Wayland 上目前打开无父窗口的预览，无法随所属窗口自动关闭或用方向键切换文件。KDE 专用预览器和 Web 暂不支持。

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## 原生菜单图标

`desktop.MenuItem.Icon` 可以在 macOS、Windows 和 Linux 的应用菜单、程序坞菜单、托盘菜单和右键弹出菜单的菜单项旁显示图标。`desktop.MenuIcon` 支持解析后的矢量图标（`SVG`，例如 `lucide.Folder()`）、已编码的图片字节（`Data`，PNG、JPEG、GIF、WebP 或 SVG）或本地、资源和像素 `core.ImageSource`（`Source`）。设置 `Template` 后，单色图标会随菜单文字颜色自动着色以适配浅色与深色外观（macOS 下同时适配高亮状态）；仅使用 `currentColor` 的 `SVG` 图标默认按模板着色。

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "文件",
	Items: []desktop.MenuItem{
		{Label: "打开文件夹…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "导出", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

图标从本地来源同步加载；远程 URL 或无效图片会使菜单项不显示图标。菜单文字、快捷键以及复选和单选标记保留原生行为。

在测试中，`nsgotest.MenuItem.Icon` 会在 `app.Menu`、`app.DockMenu` 和 `app.PopupMenu` 中记录每个菜单项的图标。

## 生命周期与设备

`cx.Env().Lifecycle()` 说明应用处于前台、非活动还是后台：在桌面上是 `cx` 所在窗口的状态，所以一个窗口最小化时其内容可以暂停，而其他窗口照常显示；在应用自身的作用域里则是所有窗口合起来的状态。`desktop.Minimized(cx)` 说明该窗口是否最小化，`desktop.FrontmostApp(cx)` 说明桌面上最前面的是哪个应用（包括应用自身）以及它的窗口是否全屏，桌面宠物或计时工具可以据此跟随用户正在用的应用；`desktop.CanReadFrontmostApp(cx)` 说明能否读到它，在 macOS、Windows、X11 和支持的 Wayland 合成器上可以。`cx.OnQuit` 在应用退出时做清理，无论以何种方式退出，最多有 200 毫秒完成工作。`desktop.OnQuitRequest` 可以取消或推迟桌面菜单的退出操作或 `desktop.RequestQuit(cx)` 发出的请求。在 macOS、Windows 和 Linux 上，如果关闭窗口会结束应用，`OnClosing` 通过后也会询问 `OnQuitRequest`。系统报告注销、重新启动或关机时，`q.Forced()` 为真，应用会执行 `OnQuit` 后退出。询问用户前先检查 `Forced()`。`cx.SetAppearance` 强制浅色或深色，`cx.SetLocale` 选择语言，`cx.OnKey` 绑定键盘快捷键，它的所有者显示的内容被隐藏或被对话框盖住时不生效，除非用 `core.KeyOptions{OverModals: true}` 保留；它先于应用菜单拿到按键，除非用 `YieldsToMenu` 把按键让给当前焦点下接收相同快捷键的已启用菜单项（文本框或网页视图获得焦点时，`MenuNotEditing` 菜单项把按键留给该绑定，也不让后面相同快捷键的菜单项接收；此时 Linux 的菜单不接收未按 Control、Alt 或徽标键的按键，因此绑定会保留这类按键）；它只在 `cx` 所在的窗口里生效，除非用 `AllSurfaces` 把它绑定到应用的每个窗口和面板，包括之后打开的，作为全应用的快捷键，绑定它的窗口里所有者显示的内容被隐藏时，它在所有窗口都不生效；获得焦点的控件自己要用的键也留给控件，按钮的 Return 和 Space，滑块、标签栏和单选组的方向键，除非用 `core.KeyAlways` 或 `core.KeyNotEditing` 绑定；`cx.OnOpenFiles` 接收 macOS、Windows、Linux 和 iOS 打开的文档。iOS 把普通文件导入应用自有的临时目录；要保留，请移到 `cx.DataDir()`。 在 macOS 上，提供应用菜单的窗口关闭后，会恢复最近仍打开的窗口菜单；没有其他菜单时恢复默认菜单。

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

Wayland 的前台应用跟踪需要合成器提供第 2 版或以上的 wlr foreign-toplevel 协议；其他合成器的 `CanReadFrontmostApp` 为假。ID 为 Wayland 应用 ID，名称优先取桌面项，PID 为 0。打包的 Windows 应用使用 AUMID，不再显示框架宿主的路径。macOS 按 AppKit 的全屏呈现状态判断，不从窗口尺寸推断。

`cx.Env().DeviceName()` 是用户给设备起的名字，`cx.Env().DeviceModel()` 是它的硬件型号，例如 `Mac15,7`、`iPhone15,2` 或 `Google Pixel 8`，应用可以据此区分两台配对的设备。macOS、Android、Windows 和 Linux 两者都提供；iOS 提供型号，名字只提供给拥有 Apple 用户自定义设备名权限（user-assigned device name entitlement）的应用；Web 两者都不提供。测试可用 `nsgotest.Environment` 设置它们。

`cx.Env().ThermalState()` 在 Apple 平台和 Android API 29 及以上报告 `core.ThermalNominal`、`ThermalFair`、`ThermalSerious` 或 `ThermalCritical`。`cx.Env().LowPowerMode()` 在 Apple 平台、Android、Windows 和运行 power-profiles-daemon 的 Linux 会话中报告 `core.LowPowerOn` 或 `LowPowerOff`。系统不提供值时，分别返回 `ThermalUnknown` 和 `LowPowerUnknown`。两者各自响应变化，应用可以在运行时调整负载。测试可以通过 `nsgotest.Environment` 或 `app.SetEnvironment` 设置 `core.Environment` 的 `ThermalState` 和 `LowPowerMode`。

## 电池

`cx.Env().Battery()` 读取设备的电量（0 到 1，平台不报告电量时为 `-1`）和充电状态：`core.BatteryUnplugged`、`BatteryCharging` 或 `BatteryFull`，不支持的目标报告 `BatteryUnknown`。读取它的视图会跟踪每次变化，`cx.OnBatteryChange(func(b core.Battery) { … })` 可以在没有视图时监听变化。macOS、iOS、watchOS、Windows、Linux 和 Android 报告电池状态，Web 在浏览器提供 `navigator.getBattery` 时报告；tvOS、HarmonyOS 和小程序报告未知。测试中通过 `core.Environment` 的 `Battery` 字段设置。

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// 提示连接充电器。
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## 保持屏幕常亮

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` 会让屏幕保持常亮，直到调用返回的释放函数或当前作用域被销毁。在 Android 上，应用可见时保持常亮。在 Web 上，它需要支持 Screen Wake Lock 的安全上下文，页面恢复可见时会重新请求锁。Safari 首次授予锁前可能需要点击或按键。这两个平台上的仅系统保活请求均无效。

## 界面方向

在全屏播放器的作用域内调用 `cx.RequestOrientation(core.OrientationLandscape)`，可请求 iOS、Android、HarmonyOS 或浏览器将界面切换到横屏。仍存活的作用域中，最新的请求生效。作用域结束后，恢复上一个请求，或者回到应用原有的方向策略。

在 iOS 16 及更新版本上，请求可立即旋转界面。在较早的 iOS 版本上，请求限制下次系统旋转可选的方向。已显示的模态视图的 `IOS.SupportedOrientations` 优先。Android 和 HarmonyOS 无法表达某些横竖屏的组合，此时会固定到其中一个方向，优先保留当前方向。在大屏幕或多窗口模式下，Android 可能忽略方向请求。

在 Web 应用中，从打开播放器作用域的按压回调调用 `desktop.ToggleFullScreen(cx)`。浏览器在这次按压后进入全屏，NSGo 随后应用播放器的方向请求。离开全屏会释放方向锁。浏览器控制台会报告不支持和被拒绝的操作。

`nsgotest.App.Orientation` 记录最新请求的方向集合，零表示使用应用原有的方向策略。

## Android 上的悬浮窗

`mobile.OpenOverlay` 在 Android 上把应用的一个视图显示在其他应用之上：它是一棵独立的树，与应用共享信号，显示期间由前台服务让应用保持运行。应用要在 `android.permissions` 中列出 `SYSTEM_ALERT_WINDOW`，并由用户在系统设置中授权，`mobile.RequestOverlayPermission` 会打开这个设置；没有授权时悬浮窗立即结束，`OnEnd` 会得知原因。它接收触摸，但按键和窗口以外的触摸仍交给前台应用，除非设为 `Focusable` 或 `Passive`；在内容里用 `desktop.SetWindowFrame` 移动它。其他平台不会打开悬浮窗。

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## 下一步

- [通知](notifications.md)：权限、图标角标和点按。
- [表单](forms.md)：文本框和键盘。
- [嵌入](embedding.md)：宿主应用提供给嵌入应用的服务。
- [构建与发布](building/index.md)：应用包需要的权限和文件。
