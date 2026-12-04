---
title: 测试
description: 像用户一样测试应用，可以无窗口运行，也可以在原生窗口中运行。
group: 工具链
order: 21
---

## 一个测试

`nsgotest` 无需窗口即可启动应用。测试按文本、角色或测试 ID 找到控件，并像用户一样操作它们：

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

从 `TestMain` 调用 `nsgotest.Main` 或 `nsgotest.MainFunc`，在目标平台上会把主线程交给测试宿主；在 macOS 上无头运行时，则会运行主线程的 run loop 而不打开窗口，因此测试可以等待 `apple.OnMain` 的回调。普通 Go 测试不会自动启动这个循环。驱动运行中应用的智能体可以[录制](debugging.md#录制测试)这样的测试。

需要进程级初始化和清理时，把它们放在 `MainFunc` 中 `m.Run` 的前后；测试进程退出前会执行延迟清理：

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

`Main(m)` 是 `MainFunc(m.Run)` 的简写。目标测试中的每个测试都在独立进程运行，因此这组初始化和清理会在每个测试进程中执行一次。


用应用函数运行的应用（`nsgo.Run(func(app *core.Scope) {...})`）用 `nsgotest.StartApp(t, fn)` 测试：它像 `Run` 一样在应用自己的作用域中运行该函数一次，因此应用菜单和退出处理器都会保留。使用桌面环境的 `nsgotest.Environment` 时，凡是 `nsgo.Run` 会打开窗口的地方（macOS，以及 Windows 和 Linux 上的应用函数），应用的主视图都显示在主窗口中。此时 `desktop.CurrentWindow` 和 `OnClosing` 都能工作；`app.CloseWindow()` 发出窗口关闭按钮的请求，并返回窗口是否关闭。单独测试一个处理器时，直接调用它并读取 `WindowClosing.Canceled()`，`OnQuitRequest` 的处理器则读取 `QuitRequest.Canceled()`。`app.RequestQuit(false)` 模拟用户发起的退出，`app.RequestQuit(true)` 模拟注销等强制退出。 `app.FrameAt(at)` 用 `at` 作为时间戳运行应用等待的那一帧，且不移动时钟，用来测试会按显示时刻给帧打时间戳的显示；`at` 为零时用时钟当前时间。两者均可用于无头测试和 macOS、Windows、Linux 目标，获准的请求计入 `app.Quits`。`app` 上的步骤作用于主窗口。`app.Opened` 按请求的样子列出应用打开的窗口、面板和托盘视图（包括 `Transparent` 和 `SkipTaskbar`），`app.Window` 列出发给主窗口的命令。`app.DropFiles` 可以指定放置区域中的任意视图：外层最近的带 `OnFileDrop` 的视图接收文件。`app.DragFilesOut(selector, core.DragCopied)` 从匹配视图或其外层最近的带 `Desktop.DragFiles` 的视图把文件拖出应用，返回这些路径，并以给定的操作结束拖动，`OnDragFilesEnd` 会收到该操作。`app.OpenLinks("myapp://settings")` 在无头测试以及 iOS、Android 目标测试中，将应用自己的链接交给 `desktop.OnOpenLinks` 或 `mobile.OnOpenLinks`。`app.ReceiveShare(mobile.SharedItem{Text: "https://example.com", MIME: "text/plain"})` 在无头测试以及 iOS、Android 目标测试中将分享交给 `mobile.OnShared`。视图的 `Bounds()` 是它在窗口坐标（点）中的框，与 `Ref.Bounds` 报告的一致。图片视图的 `Image.Source` 是它正在显示的来源，因此 `app.Find("id:video").Image.Source.Version` 和它的 `Pixels.Rect` 能说明哪一帧像素以什么尺寸到达了视图。着色器视图的 `Shader.Images` 按顺序列出程序读取的图片，因此 `app.Find("id:shader").Shader.Images[0].Version` 能说明哪一份像素副本到达了视图；`core.ShaderProgram.UniformLanes` 可按名称给出某个 uniform 在 `Shader.Lanes` 中的位置。无头运行时，`app.Press` 会像在目标上一样切换系统开关（`ui.SwitchSystem`），`app.Emit("id:switch", "change", true)` 则直接报告一个值。`app.Navigate` 和 `app.PostMessage` 能到达已挂载但隐藏的 Web 视图，因为它仍会继续加载。`View.Web` 以 `nsgotest.WebConfig` 快照记录 Web 视图的来源、设置和导航策略。`View.WebCommands` 记录应用发送给 Web 视图的命令。可将 `Command` 与 `nsgotest.WebLoad` 或 `nsgotest.WebSendInput` 等值比较。

`app.Menu`、`app.DockMenu` 和 `app.PopupMenu` 提供 `nsgotest.MenuItem` 快照，其中包含标签、角色、勾选状态和子菜单项。调用对应的选择步骤并传入标签路径，即可选择菜单项。

无头桌面测试中，`app.ClickTray("index:0", core.MouseButtonLeft)` 或 `app.ClickTray("title:Tools", core.MouseButtonRight)` 报告对一个已打开托盘图标的点击，`ClickTrayIndex` 和 `ClickTrayTitle` 是它的简便写法。需要模拟平台报告的图标矩形时，在按钮之后传入一个 `core.Bounds`；不传时 `Tray.ClickBounds` 不可用。托盘菜单随后可用 `ChoosePopup` 选择。`app.SetTrayVisible("title:Recording", false)` 报告图标被隐藏，就像 macOS 菜单栏放不下图标时那样，使 `Tray.Visible` 变为 false，测试可以检查应用的替代显示；在测试另行设置前，图标都是可见的。

已挂载的图片、输入框、模态框、屏幕、滚动视图、视频和画中画设置使用 `nsgotest` 的配置记录。`View.Sticky` 保存 `nsgotest.StickyCell` 值。模型收到一批更新时，会复制图片变体映射和滚动相关列表。

`app.Surfaces()` 列出已打开的窗口、面板和托盘视图，主窗口排在第一位，其余按打开顺序排列。`app.Surface("title:Settings")`、`app.Surface("id:settings-root")` 和 `app.Surface("index:1")` 分别按当前标题、根视图的测试 ID 和列表位置选取一个界面。选择器必须恰好匹配一个打开的界面。

在 macOS、Windows 和 Linux 目标上，`app.Surface("id:palette").WindowState()` 等待应用稳定后，从 UI 线程读取原生窗口的 `Frame`、`Visible` 和 `Focused`。对比面板与原窗口的状态，可以确认显示 `NoActivate` 面板没有转移键盘焦点。无法读取原生位置时（如 Wayland），`Frame.Move` 为 false。无窗口测试和其他目标会跳过这一步，不会用应用发出的命令代替原生位置或焦点。

界面提供 `App` 的视图查询、输入和手势步骤、媒体报告、截图、调整尺寸和等待，例如 `Exists`、`Texts`、`Enabled`、`Clear`、`Focus`、`Hover`、`RightClick`、`DropFiles`、`Resize` 和 `Settle`。它们选择对应窗口并复用相同的 `App` 行为；步骤和等待会使整个应用完成更新。`Post` 通过原始应用排队执行图上的工作，并在派发前检查选中的界面仍然打开。应用范围的时钟、服务桩、菜单和警告框应答仍使用原始 `App`。

`Config` 返回打开时的 `nsgotest.SurfaceConfig`，`app.Opened` 也记录了这份配置。`Screenshot`、`CapturePNG` 和 `Capture` 在原生目标上截取该界面。`Close` 通过 `OnClosing` 请求关闭窗口，并返回窗口是否关闭。已关闭句柄的查询、步骤和排队任务都会失败，并从界面列表中移除；关闭父窗口也会关闭它的子窗口。这些步骤适用于无头测试和 macOS、Windows、Linux 测试宿主，并保留各步骤原有的目标支持。单界面的目标只列出主界面。

`Drag` 在指针从按下位置移动超过 8 点后会取消指针下的按压。Web 也遵循此规则，因此拖动回到原来的视图不会触发 `OnPress`。

`app.KeyCommands()` 列出当前焦点和可见视图下生效的带标题快捷键。在无界面测试和目标平台测试中，它都会返回按键、标题和分组。

`app.PressWith("id:row", core.Modifiers{Shift: true})` 为一次点击按住修饰键；`PressAtWith(selector, core.Point{X: 20, Y: 10}, mods)` 点击视图中的指定点。`Shift`、`Control`、`Alt` 和 `Platform`（Apple 上为 Command，其他平台为 Windows/Super 键）会通过无头模型和目标的原生输入传给 `OnPressDown`、`OnPressUp` 和 `OnPress`。仍遵循平台的原生约定：例如 macOS 上的 Chrome 会将 Control-click 转为上下文菜单。之后的 `Press` 或 `PressAt` 不带修饰键。watchOS 没有键盘修饰键输入，因此会拒绝带修饰键的点击。

目标测试会将滚动内容中的控件移到原生栏未遮挡的位置，并遵循嵌套视口及各滚动轴。`app.ScrollIntoView(selector)`（以及 `Surface.ScrollIntoView`）滚动离匹配视图最近的滚动视图，使匹配视图完整进入计入内容内边距的可见视口（超出视口时对齐到最近边缘）；已在视口内时不滚动，没有可滚动祖先时失败。`PressAt` 的坐标是指定视图的视口内的点。无头模型和目标平台的测试模型在寻找点击目标、判断可见性和计算滚动范围时，都会计入滚动内容的缩放，包括嵌套缩放和小于 1 的比例。视图的 `Bounds()` 仍与 `Ref.Bounds` 一样，报告变换前的布局框；`WindowFrame()` 则返回计入滚动偏移、内容缩放和样式变换后的窗口坐标边界框。

点击可以直接指定文本框。在无头测试和各个目标平台上，可以在点击返回后立即读取 `app.Find("id:field").Focused`，包括点击处理函数聚焦文本框的情况。

`app.SelectTab("id:tabs", 1)` 选择已挂载的 `mobile.TabBar` 的第二项。无界面测试使用 iOS 或 Android 的 `Environment`，iOS 和 Android 目标使用原生标签栏。索引从零开始，必须对应现有选项。手机导航测试应使用它；`Emit` 报告模型事件，仅用于无头测试。

`app.Focus(selector)` 像点击一样聚焦文本框；在桌面或 Web 的 `Environment` 中，或在这些目标上，它用 Tab 走到可按压或 `Focusable` 的视图，之后的 `app.Key("Return")` 会按下它。应用调用的 `Ref.Focus()` 遵循相同的停靠点：文本框在所有平台上都能聚焦，其他视图只在桌面、Web 和 Apple TV 上能聚焦，因此无头测试按钮的焦点需要使用这些环境之一。带有 `OnPress`、`OnPressDown`、`OnPressUp` 或 `OnLongPress` 任意一个的视图都算可按压，与各平台一致；在它上面按 Return 或 Space 会发送它处理的按下、抬起和按压事件，所以只有 `OnLongPress` 的视图能获得焦点，但没有按键能按下它。

无头运行默认使用手机 idiom，与项目的目标平台无关，因此 `cx.Env().Desktop()` 为 false，悬停提示不会出现。传入 `nsgotest.Idiom(core.IdiomDesktop)` 可以测试桌面上的呈现，环境的其余部分保持不变，包括 `Environment` 选项设置的值。`nsgotest.Locale("zh-CN")` 同样只设置语言区域；`Idiom`、`Locale` 和 `VerticalBarEdge` 会保留 `Environment` 选项会替换掉的默认值，例如 `CanRenderDrawings`。键盘焦点取决于环境的操作系统，而不是 idiom。

在 macOS 目标测试中，测试窗口会忽略 AppKit 的屏幕尺寸限制，因此即使请求的内容高度超过屏幕可见区域，`nsgotest.Size` 和 `Resize` 仍保持请求的尺寸。

在 iOS 和 tvOS 上，`app.Resize(width, height)` 调整测试宿主的 `UIWindow`，并等待原生布局；每个测试从场景自身的大小开始。这能检查不同视口下的内容，但不会设置分屏、侧拉或台前调度窗口。实时自动化跟随运行中场景的大小，拒绝 `Resize`。

在真实目标上，`nsgotest.Environment` 固定外观、语言环境、文字大小、减少动画、增强对比度、定时触感反馈支持、热状态、低电量模式、登录时启动的原因、位于前台的应用及平台是否跟踪它，以及设备的名称和型号。一起设置 `Displays` 和 `DisplayID` 即可固定显示器列表、窗口所在的显示器及其刷新率。其余部分保持目标自身的值：操作系统、idiom、安全区域和系统标题栏高度。因此，`Environment` 设置为 `core.OSWindows` 并不会让 `nsgo test -target macos` 按 Windows 布局应用；这样的测试要么无头运行，此时整个 `Environment` 都会生效，要么使用 `-target windows`。`nsgotest.Idiom` 同样只在无头运行时生效。`nsgotest.Size` 在 macOS、Windows、Linux 和 Web 上设置测试窗口的大小；Android、iOS、tvOS 和 watchOS 保持设备屏幕的大小。在 `-target macos` 上，应用像 `nsgo.Run` 那样自己打开窗口，不需要 `Environment`：根视图或 `SetMainView` 设置的视图显示在主窗口中，`desktop.CurrentWindow` 和 `OnClosing` 在其中可用；主窗口默认为 480×640 点，除非 `nsgotest.Size` 另行指定；各个步骤作用于主窗口，与无头运行一致。通过关闭按钮或“关闭”菜单项的快捷键关闭主窗口时，会询问它的 `OnClosing` 处理函数；主窗口关闭后不再有可操作的视图，应用在最后一个窗口关闭时请求的退出计入 `app.Quits`，而不会结束测试。

没有绑定消费按键、也没有应用菜单项以该键为快捷键时，`app.Key("mod+a")` 会全选当前文本框的内容，`mod+c`、`mod+x` 和 `mod+v` 会通过 `app.Clipboard` 复制、剪切和粘贴。在 macOS、Windows 或 Linux 的 `Environment` 中，没有被绑定、聚焦视图或文本框消费的按键会选择以它为快捷键的已启用应用菜单项，因此 `app.Key("mod+r")` 可以测试菜单快捷键能否到达对应的菜单项：已禁用的菜单项不响应，文本框获得焦点时，`NotInText` 菜单项不响应，也不让后面同快捷键的菜单项响应；在 Linux 上，没有按住 Control、Alt 或徽标键的按键不会选择任何菜单项。在无头测试中，带有标准角色但没有 `OnSelect` 的菜单项，无论由 `app.ChooseMenu` 还是快捷键选择，都会像桌面平台那样执行：Close 经由主窗口的 `OnClosing` 处理函数关闭主窗口；Quit 询问 `OnQuitRequest` 处理函数，获准的请求计入 `app.Quits`；Minimize、Zoom 和 Toggle Full Screen 只改变主窗口环境里报告的窗口状态，应用的其他窗口保持不变（`app.SetWindowEnvironment` 可以单独改任意一个窗口的环境）；编辑角色作用于已聚焦的文本框。其他角色，以及文本框中的 Undo 或 Redo，会让该步骤失败，而不是悄悄吞掉按键；在 `-target` 下，这样的菜单项会跳过测试。在无头测试、桌面目标和 Web 上，`KeyAlways` 绑定会在文本框编辑之前消费 Return、Backspace 和全选；`KeyAuto` 和 `KeyNotEditing` 则把这些键留给已聚焦的文本框。Android 和 iOS 的测试宿主还不会先把这些键交给键位绑定。已聚焦视图的 `OnKeyDown` 会最先收到 `app.Key`，单独的修饰键（`app.Key("shift")`）也算；它消费的键不会再交给任何绑定，无头测试以及桌面和 Web 目标上都是如此。`app.Key` 是一次完整的按键，所以视图的 `OnKeyUp` 随后会收到该键抬起。`app.KeyDown` 和 `app.KeyUp` 分别按下和松开一个键，不接受组合键：`KeyDown` 按住的修饰键会加入之后的每个键，直到对应的 `KeyUp`，所以先 `app.KeyDown("shift")` 再 `app.Key("a")` 按下的是 Shift+A；`KeyUp` 一个没有按住的键会让该步骤失败。测试结束时仍按住的键会在那时松开，在 `-target` 下经由平台松开，所以收到按下的视图也会收到抬起，不会有键留到下一个测试。`core.KeysDown` 和 `KeyHeld` 读取它们按住的键。在 `-target` 下，watchOS 会跳过用到它们的测试。`app.MouseDown`、`app.MouseDownAt`、`app.MouseDownWith`、`app.MouseDownAtWith` 以及对应的 `MouseUp` 方法可以分别按下和松开全部五个鼠标按键（从 `core.MouseButtonLeft` 到 `core.MouseButtonForward`），并更新 `core.MouseButtonsDown` 与 `core.MouseButtonHeld`；`app.BlurWindow()` 模拟窗口失去焦点并清空所有按住的键盘和鼠标按键。

`KeyDown` 和 `KeyUp` 也可驱动 Android 的原生硬件按键路径及 HarmonyOS 的 Go 按键桥接。在 Android 和显式聚焦的 iPhone/iPad 视图中，`OnKeyDown` 先于绑定及原生激活运行；消费了按下的键仍会收到 `OnKeyUp`，焦点移动后释放仍送达原视图，`core.KeysDown` 跟踪原生编辑器之外的按住按键。Android 异步等待消费结果，UI 无需阻塞；窗口失焦、销毁或两秒内未收到答案时清空待处理按键，不再重放其原生动作。HarmonyOS 跟踪已报告的按键并可阻止 Go 绑定，但宿主尚无普通视图的原生焦点，也不能在异步桥接返回后阻止 ArkUI 已执行的动作。

`app.KeyCode("KeyW")` 按一次物理键位，`KeyCodeDown` 和 `KeyCodeUp` 分别按住和释放。在无界面测试中，设置 `core.Environment.KeyCodeNames`（例如 `map[string]string{"KeyW": "z"}`）可以测试其他布局；未指定的键位使用美式布局。使用 `-target` 时，平台自己的按键事件携带该键位（例如扫描码或键码），因此右侧修饰键和小键盘数字能与左侧修饰键和数字行区分开。在 macOS、Windows、Linux 和 Web 上，按键名称遵循平台当前的键盘布局，因此 AZERTY 布局下 `KeyW` 为 `z`；iOS、Android 和 HarmonyOS 报告美式布局在该位置的按键。同时被 `KeyDown` 和 `KeyCodeDown` 按住的修饰键，要等两者都释放后才会抬起。无法按物理键位的目标（例如 watchOS）会跳过测试。

以 `-target` 运行时，`app.Select(selector, start, end)` 移动原生文本框的选区。偏移量以 UTF-16 单元计，超出文本的部分会截断，颠倒的端点会排序。iOS 和 Android 使用原生文本输入 API；HarmonyOS 使用文本框控制器，并等待原生选区回调。`OnSelectionChange` 正常执行；没有该回调时，测试模型也读取实际选区。macOS、Windows、Linux 和 Web 使用全选和方向键，消费这些键的绑定或应用菜单项会把它们拦下。随后输入和原生剪贴板编辑作用于该选区；在 HarmonyOS 上，测试输入以及复制、剪切、粘贴、全选和退格键在按键映射之后作用于原生回调报告的范围。

在 Linux 和 Android 的无头测试中，可以用 `app.Installs` 检查交给安装器的软件包路径。设置 `app.InstallPackage` 可让模拟安装器返回错误。

`app.DoublePress(selector)`（以及 `Surface.DoublePress`）在一个步骤内连续按压两次，让平台在无头和目标平台上都能识别双击或双触（`PressEvent.Clicks == 2`）。`app.Pan` 支持无头模式，并在 macOS、Windows、Linux、iOS、iOS 模拟器、Android 和 Web 上使用目标的拖动输入，每个偏移量都相对于起点。`app.Pinch` 支持无头模式，并在 macOS、Windows、Linux、iOS、iOS 模拟器、Android 和 Web 上驱动平台的手势处理。iOS 模拟器上的每个缩放值决定两根手指的间距，UIKit 在移动超过识别阈值后才开始报告手势；iOS 真机则通过原生命中测试驱动视图的捏合或滚动缩放路径。Android 上的两根手指会先张开至原生识别阈值，再依次应用指定的缩放值。如果当前目标不支持捏合输入（例如 tvOS、watchOS 或 HarmonyOS），执行到 `Pinch` 时会跳过测试的剩余步骤，并报告不支持的目标。

`app.Orientation` 保存当前生效的 `Scope.RequestOrientation` 方向集合。使用应用原有的方向策略时，该值为零。

`app.NowPlaying()` 返回应用最后一次发布的系统媒体信息，清除后返回 nil。`app.MediaCommand(core.MediaCommand{Kind: core.MediaSeek, Position: 30 * time.Second})` 向当前发布发送命令，由仍然有效的处理函数接收。无界面测试用 `nsgotest.Environment(core.Environment{NowPlaying: true})` 启用此能力，也可以在 macOS 目标上测试。

## 无窗口绘制

在 macOS、Windows 和 Linux 上，`nsgotest.PlatformTextEngine()` 为无头测试提供宿主原生文本引擎的度量（CoreText、DirectWrite 或 Pango）。通过 `nsgotest.TextEngine` 传入；其他目标（或未安装 Pango 和 Cairo 的 Linux 环境）返回 nil，测试模型保持近似度量。启动应用前用 `nsgotest.RegisterFont` 注册字体字节。

`nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)` 在不打开窗口的情况下把记录的画布重放为独立的 `*image.RGBA`，可直接用 `image/png` 编码或比对像素。尺寸单位为点，缩放为每点像素数，透明输出上限为 16 Mi 像素，两者都必须为有限正数。图片同步加载（上限 30 秒），动图取第一帧，失败时返回错误；渲染前需已解析动画槽和视图画笔。

在支持无窗口播放器的宿主上，无头测试默认启用 `Env.CanRenderDrawings()`，并将 `Scope.RenderDrawing` 委托给 `nsgotest.Render`（或在设置后调用 `app.RenderDrawing`）。其他目标返回 `nsgotest.ErrNoPlayer`；目标平台上的 `Screenshot` 仍可独立使用。

`View.Style` 记录 `nsgotest.ViewStyle`，`View.Animated` 记录 `nsgotest.AnimatedValues`。`app.Animated(selector)` 将绑定值应用到记录的基础样式。`app.CanvasScale(selector)` 返回画布绘制时每点的像素数：像素比乘以它外面的缩放和变换的光栅档位，再乘以它的 `ResolutionScale`；`View.ResolutionScale` 和 `CanvasSampling` 记录后两者。效果和自定义光标保留其应用值标识；`Radii`、`Rounded`、`Rim` 和 `Matrix` 保持原有几何策略。

`app.Find(selector).Kind` 的类型是 `nsgotest.ViewKind`。需要检查挂载视图的形式时，可将它与 `nsgotest.KindText`、`KindInput`、`KindCanvas` 或 `KindGPU` 等常量比较。

无头 GPU 测试可用 `app.Surface("title:Inspector").GPUReadPixels("id:viewport")` 读取对应窗口的软件 GPU 像素。`Surface.TriggerGPUDeviceLost` 和 `Surface.RestoreGPUDevice` 模拟该窗口的设备丢失与恢复，并使用该窗口的像素比例。即使不同窗口中的视图 ID 相同，设备和回读回调也各自独立；`app.GPUFrames()` 记录整个应用的提交。`GPUReadPixels` 在无头模式下读取软件 GPU；在 `nsgo test -target` 下则从窗口截图中裁出该视图，返回平台 GPU 实际显示的像素，会被祖先视图裁剪，颜色为截图的 sRGB，测试需等待帧呈现。其他辅助方法作用于无头软件 GPU 模型。

软件 GPU（`GPUReadPixels` 在无头模式下读取它，`gpu.NewSoftwareRenderer` 单独承载它）在相同 `GOARCH`（及 `GOAMD64` 级别）和 Go 版本下，相同输入得到逐位相同的结果，但跨架构不保证：Go 在 arm64、`GOAMD64=v3` 及以上的 amd64 和其他带 FMA 指令的目标上会融合乘加，因此三角形边缘附近的少数像素通常会有某个通道相差 1 级。比较在其他架构上录制的基准图时，应允许每个通道有少量容差，或为每种架构各存一份，而不是比较哈希。

`gpu.NewHardwareRenderer(width, height, depthFormat)` 以同样的方式承载机器的硬件 GPU，不需要窗口和引擎：macOS 和 iOS 上是 Metal，Windows 上是 Direct3D 11，Linux 上是 OpenGL，前提是程序链接了 NSGo 的后端，应用和导入 `nsgotest` 的测试都会链接。没有硬件 GPU 时（包括只有 Mesa 的 `llvmpipe` 这类软件光栅器）它返回 `gpu.ErrUnsupported`，这时改用 `gpu.NewSoftwareRenderer`，代码不用改。回读回调在 `WaitIdle` 里、在调用它的 goroutine 上运行，此时 GPU 已完成提交的所有帧。一个渲染器同一时间只在一个 goroutine 上使用；要在多个 goroutine 上同时渲染，就每个 goroutine 各建一个。

要在不打开 GPU 设备的情况下检查着色器的各后端代码生成，可对 `*core.ShaderProgram`（来自 `core.CompileShader` 或 `core.CompileWGSL`）调用 `nsgotest.TranslateShader`，或对 `*gpu.ShaderModule`（来自 `gpu.CompileWGSL` 或 `gpu.CompileKage`）调用 `gpu.TranslateShaderModule`。片段着色器辅助函数返回包含 MSL、HLSL、GLSL 和 GLES 源码的 `nsgotest.ShaderSources`。管线辅助函数返回包含分阶段 MSL、HLSL、GLSL、GLES 和 WGSL 源码以及各后端独立错误的 `gpu.PipelineSources`。两者都会报告翻译错误，包括恢复的 translator panic，并在错误中标明失败的后端。

WGSL 模块可以为同一个 GPU 阶段提供多个函数。用 `gpu.ShaderStage.EntryPoint` 为管线选择顶点、片段或计算函数；留空时使用该阶段声明的第一个函数。`gpu.TranslateShaderModule` 翻译默认入口；要测试其他入口，请创建管线并回读像素或缓冲区输出。

`nsgotest.UpdaterState(core.UpdaterState{...})` 可在第一次渲染前设置更新器的能力和偏好，适用于无窗口测试及原生目标。通过 `app.Update` 提供每次检查的结果；偏好变更由测试模型处理，不访问更新源。

无头测试通过 `app.EditMenu` 和 `app.EditMenuItems()` 检查编辑菜单，用 `app.ChooseEditAction(core.EditCopy)` 选择已提供的操作，用 `app.CloseEditMenu()` 关闭菜单；粘贴使用测试的剪贴板。`app.LongPressAt(selector, point)` 长按指定位置；无头测试中，`app.Touch(selector, point).Hold(duration)` 会在手指抬起之前触发长按，随后可用 `Move` 测试选区扫动。每次调用 `app.Touch(selector, point)` 都会分配递增的唯一 `Finger.ID()`，上报指针输入模态，并在 `Lift`、`LiftAt` 或 `Cancel` 之前与其他按住的手指并存；每次触摸事件都会列出当前所有按住的手指，只对发生变化的那根手指设置 `Changed`。这些菜单记录和操作选择检查模型行为，系统工具栏仍需原生验收。

`View.Props` 是 `nsgotest.ViewProps` 快照，记录视图标识、无障碍名称和状态、操作，以及焦点和指针设置。`HelpText`、`HasAction`、`ActionList` 和 `FocusStop` 提供对应策略；标签 ID、操作列表和涟漪设置会从挂载值复制。

## 小组件和实时活动

`nsgotest.Widgets(true)` 记录应用通过 `widget.Update` 发布的内容。用 `app.Widgets()` 读取每类小组件的最新时间线。条目没有指定日期时，使用应用的墙钟时间。`nsgotest.Widgets(false)` 让 `widget.Available()` 返回 false，并让更新返回 `widget.ErrNoWidgets`。

`nsgotest.LiveActivities(true)` 记录实时活动的开始、更新、提醒和结束。`app.LiveActivities()` 按开始顺序返回活动，包含内容变化和最终内容。`nsgotest.LiveActivities(false)` 让开始活动的调用返回 `widget.ErrActivitiesDisabled`。这些选项在测试期间接管相应的进程级服务，在原生目标上也一样。调用这些服务的测试应按顺序运行。

应用锁定指针后，`app.PointerDelta(dx, dy)` 向锁定的视图发送相对位移。无头测试用 `nsgotest.Environment(core.Environment{CanLockPointer: true})` 启用此功能。无头测试和目标测试都可用 Escape 解锁。

`app.FindMounted("id:tab-bar").TabBadge(index)` 在无头和目标平台测试中返回原生标签页的文字或圆点徽标。自行绘制的 `ui.TabShell` 标签项通过 `Props.Value.Text` 提供徽标的朗读内容。

## 运行测试

```sh
nsgo test
```

`test` 每个测试输出一行。`-run` 像 `go test` 一样筛选测试。在目标上，`-timeout` 设置每个测试的截止时间（默认三分钟，`0` 表示不限制），到达时结果会注明。在模拟器或手机上，`TestMain` 调用 `nsgotest.Main` 的测试从测试宿主启动时开始计时，应用启动得慢不计入其中；启动另有五分钟的上限，超过时测试以启动超时失败。子测试全部跳过的测试计为跳过。`-junit report.xml` 写出保留每个跳过原因的 JUnit 报告，`-trace` 打印每一步的挂载项和提交耗时（`nsgotest.Trace(w)` 在单个测试里把它们写到 `w`），`-bench` 改为运行基准测试，每个结果输出一行，`-count` 的每一次重复都算一行；`-json` 把 `go test` 自己的事件流原样写到 stdout，可供 `benchstat` 之类的工具读取。`--` 之后的参数交给 `go test`。编译错误会显示在控制台和 JUnit 报告中，无头运行使用 `-- -c` 只编译测试时也一样。

`test` 以当前工作目录为起点接受 Go 的包模式，与 `go test` 相同：目录只表示它自己的包，`/...` 表示其下的所有包，因此 `nsgo test . ./cmd/...` 测试当前包和 `cmd/` 下的一切。不传包时，它测试当前工作目录下的所有包。单个应用目录（含有 `nsgo.yaml`）、另一 Go 模块中的目录或 TSX 入口按整体处理：前者测试其整棵树，后者读取其中的步骤。目标平台运行只接受一个目录或入口。`nsgo check` 只接受一个目录（可带或不带 `/...`），并检查其下的所有包。

要无头运行模糊测试，在目录之后传入 `-fuzz`（或 `-test.fuzz`）：`nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`。Go 每次只能对一个包进行模糊测试，因此该命令只选取目录自身的包，不包含子包。

测试会检查响应式图的 goroutine 归属：信号和作用域应在应用的 goroutine 上访问，工作 goroutine 通过 `cx.Post` 调度。在应用空闲时从其他 goroutine 发起的调用会 panic，并提示使用 `Scope.Post`；其余情况由 `-race` 检出。引擎内部 panic 仍会使测试失败；发布的应用则停止受影响的引擎，并把堆栈报告给宿主。开发构建也检查归属，发布构建不包含这项检查；WebAssembly 的开发构建和测试构建不使用 goroutine ID 检查，因为浏览器回调可能在浏览器管理的 goroutine 上恢复；其他测试检查照常进行。

`app.Post(func() { state.Set(value) })` 把工作排到应用的响应式图所在的 goroutine 上，在下一个步骤或等待稳定时运行：无头运行时是测试 goroutine，在目标平台上是引擎 goroutine。可以从测试或桩出来的工作 goroutine 调用它，再用 `app.Settle()` 或等待读取结果视图。函数可以继续投递，同一个步骤会一并运行；它不执行步骤，也不调用 `t.Fatal`，因为在目标平台上它不在测试 goroutine 上运行。`app.PostTest(fn)` 把属于测试而非应用的工作（如脚本测试运行器的虚拟机）排到测试 goroutine 上，在目标平台上也是如此。

每个步骤随后会逐帧推进时钟，最多 2 秒，直到有限动画结束、每个样式过渡都执行了它的 `OnTransitionEnd`；在目标平台上动画由平台运行，步骤只为样式过渡推进时钟：经 `EndingStyle` 关闭的对话框或弹出框在 `app.Press` 返回时已经消失。要观察中途的状态，用 `nsgotest.ManualFrames()` 启动；这时它们只随 `app.Advance` 推进的时钟移动。

## 时间

无论无头运行还是在目标平台上，应用都运行在 `app.Clock` 上，它是一个从 2026-01-01 00:00 UTC 开始的 `core.ManualClock`，只在测试推进它时才走动。`app.Advance(d)` 将它推进 `d`，每个计时器在到期时运行；应用等待显示帧时，每隔一个帧间隔运行一帧，和显示器一样。`app.FastForward(d)` 一次跳到前面，就像笔记本合上一段时间后再打开：途中到期的每个计时器在末尾各运行一次，显示帧也运行一次。

应用用 `cx.Now()` 读取这个时钟，用 `cx.WallTime()` 读取它显示的日期，所以应用自己测量的时间（例如手势速度、双击的时间窗口）要用它们来计时。`time.Now()` 和 `time.Sleep` 跟随系统时钟，`Advance` 不会推进它：用 `time.Now()` 计时的应用察觉不到测试推进的时间，测试里的 `time.Sleep` 只会让测试变慢。等待来自其他 goroutine 的工作（例如收到回复后的 `cx.Post`）时，用 `app.WaitFor`、`app.WaitForGone` 或 `app.WaitUntil`，它们的超时按真实时间计算。`WaitFor` 等到恰好一个可见视图匹配并返回它，所以屏幕上出现两次的文字（例如两个都写着 `3.0 MB` 的单元格）会超时，并说明有几个视图匹配：用 `>>`（`id:usage >> text:3.0 MB`）或 `nth=` 缩小选择器，或者用 `app.WaitUntil(timeout, func() bool { return app.Exists(selector) })` 等待任意数量的匹配。

无头运行时，这些等待在每次检查之间逐帧推进时钟。用 `nsgotest.ManualFrames()` 启动可在等待时保持时钟不动。在目标平台上，等待会让应用稳定下来，动画则由平台自行运行；只有样式过渡在等它的 `OnTransitionEnd` 时，等待才会像步骤一样在检查之间推进时钟。

首屏依赖日期的界面（例如今天到期的内容）用 `nsgotest.WallTime(t0)` 启动：首次渲染时 `cx.WallTime()` 就是 `t0`，保留它的时区，计时器仍按时钟自身的时间运行。`nsgotest.Clock(c)` 让应用运行在测试自己的时钟上，供应用之外的代码共用；`c.Advance` 推进它时，应用的计时器随之触发。在目标平台上用 `nsgotest.Measure()` 测量时，应用改为运行在系统时钟上，见下文。

启动应用或调用启动代码前，可用 `nsgotest.PinProcessStart(t, t0)` 固定 `core.ProcessStart()`。它会影响整个测试进程，直到 `t` 清理时恢复，因此不能用于并行测试。它不改变应用的时钟。

无现成步骤可用时，可在无窗口测试中调用 `app.Report(nsgotest.Event{Kind: nsgotest.EventPress, ID: view.ID})` 模拟平台事件。报告会复制切片、导航状态和可选的 `nsgotest.TouchGeometry` 快照；`Data` 保留测试提供的原生载荷。

## 在平台上运行

测试可以在真实窗口中、用平台自己的输入运行。测试发现遵循目标平台的构建标签，即使包中也有跨平台文件，仍会包含仅适用于该目标的测试文件：

```sh
nsgo test -target macos
```

在 macOS 上，测试窗口会忽略测试宿主以外的鼠标、键盘和触控板输入，因此测试运行时使用电脑不会改变测试场景。测试自身的操作仍然有效。

测试窗口无需激活应用就能收到测试的按键，因此你正在使用的应用会保持在前台。当其他应用处于活动状态时，AppKit 可能拒绝文本框获得焦点，`Focus` 和 `Type` 会说明原因。`nsgo test -target macos -activate` 让测试应用在点击文本框或按键前激活并获得键盘。它需要未锁定的桌面会话，并要求测试导入 `github.com/nsgo-dev/nsgo`（空白导入即可），并在 `TestMain` 中启动 `nsgotest.Main` 或 `nsgotest.MainFunc`。

清理测试时会关闭仍打开的原生上下文菜单，避免吞掉下一个子测试的第一次点击或按键。在 macOS 上，WindowServer 截图包含测试窗口中打开的原生弹出菜单，裁剪到窗口范围内，不包含其他窗口。

测试原生 `WebView` 页面的可信事件时，先检查 `Env.CanSendInput`，再在应用图上发送输入：`app.Post(func() { page.SendInput(core.WebClick(12, 16)) })`。点击前等待页面确认已就绪，使用 `core.WebText` 输入前等待页面确认焦点。设置 `WebClick` 的 `Button`、`Clicks` 和 `Modifiers` 可发送次键、中键、双击或带修饰键的点击，设置 `WebKey` 的 `Modifiers` 可发送快捷键；`core.WebMove` 悬停，`core.WebDown`、移动和 `core.WebUp` 拖动，`core.WebWheel` 按 CSS 像素滚动。`Env.CanSendWebInput(in)` 说明平台是否支持 `in`；不带 `Button` 的移动算作悬停，所以检查拖动中的移动时要带上 `core.WebDown` 按下的按键：

| 输入 | macOS | Windows | Linux | iOS |
| --- | --- | --- | --- | --- |
| 主键点击、文字、按键 | 支持 | 支持 | 支持 | 支持 |
| 次键和中键 | 支持 | 支持 | 支持 | 不支持 |
| 双击 | 支持 | 支持 | 支持 | 不支持 |
| 按键带修饰键 | 支持 | 支持 | 支持 | 支持 |
| 指针输入带修饰键 | 支持 | 支持 | 支持 | 不支持 |
| 悬停 | 支持 | 支持 | 支持 | 不支持 |
| 拖动 | 支持 | 支持 | 支持 | 以触摸方式 |
| 滚轮 | 支持 | 支持 | 以 40 像素为一格 | 不支持 |

Linux 需要 X11 和 XTest；测试宿主接收这些脚本输入，同时继续拒绝物理输入。

可用的目标有 `macos`、`windows`、`linux`、`web`（在 Chrome、Chromium 或 Edge 中）、`ios`（在连接的 iPhone 上运行，连接多台时用 `-device` 指定，用 Xcode 上次使用的团队或 `-team` 指定的团队签名）、`ios_simulator`、`tvos_simulator`（方向键、作为选择键的 Return 和作为 Menu 键的 Escape 模拟遥控器）、`watchos_simulator` 和 `android`，或 `all`。每个测试在独立的进程中运行。`app.Capture()` 返回当前像素的 `image.Image`，`app.CapturePNG()` 返回 PNG 字节，无头运行时两者都会跳过测试。在 macOS 上，截图是 WindowServer 合成后的窗口，包含 Core Animation 的描边环、阴影、蒙版、滤镜、动画和插入符，并在截取前刷新待提交的图层并短暂等待 WindowServer 完成合成；若仍无法截取窗口（例如窗口已隐藏或最小化），才改由视图通过 AppKit 自行绘制，不含这些效果，在第一次这样做时记录日志，并在 `nsgo test` 输出中于保存的文件名旁标出 `(fallback)`。macOS 上的两种截图路径都会在编码前转换为 sRGB。iOS 和 tvOS 也使用 sRGB 截图，因此这些目标的像素值不会因显示器使用 Display P3 而变化。在 iPhone 上，截图不含视频画面，尽管屏幕上会显示。Android 截取的是实际渲染的窗口，包括着色器内容。`app.Screenshot("en/library")` 会把截图保存为 `.nsgo/test/screenshots/<target>/en/library.png`，在 `macos` 上即 `.nsgo/test/screenshots/macos/en/library.png`；名称可以包含空格，但不能是绝对路径或包含 `..`。`-screenshots dir` 改为保存到 `dir` 下，`dir` 是相对于当前工作目录的路径。设备日志丢失或截断了部分内容的截图会让测试失败且不会写入文件，路径与之前的截图重复也会让该测试失败。`-fps` 会在 `macos`、`windows`、`linux`、`ios_simulator` 和 `web` 上每秒记录一次性能监视器的读数，在 `android` 上只记录引擎的读数。`-env KEY=VALUE` 为测试设置环境变量，手机上的测试只能这样拿到变量。在模拟器或手机上，没有 `nsgo.yaml` 的目录的测试会安装成以该目录命名的应用，ID 是 `dev.nsgo.` 加上目录名中的字母和数字，例如 `base/textview` 的是 `dev.nsgo.textview`。在 `android` 和各模拟器上，测试以应用 ID 加 `.nsgotest` 的标识安装（App Clip 也移到这个 ID 之下），与已安装的应用并存而不覆盖它，运行结束后卸载。在 `ios` 上，测试以应用自己的 ID 安装，因为描述文件只认这个 ID，会替换 iPhone 上已安装的版本及其数据。

真机 iPhone 目标测试会保留应用的 stderr，包括测试宿主启动后的 Go panic 诊断。

在 `android` 和 `ios` 上，测试只能在 NSGo 的测试宿主中运行：Android 运行时从测试进程的标准输出读取协议，工具也要靠宿主写下的标记才能拿到测试的输出和退出码。要在这两个目标上运行的包，其测试必须链接宿主，即在某个测试文件中导入 `github.com/nsgo-dev/nsgo`（空导入即可），并在 `TestMain` 中用 `nsgotest.Main` 或 `nsgotest.MainFunc` 启动它。构建或安装之前，`nsgo test` 会检查是否链接了宿主、是否声明了 `TestMain`。如果该函数绕过宿主，Android 会报告 stdout 协议错误并提示调用 `nsgotest.Main`；宿主启动之前，日志和初始化输出应写到 stderr。像 `ui/chat` 这样的库包，在测试文件中补上这两项后即可在手机上运行，无头运行或在其他目标上运行则无需改动。Android 目标测试达到超时时，结果还会说明宿主是否写出了启动标记，并包含运行器清理日志前该测试的 `logcat` 尾部。

没有链接平台后端的包会在目标的运行时中无头运行。使用 `-target web` 时，库中的控件测试可通过这种方式在浏览器中执行。存储保留在内存中；浏览器没有文件系统，因此 `DataDir`、`CacheDir` 和 `LogsDir` 均为空。`nsgotest.MicrophoneInput` 的模拟录音器需要写入真实 WAV 文件，所以会在浏览器中跳过测试。

在 `web` 上，测试运行在工具找到的无头 Chrome、Chromium 或 Edge 中，也可以用 `NSGO_BROWSER` 指定浏览器的可执行文件。在 macOS 上，工具会优先使用已安装的 Chrome for Testing。工具最多等待 30 秒让浏览器启动，命令被取消时停止等待启动；浏览器提前退出或一直不响应时，会报告它的错误输出。

每个步骤和 `app.Settle()` 都会先等引擎完成待提交的更新，再等待连续 100 ms 没有新批次或有限动画。即使应用持续变化，整个等待也会在五秒后结束；首次构建较慢的对话框不需要测试额外投递任务或休眠。

在 Android 上，工具会在构建前和每个测试前唤醒休眠的屏幕，并关闭没有凭据的锁屏。设有 PIN、密码或图案的设备必须先解锁才能继续；错误消息会指出设备。临时的 `adb` 状态读取失败会自动重试；设备持续不可达时，目标测试会只报告一次设备丢失，而不会让其余测试全部失败。

要测量而不是检查时，用 `nsgotest.Measure()` 启动：应用运行在系统时钟上，`Advance` 会真实等待相应时长，各步骤只等待正在进行的动画停下。`app.Mark("name")` 标出此后的读数测的是什么，`app.Mark("-")` 结束标记；无论是否加 `-fps`，标记都会打印出来。

`nsgotest.ProcessMemory()` 返回进程占用的内存字节数，与平台自带工具显示的一致：macOS、iOS、tvOS 和 watchOS 上是物理占用（physical footprint），Linux 和 Android 上是常驻内存，Windows 上是工作集。平台给不出读数时（例如 Web）返回 false。在目标平台上运行的测试读的就是应用自己的进程，因此组件可以用 `nsgo test -target watchos_simulator` 检查它在手表上的开销。

NSGo 的参数要写在目录之前：`nsgo test -target web ./app`，而不是写在目录之后。目录之前的 `-failfast` 会在第一个失败的测试处停止整轮运行，并结束仍在运行的测试；在目标上则不再启动后续测试或重复。报告只包含停止前已经运行的结果。无头运行时，`--` 之后的参数交给 `go test`。在目标上运行时，`--` 之后只支持 `-short`、`-count`、`-cpu`、`-parallel`、`-failfast` 和 `-fullpath`，例如 `nsgo test -target web ./app -- -short -count=3`；其他 Go 测试参数会明确报错，包括此时应写在目录之前的 `-run` 和 `-timeout`。`-count=0` 不运行任何测试。链接 NSGo 原生宿主的测试按每个次数和 CPU 设置在新进程中重复运行，结果带 `[run N]`，截图保存在 `run-N` 子目录中，每次调用各有超时；库包保留 Go 在进程内的重复运行。

使用 `tui` 目标测试时，需要交互式终端、链接 NSGo 后端，并由 `TestMain` 调用 `nsgotest.Main`。每个进程只打开一个应用，测试步骤经过终端的编辑、焦点、鼠标和键盘路径。测试输出会暂存到终端恢复之后再打印；PNG 截图使用固定字体绘制单元格。[终端目标](building.md#terminal)

## TSX 测试

TSX 应用启用 [TSX 插件](tsx.md#tsx-插件)后，其中用 `nsgo/test` 编写的 `*.test.tsx` 文件会随 Go 测试一起运行。

`open("App.tsx", { clock: {} })` 让应用运行在手动时钟上，由 `app.clock` 推进：`app.clock.runFor(ms)` 和 `app.wait(ms)` 一样逐帧推进，如同 `Advance`；`app.clock.fastForward(ms)` 一次跳到前面，如同 `FastForward`。`clock: { time }` 让 `Date.now()` 和 `new Date()` 从 `time`（一个 `Date` 或自 1970 年起的毫秒数）开始，之后用 `app.clock.setSystemTime(time)` 修改；两者都不移动计时器。不传 `clock` 时，无头应用的时间还会在 `waitFor` 和 `waitUntil` 等待期间逐帧流逝，和在设备上一样。

`open("App.tsx", { camera: true })` 为测试环境提供相机，使 `Picker.canTakePhoto()` 返回 `true`，并让 `Picker.takePhoto` 记录到 `app.picks()`（带有 `camera: true`）并由 `app.onPick` 回答：返回单个 `PickFile` 或 `PickFile[]` 作为拍下的照片，返回 `null` 或 `[]` 表示取消，抛出错误则让 `Picker.takePhoto` 拒绝。不传 `camera: true` 时，`Picker.canTakePhoto()` 为 `false`，`Picker.takePhoto()` 会拒绝。

不写测试文件也能驱动 TSX 应用：传入它的入口，并从标准输入提供步骤，写法与 `*.test.tsx` 测试的函数体相同，`app` 即该应用：

```sh
nsgo test App.tsx < steps.ts
```
