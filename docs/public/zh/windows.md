---
title: 窗口与面板
description: 调整桌面窗口的大小、位置和层级，打开面板和托盘图标，绑定全局快捷键，读取指针、显示器和全屏状态。
group: 平台功能
order: 65
---

## 大小与位置

`desktop.SetWindowConstraints` 限制内容尺寸，并控制调整大小、最小化和最大化；打开窗口时可设置 `WindowOptions.Constraints`，主窗口可用 `nsgo.WindowConstraints`。Linux 在 X11 下支持非固定的最大尺寸，并在 X11 和 Wayland 下从 GTK 原生标题栏移除被禁止的最小化、最大化按钮。Wayland 目前只有固定尺寸能限制上界。

macOS、Windows 和 Linux 上调整桌面窗口大小时，绘制前最多等待 16 毫秒的新布局。让响应式计算和事件处理保持轻快，布局才能赶上这个期限；耗时的 I/O 放到 goroutine 中，再通过 `cx.Post` 交回结果。应用繁忙时窗口仍可调整大小，赶上后再显示新布局。

当 `WindowFrame.Move` 为 true 时，`desktop.SetWindowFrame` 用 `X` 和 `Y` 移动窗口，坐标以主显示器左上角为原点，单位是点。未指定的宽高保持不变。用 `desktop.CanPlaceWindows` 检查能否移动窗口：macOS、Windows 和 Linux 的 X11 支持，普通 Wayland 顶层窗口则由合成器定位。`desktop.Frame` 跟随这些桌面平台的实际窗口位置。

在 macOS 和 Windows 上，`WindowFrame{Animated: true}` 让可见面板平滑过渡到新位置和尺寸，也适用于停靠面板的尺寸变化。面板隐藏或启用减少动态效果时直接应用新尺寸和位置。macOS 的普通窗口仍使用 AppKit 动画。

`desktop.SetWindowLevel` 让窗口浮在其他窗口之上；`desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` 或 `WindowOptions.Workspaces` 让它出现在每个工作区，桌宠、HUD、计时器都是这样：macOS 上出现在每个空间（Space）和其他应用的全屏空间之上，不参与 Cmd-` 切换；Linux 上出现在 X11 窗口管理器的每个虚拟桌面。Windows 和 Wayland 上它留在打开时所在的那个。`desktop.CanSetWindowWorkspaces` 说明它是否生效：macOS 上以及支持 `_NET_WM_DESKTOP` 的 X11 窗口管理器下为 true。主窗口在自己的内容里调用 `desktop.SetWindowWorkspaces` 即可出现在每个工作区。测试中 `nsgotest.App.Window` 列出这些请求，`nsgotest.Environment` 可以设置 `CanSetWindowWorkspaces`。

将 `desktop.WindowOptions.Parent` 设为同一应用中打开的窗口，父窗口关闭时子窗口也会关闭。在桌面平台上，子窗口位于父窗口上方，并随父窗口隐藏或最小化；主动隐藏的子窗口不会随父窗口恢复而重新显示。在 macOS 上，未设置 `Frame` 时子窗口还会在父窗口上居中打开，并随父窗口进入全屏。

`WindowOptions.NoShadow` 和 `desktop.SetWindowShadow(cx, false)` 也会去掉 Windows 上隐藏标题栏、自绘窗口外观的窗口的阴影；使用系统标题栏的窗口保留其边框和阴影。Linux 上由窗口管理器装饰的窗口同样保留，`NoShadow` 只清除 GTK 自身装饰的阴影。

## 标题栏

窗口的默认标题栏 `desktop.TitleBarDefault` 与应用融为一体：它采用内容顶部的不透明颜色，即根视图的背景，或第一个铺满窗口顶边且有不透明背景的视图的背景，标题和按钮也换成在这个颜色上清晰可读的样式。macOS 上标题栏变为透明，窗口背景取这个颜色，内容仍排在标题栏下方；Windows 11 用这个颜色绘制标题栏，Windows 10 选用与之最接近的浅色或深色标题栏；Linux 用它绘制 GTK 的标题栏。标题、拖动、双击缩放、Windows 11 的贴靠布局和菜单都保持系统的行为，内容或外观变化时颜色随之更新。内容顶部没有不透明颜色或窗口使用材质时，保留系统标题栏。`desktop.SetTitleBar(cx, desktop.TitleBarSystem, 0)` 无论内容如何都保留系统的不透明标题栏。测试中 `nsgotest.App.WindowBackground` 是标题栏采用的颜色。

使用 `desktop.TitleBarHidden` 时，Windows 和 Linux 会在单独按下并松开 Alt 或按下 F10 时弹出应用菜单。Alt 加顶层标签的第一个字母或数字会打开该子菜单或选择该命令，也支持非拉丁文字。应用绑定仍优先接收自己的按键；Shift+F10 仍用于上下文菜单，其他 Alt 组合键留给系统。Escape 关闭弹出菜单并恢复键盘焦点。

## 指针穿透的窗口

`desktop.SetWindowPointerEvents` 让指针穿过窗口，落到它下面任何应用的窗口上：`WindowPointerNone` 处处穿过，像抬头显示那样；`WindowPointerPainted` 只在没有视图绘制内容、也没有视图接收指针的地方穿过，像桌面宠物周围那样，宠物本身仍接收按下、拖动和右键；系统绘制的标题栏算作什么都没绘制。`WindowOptions.PointerEvents` 和 `PanelOptions.PointerEvents` 让窗口一打开就这样。`Desktop.WindowDrag` 区域位于可按祖先内部时仍能拖动窗口；区域内部更近的可按或编辑控件保留自己的输入，不会拖动窗口。完全不接收指针的窗口收不到任何按下，所以应用要从快捷键、托盘图标或另一个窗口把指针交还给它。受 `Access` 约束的代码需要 `core.AccessOverlay`。

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

在 macOS 和 Windows 上，绘制区域接收指针的窗口可为图片设置 `Image.HitTestAlpha`，取值大于 0 且不超过 1。例如，0.5 表示图片像素的不透明度至少为一半时才接收指针。这个阈值也适用于图片的 `OnPress`，而视图的背景或边框仍算作绘制区域。设为 0 时使用整个图片视图，Linux 上的图片也按整个视图判断。

在 macOS 上，绘制区域接收指针的窗口可以用 `Video.HitTestAlpha`为视频帧设置同样的阈值。此功能适用于关闭 `Controls` 且视频轨道没有变换的视频，例如用于桌面宠物的带 alpha 的 HEVC。阈值为 0、没有可用帧或使用其他桌面平台时，按整个视频视图判断。

## 面板

`desktop.OpenPanel` 打开一个面板，供这样的快捷键或托盘图标显示：浮在其他窗口之上的无边框窗口。与 `desktop.OpenWindow`、`desktop.NewTray`、`mobile.OpenOverlay`、`audio.NewPlayer`、`audio.LoadSound` 和 `core.NewHolder` 一样，它直接归你显式传入的 `cx` 所有，而不被当前运行中的回调所有者覆盖，因此在按钮的 `OnPress` 里传入应用作用域即可让打开的窗口、面板或播放器在按钮作用域销毁后继续存活；`Effect`、`Cleanup`、`AfterFunc`、`OnKey` 等响应式原语则归当前运行中的所有者，需要切换时用 `cx.Run`。弹出卡片画在带 `Transparent` 的面板上，面板自己不画背景、边框和阴影，只显示卡片的圆角和 `BoxShadow`，阴影要在面板内留出空间；`FitContent` 让面板在首次显示前、以及内容变化时取内容的大小，最大到 `Width` 和 `Height`。`desktop.Transparent` 说明面板此刻是否不绘制任何自身内容，对透明窗口也一样；`desktop.CanMakeWindowsTransparent` 只说明窗口能否透明。为 false 时，例如没有合成器的 Linux，要给内容加上背景。

在 macOS 上，未设置 `Transparent` 的面板在宽或高小于 24 点时使用直角，恢复到正常尺寸后重新使用圆角。

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

在 macOS 上，透明面板或透明窗口里的视图，若其背景模糊指定了材质（`View.IOS.BackdropMaterial` 不是 `core.BackdropUltraThin`），会在视图的圆角内磨砂显示其背后的桌面和其他窗口，就像录屏控制条或启动器卡片那样；圆角之外什么也不显示。这种材质即使盖在同一窗口里应用自己绘制的内容上，也会显示桌面，所以叠在应用自己内容上的视图应只按半径模糊，它仍会模糊那些内容。材质的四个圆角都取左上角的半径。只按半径的模糊，以及 Windows 和 Linux，只模糊应用自己在视图背后绘制的内容。

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 320, Height: 64, Transparent: true}, func(cx *core.Scope) core.Node {
	return core.View{
		Style: core.Style{CornerRadius: 16, BackdropFilters: []core.Filter{core.Blur(30)}},
		IOS:   core.IOSViewProps{BackdropMaterial: core.BackdropThin},
	}
})
```

`PanelOptions.Dock` 让面板在 `Show`、`Focus`、`Toggle` 和内容尺寸变化时，始终居中贴在显示器可用区域的一侧。`Edge` 取 `core.PlaceTop`、`PlaceBottom`、`PlaceLeft` 或 `PlaceRight`，`Display` 是 `Env.Displays` 的 ID（空字符串表示主显示器），`Margin` 是离该边缘的点数。停靠面板不能调用 `ShowAt` 或 `MoveTo`；`SetWindowFrame` 只改变其尺寸。托盘图标显示它时仍保持停靠位置。

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` 单独报告停靠能力。macOS、Windows 和 X11 支持它；Wayland 需要可选运行库 `libgtk4-layer-shell.so.0`，以及实现 `zwlr_layer_shell_v1` 的合成器。NSGo 在 GTK 之前加载该库；若嵌入宿主已加载 Wayland，就必须在启动宿主前预加载 gtk4-layer-shell。缺少库、协议或指定显示器时，面板保持隐藏并调用 `OnPlacementError`。Wayland 停靠面板位于 top 层，不占用工作区：`NoActivate` 让键盘继续归当前窗口，否则面板独占键盘焦点，直到隐藏。普通 Wayland 窗口仍由合成器按原有方式放置。

## 托盘图标

在 macOS、Windows 和 Linux 上，`desktop.NewTray` 可通过 `TrayOptions.View` 绘制实时图标。Windows 将视图的透明绘制结果缩放到通知区域的图标大小，Linux 按 KDE Plasma、GNOME 的 AppIndicator 扩展等 StatusNotifierItem 宿主使用的图标尺寸绘制；两者都在视图变化或图片加载完成后更新。用 `TrayOptions.OnClick`、`Panel` 和 `Menu` 处理图标的操作。

菜单栏放不下的图标，比如被 MacBook 刘海挡住或被挤出拥挤菜单栏的图标，macOS 会直接隐藏而不通知应用。`tray.Visible()` 说明用户能否看到这个图标，并且会被追踪，读取它的视图或 `Effect` 会随之更新：把图标当作唯一指示的应用，比如在图标上显示录制时长的录屏工具，可以在它为 false 时显示自己的控件。macOS 上它跟随状态项的窗口，所以菜单栏本身看不见时，比如另一个应用全屏、或设为自动隐藏的菜单栏收起时，它同样为 false；在这时显示控件的应用可以稍等片刻再显示。Linux 上没有 StatusNotifierWatcher 接收图标时为 `false`，比如未装 AppIndicator 扩展的 GNOME；Windows 上外壳还没有通知区域、即 Explorer 启动之前为 `false`。除此之外 Windows 和 Linux 报告 `true`，因为它们不会告知被溢出区或托盘宿主隐藏的图标。图标移除后为 `false`。

```go
tray := desktop.NewTray(app, desktop.TrayOptions{Title: "0:42"})
controls := desktop.OpenPanel(app, desktop.PanelOptions{Width: 160, Height: 44, NoActivate: true}, recordingControls)
app.Effect(func() {
	if tray.Visible() {
		controls.Hide()
	} else {
		controls.Show()
	}
})
```

## 全局快捷键

`desktop.RegisterHotKey` 绑定全局快捷键，无论哪个应用在前台都生效，支持 macOS、Linux，以及用 `nsgo.Run(App)` 运行的 Windows 应用。它返回的句柄的 `State` 说明系统是否接受了它：系统答复前是 `HotKeyPending`，之后是 `HotKeyRegistered`；组合键已被其他注册占用时是 `HotKeyTaken`；按键或平台不支持全局快捷键时是 `HotKeyUnsupported`。快捷键录制器据此可以请用户换一个组合。在 macOS 上，只有应用自己已注册、或其他应用以独占方式注册的组合键才算被占用。在 Wayland 上由合成器请用户绑定快捷键，用户绑定后才是已注册；用户或合成器没有绑定的是已占用。测试中用 `nsgotest.HotKeyTaken` 和 `nsgotest.HotKeyUnsupported` 让组合键这样答复。

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Alt+Space 已被其他应用使用"
	}
	return ""
}}
```

## 指针与空闲时间

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` 在 macOS、Windows 和 X11 上可以读取应用窗口外的指针位置，每次调用读取一次。位置与 `desktop.Monitors(cx)` 和 `Window.ShowAt` 使用同一屏幕坐标系。在 Wayland 等不支持的目标上，或作用域缺少 `core.AccessCursorPoint` 权限时，`available` 为 false。

`desktop.IdleTime(cx, func(idle time.Duration, available bool) { ... })` 读取用户在任意应用中最后一次按键、移动或点击指针距今多久，应用据此判断用户是否在电脑前，而不只是自己是否在使用中（`Lifecycle`）：例如聊天客户端在用户在场时显示横幅，用户离开后改为推送到手机。`desktop.WatchIdle(cx, 5*time.Minute, func(idle bool) { ... })` 以较粗的定时器采样，在用户空闲达到该时长时回调一次，回来时再回调一次，并返回它的 `stop`。两者支持 macOS、Windows，以及 GNOME、带 XScreenSaver 扩展的 X11 和 KDE Plasma 下的 Linux。在其他 Wayland 合成器、手机、Web 和小程序上，或作用域缺少 `core.AccessIdleTime` 权限时，`desktop.CanReadIdleTime(cx)` 和 `available` 都为 false。测试中 `app.SetIdleTime(d)` 让用户的最后一次输入发生在 `d` 之前，空闲时间随 `app.Advance` 推进时钟而增长。

## 全屏

在 macOS、Windows 和 Linux 上，`desktop.SetFullScreen(cx, true, displayID)` 会铺满 `cx.Env().Displays()` 中指定的显示器。不传 ID 时使用窗口所在的显示器。未知 ID 不改变窗口。重复同一请求没有影响。`desktop.SetFullScreen(cx, false)` 退出全屏并恢复之前的窗口位置和大小。在 Web 上请从点击处理函数进入全屏，由浏览器选择显示器，`cx.Env().FullScreen()` 跟踪进入和退出，包括按 Esc 退出。

## 显示器

`cx.Env().Display()` 返回窗口当前所在的 `core.DisplayInfo`，窗口移到另一台显示器时会更新绑定。`cx.Env().Displays()` 列出平台报告的显示器。`RefreshRate` 和 `MaxRefreshRate` 的单位为 Hz，无法获取时为零。iOS 提供面板最高刷新率。HarmonyOS 提供窗口所在的显示器、当前刷新率和支持的最高刷新率。Web 提供当前屏幕，并用 `RefreshRateEstimated` 标记通过帧回调测得的估算值。测试中可通过 `nsgotest.Environment` 设置 `Displays` 和 `DisplayID`。
