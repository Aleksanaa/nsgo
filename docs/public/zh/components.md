---
title: 组件与状态
description: 元素、组件、signal 与样式。
group: 核心概念
order: 50
---

## 元素

屏幕是一棵元素树，元素是 Go 结构体值。`core` 提供基本元素：`View`、`Text`、`Image`、`Scroll`、`Input` 等。`ui` 提供应用使用的控件，例如 `Button`、`Select`、`DatePicker` 和 `EmojiPicker`，外观跟随主题。（`base` 提供同一批控件的无外观形式，供[组件作者](authoring/index.md)使用。）

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

`core.WebView` 显示网页内容；空的 `WebSource` 会加载 `about:blank`，并报告通常的加载和导航事件。让 `SourceFunc` 返回空来源，或调用 `Ref.Load(core.WebSource{})`，即可清空之前的页面。若页面自身脚本之前的注入脚本跟随 signal，请设置 `InjectedJavaScriptBeforeContentFunc`：脚本变化时，web view 会带着新脚本重新加载它的来源，替换当前显示的页面，即使那是用户或 `Ref.Load` 导航到的页面。设置 `UserAgentSuffix`（TSX 中为 `userAgentSuffix`）可在平台自己的 user agent 之后（设置了 `UserAgent` 时则在它之后）追加一段标识，例如 `Version/26.0 Safari/605.1.15`；在 macOS 和 iOS 上，追加到平台自己的 user agent 只在 web view 首次创建时生效，Web 保持各自的 user agent。给它绑定一个 `core.Ref` 即可调用 `Reload`、`GoBack` 和 `GoForward`。在原生目标上，这些命令让应用自己的 HTML 和 data 来源继续不受 `core.AccessWebSchemes` 限制；页面自己发起的新导航仍遵循访问策略。

在 tvOS 和小程序上，`cx.Env().HasWebView()` 为 false。挂载 `WebView` 会通过 `OnError` 报告 `*core.WebError`（在小程序中同时包装 `errors.ErrUnsupported`，因为 `<web-view>` 只能占满独立页面，且 `Ref.Evaluate` 也会返回 `errors.ErrUnsupported`），不会加载宿主 WebView；请为这些目标提供应用自己的内容。在小程序中，`core.Native` 和 `core.Shader` 也会通过 `OnError` 报告 `errors.ErrUnsupported`，`core.CompileShader` 和 `core.CompileWGSL` 同样返回 `errors.ErrUnsupported`。

在 macOS、iOS、Windows、Linux 和 HarmonyOS 上，`OnNavigationStateChange` 还会报告同一文档内的 URL、历史记录和标题变化。

将 `WebView.Media` 设为 `core.WebMicrophone`、`core.WebCamera` 或两者，允许页面通过 `getUserMedia` 请求相应设备。在 `apple.info` 中声明用途说明，在 `android.permissions` 中声明 `RECORD_AUDIO` 或 `CAMERA`，在 `harmonyos.permissions` 中声明 `microphone` 或 `camera`；系统仍会征求用户同意。在 Android 和 HarmonyOS 上，若系统权限提示显示期间应用移除了请求中的某个设备、页面离开或视图关闭，等待中的请求会被拒绝。变化后的页面需要重新请求访问。

将 `WebView.Subresources` 设为 `core.WebSubresources`，页面只能加载它允许的子资源，适合显示应用未编写的 HTML：`&core.WebSubresources{Schemes: []string{"data"}}` 让页面无法加载任何远程脚本、样式表、图片、字体、媒体、`fetch`、WebSocket 或框架，`data:` 图片仍然显示；`Hosts` 按 `Access.WebHosts` 的写法给出允许的 http、https、ws 和 wss 主机。顶层页面不受其约束。它在视图创建时读取，在 macOS 和 iOS（WebKit 内容规则）、Linux（WebKitGTK 内容过滤器）、Windows 和 Android 上生效，其中 Windows 和 Android 总会加载 `data:` 与 `blob:` URL，Android 还会放行 WebSocket。在 Web 上，它通过 Content-Security-Policy 约束 HTML 来源，URL 来源则报告错误且不加载任何内容；HarmonyOS 上设置了它的视图同样不加载。[子资源](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/native-views.md#subresources)

在 Windows、Linux 和 HarmonyOS 上，`WebView.Muted` 和 `MutedFunc`（TSX 中为 `muted`）会将整个网页静音，包括 Web Audio 和内嵌框架。macOS 12 和 iOS 15 或更新版本会在静音期间暂停媒体播放。其他宿主保持原有播放行为。设置立即应用到当前页面，并在导航后继续生效。

在 TSX 中，`injectedJavaScriptBeforeContentLoaded` 变化时，同一个 web view 会像 `InjectedJavaScriptBeforeContentFunc` 那样带着新脚本重新加载来源；`injectedJavaScript` 变化时，则会像 `userAgent`、`userAgentSuffix` 或 `mobile` 变化时一样，换成一个新的 web view，重新加载来源。在 HarmonyOS 上，修改任一种注入脚本都会换成新的 web view，并重新开始记录原生浏览历史。在 Windows 和 HarmonyOS 上，每段注入脚本都在主框架的一个代码块里运行，所以其顶层的 `let`、`const` 和 `class` 声明只在脚本内部可见；页面需要看到的全局变量请赋值给 `window`。

设置 `Mobile`（TSX 中为 `mobile`）后，Windows、macOS 和 Linux 上的页面按手机所见的样子显示，适合 YouTube Shorts 这类只在手机上用上下滑动切换视频的网站：页面得到手机的 user agent（设置了 `UserAgent` 时以它为准）和没有悬停的触摸屏，鼠标拖动、以及在不可滚动处的滚轮或触控板滚动，都会作为手指滑动送达页面。Windows 像 Chrome 的设备模式那样模拟手机。macOS 和 Linux 用脚本实现，因此页面的样式表仍看到鼠标，触摸事件也不是可信事件，页面可能忽略它们。iOS、Android、HarmonyOS、Web 和小程序按原样显示页面。

在 macOS、iOS、Windows 和 Linux 上，`OnOpenWindow` 接收网页的新窗口请求（在 Web 上也接收受限 HTML 页面的新窗口请求）。WebView 不会弹出窗口。应用可根据请求的 `URL` 和 `UserInitiated` 决定通过 `Ref.Load` 在同一视图导航、在其他位置打开 URL，或者忽略请求。受限 WebView 会通过 `OnError` 报告被拒绝的请求，并在 Web 上对初始来源、`Ref.Load`、`HTML` 和 `data:text/html` 页面强制执行 `webview` 主机与协议授权，同时通过 iframe sandbox 阻止弹窗、下载与顶层窗口跳转（跨域 `http(s)` 页面加载后的帧内导航受浏览器同源策略隐藏）。

设置 `OnDownload` 后，macOS、iOS、Linux、Windows 和 Android 上的 WebView 会保存网页下载的文件。下载文件保存在应用数据目录的 `downloads/<id>/<file name>` 下，并报告开始、完成（附字节数）或失败；未设置 `OnDownload` 的视图以及受限视图会取消下载。

`core.Video` 用平台的播放器播放文件或 URL。在 macOS、iOS 和 tvOS 上，`Video.AudioSource` 可以为有固定时长的视频指定单独的音频文件或 URL。视频使用该来源的音轨，画面和声音同时开始，`Ref.Seek` 在同一条时间轴上移动两者。播放时长由画面决定，较短的音轨播完后保持静音。

带透明通道的视频会透出它后面的内容：macOS 上用 `.mov` 里带 alpha 的 HEVC（iOS 使用同样的非不透明播放器图层），Linux 上用 WebM 里带 alpha 的 VP9，并需要 GStreamer 的 codecalpha 插件（`gstreamer1.0-plugins-bad`，Linux 安装包可以在 `nsgo.yaml` 里把它列为推荐依赖，开启 `Controls` 时同样保留透明背景），Web 上则由支持 VP9 alpha WebM 或带 alpha HEVC 的浏览器透出底层视图。在 macOS、iOS、Windows 和 Linux 上，本地视频的透明通道无法保留时（Apple 平台上的 WebM、Linux 上的 HEVC，以及在 Windows 机器上验证 Media Foundation 的透明通道输出之前，Windows 上的任何格式），`OnError` 会说明原因，而不是把视频显示在不透明的方框里：这个错误是 `*core.MediaError`，其 `Reason` 为 `core.MediaErrorAlphaUnsupported`，应用可以据此改用自己的解码器播放这段视频。Android（使用非不透明的 `TextureView`）和 Web 平台，以及各平台上的远程 URL，会按解码器的输出播放这类视频，可能是不透明的。

在 Apple、Android、Windows、Linux 和 Web 平台，`OnPause` 和 `OnPlay` 会跟随内置控件。控件暂停时，`OnPause` 给出 `VideoPauseControls`。`Paused` 仅在打开来源或值变化时应用。调整音量、速度和布局会保留原生暂停或播放状态，包括控件在 `Paused` 仍为 true 时开始播放的情况。如果应用显示自己的播放按钮，将状态绑定到 `PausedFunc`，并在这些回调中更新它。

`Rate` 设置播放速度，`RateFunc` 可在播放中调整速度。根据 `OnLoad` 返回的 `VideoInfo.RateChangeable` 决定是否显示倍速控件。在 Linux 上，安装 GstPlay 和 GStreamer 的 `scaletempo` 滤镜后，可调整支持跳转的视频的播放速度。备用播放器以 1 倍速播放。

`Video.Headers` 可以设置 `Referer`、`User-Agent` 或 `Cookie` 等 HTTP 请求头，适用于 Android 上的视频 URL，以及 Linux、macOS、iOS 和 tvOS 上直接提供的 HTTP 文件，例如 MP4 或 MOV。视频挂载时会复制这个 map，`SourceFunc` 返回新的 URL 时仍使用同一组请求头。在 Apple 平台上，来源需要提供文件的字节长度，并在需要跳转时支持范围请求。播放器在同源重定向时保留设置的请求头。在 Apple 平台上，同一组请求头也用于直接提供的 HTTP `AudioSource` 文件。以 `.m3u` 或 `.m3u8` 结尾的播放列表 URL 使用原生加载器。

在 Linux 上需要安装 GstPlay 和 GStreamer 的 `scaletempo`、`souphttpsrc` 插件。设置了 `User-Agent`，或 `souphttpsrc` 缺少 `location-trusted` 属性时，请使用重定向后的媒体 URL。具有该属性且使用默认 user agent 时，GStreamer 会在同源重定向中保留应用设置的请求头。应用设置的请求头用于来源文件，自适应媒体分段使用独立的请求。

`core.CameraPreview` 在应用自己的视图里显示摄像头的实时画面，macOS 上用 `AVCaptureVideoPreviewLayer` 实现。`Device` 用 `ID` 指定 `cx.Env().Cameras()` 中的一个摄像头，留空时使用系统默认摄像头；这个列表会随摄像头的连接和断开而更新。列表包含内置和外接摄像头；连续互通（Continuity）摄像头和桌上视角（Desk View）摄像头需要 `NSCameraUseContinuityCameraDeviceType`，不在列表中。`Mirrored` 像镜子一样左右翻转画面，`ResizeMode` 决定画面的缩放方式，默认是 `core.Cover`；`core.ScaleDown` 按 `core.Contain` 显示，`core.Center` 按 `core.Cover` 显示。预览会把画面裁剪到自身的方框和圆角内，所以把 `CornerRadius` 设为尺寸的一半就得到圆形画面，放进面板即可作为摄像头气泡浮在其他应用之上。

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

预览第一次显示时会请求 `core.PermissionCamera`，这需要在 `apple.info` 里写上 `NSCameraUsageDescription`。权限被拒绝时，预览什么也不显示，`OnError` 收到 `Code` 为 `core.CodeDenied` 的 `*core.Error`。没有写用途说明时，预览不弹出提示，同样报告这个错误，`cx.PermissionStatus` 仍为未询问。指定的设备未连接时是 `core.CodeNotFound`，正在显示的摄像头被拔下时也是如此；摄像头重新连接后预览会恢复，`Device` 留空时则跟随系统默认摄像头。会话在运行中失败时，`OnError` 收到普通错误。`cx.Env().CanPreviewCamera()` 表示平台能否显示摄像头画面：其他平台上，以及 `nsgotest` 的无头模式中，预览是一个按其样式排布的空方框。测试可以用 `nsgotest.Environment(core.Environment{OS: core.OSMacOS, CameraPreview: true})` 让它挂载组件，并用 `App.Emit(selector, "error", core.CameraPreviewError{Reason: "denied"})` 模拟失败。

## 组件

组件是一个接收 scope、返回元素的函数。它只运行一次，之后的变化由 signal 驱动。

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

带属性的组件是一个有 `Render` 方法的类型：

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

`ui.ToastContent` 可以用 `NoClose` 隐藏关闭按钮，用 `Trailing` 添加尾部节点，并用 `OnPress` 让整条 toast 响应按压并关闭。`Toasts.NoClose` 隐藏整个堆栈的关闭按钮。

`Toaster.Limit` 让 toast 排成队列：先显示最早的，错误和直到被关闭才消失的 toast 默认排在前面（除非 `ToastContent.Priority` 显式设为 `PriorityNormal`；设为 `PriorityHigh` 可让任意 toast 排在等待中的普通 toast 前面），超出上限的在原位等待，其超时从显示时才开始；`Toaster.Waiting` 给出等待的数量，供堆栈自己的计数使用。应用在后台时，toast 的超时同样暂停。`Toasts.Polite` 把它们读作礼貌的状态区域而不是提醒，错误仍保持提醒；`Toasts.Motion` 设置进出动效，字段为零时取 Sonner 的，`ReduceMotion` 下没有动效。

`ui.Toasts.Style` 和 `StyleFunc` 可设置每条 toast 的表面样式，包括背景、边框、圆角和内边距。堆栈样式覆盖主题，随后合并单条 `ToastContent.Style` 和 `StyleFunc`。每一级的 `StyleFunc` 都在对应的 `Style` 之后合并，并随它读取的 signal 更新。样式中的 `Color` 会用于标题，并以较低不透明度用于描述，使文字在深色或彩色表面上保持清晰。进入、退出和滑动阶段继续应用各自的动效样式。在 TSX 中，通过 `Toasts` 的 `style` 属性设置堆栈样式，调用 `show` 时可用 `style` 或 `styleFunc` 设置单条 toast。

## Signal

signal 保存一个值。在元素调用的函数（例如 `ContentFunc`）中读取它，就会让屏幕上的这一部分订阅它；值变化时，只有这一部分更新。

```go
count := core.NewSignal(cx, 0)

core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
}}

ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }}
```

整个切片放在一个 signal 里时，读它的每一行都会更新。`core.NewCollection` 按 key 保存条目，每个条目有自己的 signal，所以每一行只跟随自己的条目，改一个条目只会重算一行：

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

其他状态也同样建立在 signal 之上：

- `core.NewSelector` 判断某个 key 是否被选中，选中项变化时只重算离开和到达的那两行。
- `core.NewHistory` 保存一个可撤销、重做的值，它的 `CanUndo` 和 `CanRedo` 是 signal，可以直接用于编辑菜单。
- `core.NewPersisted` 把带类型的值以带版本号的 JSON 保存在应用的存储里，并迁移旧版本写下的数据。
- `core.From` 跟随响应式图之外的数据源，例如在其他 goroutine 上推送数据的订阅。

## 样式

`core.Style` 遵循 CSS：flexbox 与 grid、内外边距、圆角、边框、阴影、渐变、变换，以及 `Active` 等状态样式。元素也可以通过 `Class` 使用 Tailwind 类名：

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

主题为 `ui` 的组件提供浅色与深色外观。

## 桌面应用

`nsgo.Run(Root)` 显示一个根视图。桌面应用也可以自己决定显示什么：`nsgo.Run(App)` 运行一次 `func App(app *core.Scope)`，由它通过 `desktop` 打开窗口、面板、托盘图标和全局快捷键，它们共享它的 signal。目前支持 macOS、Windows 和 Linux；在 macOS 上 `examples/tray` 不出现在程序坞中，只驻留在菜单栏。`nsgo.Run(App, nsgo.StartHidden())` 打开主窗口但不显示它，托盘应用或随登录启动的应用（`desktop.LaunchedAtLogin`）因此不会闪出窗口；应用用 `app.MainWindow().Show()` 显示它。手机和 Web 照常在启动时显示应用。

用 `desktop.WindowOptions{Maximized: true}` 打开的窗口，或用 `nsgo.WindowMaximized()` 打开的主窗口，会直接以最大化（macOS 上为缩放）状态打开，不会先以原尺寸显示；窗口内的 `desktop.Maximized` 从第一帧起就为 true，还原后回到原尺寸。之后可以用 `desktop.SetMaximized` 设置这一状态；在内容挂载时调用它，窗口同样会以该状态打开。`desktop.ToggleMaximize` 则是在当前状态之间切换。

要让主窗口在用户上次离开的位置重新打开，就把它的位置和尺寸保存在应用存储中，并在应用函数里、`nsgo.SetMainView` 之前把它传给 `desktop.SetMainWindowFrame`。这样窗口一开始就出现在那里，而不是先以默认尺寸显示再移动过去。`nsgo.WindowFrame` 作为 `Run` 选项效果相同，但 `Run` 选项读不到存储。窗口变化时保存 `desktop.Frame`。macOS 和 Windows 恢复位置和尺寸，并把任何屏幕都显示不到的窗口放回可及范围；Linux 恢复尺寸，在 X11 下也恢复位置。

```go
func App(app *core.Scope) {
	frame := core.NewPersisted(app, "window.frame", core.WindowFrame{}, core.PersistOptions{})
	desktop.SetMainWindowFrame(app, core.Untracked(app, frame.Get))
	nsgo.SetMainView(app, func(cx *core.Scope) core.Node {
		cx.Effect(func() {
			if f := desktop.Frame(cx); f.Width > 0 {
				_ = frame.Set(f)
			}
		})
		return Root(cx)
	})
}
```

用 `desktop.WindowOptions{TitleBar: desktop.TitleBarHidden, TitleBarHeight: 40}` 打开的窗口，或用 `nsgo.WindowTitleBar(core.TitleBarHidden, 40)` 打开的主窗口，没有系统标题栏，适合游戏和沉浸式应用，也不会先显示系统标题栏：内容以请求的尺寸铺满到窗口顶边，平台在这一标题栏高度内居中放置窗口控件，高度为 0 时使用平台自己的高度。内容挂载时 `desktop.TitleBar` 读到顶部的标题栏高度；从窗口显示的第一帧起，它还包含控件占用的区域：macOS 的红绿灯在左侧，Windows 的标题按钮在右侧；Linux 不绘制控件，只报告高度。和 `desktop.SetTitleBar` 一样，给标题栏背景加上 `Desktop.WindowDrag`，窗口仍可拖动；之后可以用 `desktop.SetTitleBar` 修改标题栏。`WindowDrag` 是视图的属性：canvas 绘制的内容没有自己的拖动区域，canvas 应用需要在 `desktop.TitleBar` 报告的那条区域上放一个带 `Desktop.WindowDrag` 的视图。全屏时窗口没有标题栏，`desktop.TitleBar` 为零；macOS 会在指针移到屏幕顶部时显示系统标题栏和红绿灯，退出全屏后标题栏再次隐藏。

`desktop.SetWindowLevel` 让窗口保持在其他窗口之上（比如计时器或桌面宠物），或置于其下；`desktop.SetWindowFrame` 移动窗口并调整大小。`desktop.CanSetWindowLevel` 和 `desktop.CanPlaceWindows` 说明它们在窗口的 scope 中是否生效：macOS、Windows 和 Linux 的 X11 下二者都生效；普通 Wayland 顶层窗口的层叠和位置由合成器决定，二者均不支持。

用 `desktop.WindowOptions{Transparent: true}` 打开的窗口，或用 `nsgo.WindowTransparent()` 打开的主窗口，没有背景和边框，应用不绘制的地方都会露出桌面，适合桌面宠物或小组件；带 `Desktop.WindowDrag` 的视图可以拖动它。`NoShadow` 去掉系统阴影，`SkipTaskbar` 让窗口不出现在 Windows 任务栏和 Alt+Tab 以及 X11 的任务列表中；之后可以用 `desktop.SetWindowTransparent`、`SetWindowShadow` 和 `SetSkipTaskbar` 修改它们。Windows 只能在以透明方式打开的窗口中切换透明，这种窗口没有阴影；Wayland 没有让窗口不出现在任务列表中的提示。`desktop.CanMakeWindowsTransparent` 和 `desktop.CanSkipTaskbar` 说明它们在窗口的 scope 中是否生效：Windows 上透明需要 DirectComposition，Linux 上需要合成器（没有合成器的 X11 不支持）；在 macOS 上用 `desktop.SetDockVisible` 让应用不出现在程序坞中。

在 `desktop.WindowOptions` 或 `desktop.PanelOptions` 中设置 `ExcludeFromCapture: true` 打开的窗口或面板，以及用 `nsgo.WindowExcludedFromCapture()` 打开的主窗口，从第一帧起就不会出现在截图、录屏和屏幕共享中，适合录屏工具的控制条、倒计时或密码输入框；之后可以用 `desktop.SetWindowExcludedFromCapture` 打开或关闭。`desktop.CanExcludeWindowsFromCapture` 说明它在窗口的 scope 中是否生效：macOS，以及 Windows 10 版本 2004 及更高版本，捕获结果中会显示窗口后面的内容。Linux、手机和 Web 没有这种设置。macOS 会把窗口的共享类型设为 none，AppKit 的文档说明这会阻止其他进程读取窗口内容；录屏工具是否遵守取决于它使用的捕获 API，请检查对应用重要的录屏工具。曾观察到 macOS 26 在没有显示器的会话中，把窗口重新设为可捕获后仍保持共享类型为 none；这时窗口仍被排除，应用日志中会有说明。窗口被排除期间，对它调用 `Scope.Capture` 会返回错误而不是图像。

## 终端

导入 `base/terminal`，使用 `terminal.New(terminal.Options{Conn: conn})` 连接远程字节流，或设置 `Command` 在 macOS、Linux、Windows 上运行本地程序。通过 `terminal.View{Terminal: session}` 显示终端，会话结束时调用 `Close`。`Options.ImageLimit` 限制 Kitty 图像存储的字节数：零使用 64 MiB，负值禁用图像。程序可以发送 RGB、RGBA、PNG 图像和 Unicode 占位符布局。

调用 `Search(text)` 高亮屏幕和滚动历史中的匹配项，通过 `SearchNext` 和 `SearchPrevious` 切换，使用 `EndSearch` 清除。`Options.OnSearch` 报告 `SearchStatus`；`Theme.Search`、`SearchText`、`SearchSelected` 和 `SearchSelectedText` 设置匹配颜色。发送 OSC 133 标记的 shell 支持在当前命令输入区内通过 Alt/Option 单击移动光标。NSGo 不会安装 shell 集成脚本。
