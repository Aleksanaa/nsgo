---
title: 测试
description: 像用户一样测试应用，可无窗口运行，也可在原生窗口中运行。
group: 工具链
order: 56
---

## 一个测试

`nsgotest` 在没有窗口的情况下启动应用。测试按文字、角色或测试 ID 找到控件，像人一样使用它们：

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

`TestMain` 必须调用 `nsgotest.Main`，这样同样的测试才能在真实平台上运行。测试前后需要初始化和清理时，用 `MainFunc`：

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

用函数启动的应用 `nsgo.Run(func(app *core.Scope) {...})` 用 `nsgotest.StartApp` 测试。智能体也能为你[录制测试](debugging.md#录制测试)。

## 查找视图

| 选择器 | 找到 |
| --- | --- |
| `text:Save` | 显示这段文字的视图 |
| `id:save` | 视图的 `TestID` |
| `role:header Inbox` | 某个角色，带名称 |
| `label:Delete` | 无障碍标签 |
| `id:list >> text:Milk` | 在另一个匹配项内部查找 |

`app.Find` 返回唯一的匹配项，`app.Exists` 检查是否存在，`app.Texts` 列出文字。

## 步骤

- **按下与输入**：`Press`、`DoublePress`、`LongPress`、`Type`、`Clear`、`Key("mod+a")`。
- **指针**：`Hover`、`RightClick`、`Drag`、`DragTo`、`Pan`、`Pinch`、`Scroll`、`ScrollIntoView`。
- **焦点**：`Focus`，然后 `Key("Return")`。
- **菜单与提醒框**：`ChooseMenu`、`ChoosePopup`；`Alerts()` 列出提醒框，`Answer` 选择操作。未回答的提醒框会得到它的取消操作。
- **窗口**：`Surfaces()` 列出窗口、面板和托盘图标；`Surface("title:Settings")` 操作其中一个。`CloseWindow` 和 `RequestQuit` 测试关闭。
- **系统**：`OpenLinks`、`ReceiveShare`、`DropFiles`、`DragFilesOut`，以及应用发出的请求，比如 `app.Shares`。
- **游戏手柄**：`ConnectGamepad`、`SetGamepadButton` 和 `SetGamepadAxis`。
- **在应用一侧执行**：`app.Post(fn)` 在应用的 goroutine 上运行代码。

每一步都会等应用稳定、动画结束。

### 模拟

- `nsgotest.NewHTTPTransport` 在进程内应答 HTTP 请求，无窗口模式和 Web 上都能用。
- `nsgotest.Storage` 带着已保存的数据启动；`nsgotest.Environment` 设置平台、外观、设备形态等；`nsgotest.Locale` 和 `nsgotest.Idiom` 单独设置一项。
- 无窗口运行默认是手机形态；测试桌面布局请传 `nsgotest.Idiom(core.IdiomDesktop)`。

## 时间

应用运行在测试时钟上，从 2026-01-01 开始，只有测试推动时才前进。`app.Advance(d)` 在计时器到期时运行它们。`app.FastForward(d)` 直接跳过一段时间。

- 应用计时请用 `cx.Now()` 和 `cx.WallTime()`，不要用 `time.Now()`，这样测试才能推动它。
- 用 `app.WaitFor`、`WaitForGone` 或 `WaitUntil` 等待来自其他 goroutine 的工作；它们的超时是真实时间。
- `nsgotest.WallTime(t0)` 设置今天的日期，用于依赖日期的界面。
- `nsgotest.ManualFrames()` 停住动画，用 `Advance` 检查中途的状态。

## 运行测试

```sh
nsgo test
```

- `-run` 选择测试；`-failfast` 在第一个失败时停止。
- `-junit report.xml` 写出报告；`-trace` 打印每一步的更新。
- `-bench` 运行基准测试；`-json` 透传 `go test` 的输出。
- `nsgo test . ./cmd/...` 接受包路径模式；不给时测试当前目录下的全部包。
- `--` 之后的参数交给 `go test`：`nsgo test ./pkg -- -count=3`。
- 在路径前加上 `-timeout 20m` 可设置 Go 每个包的时限；`-timeout 0` 会关闭时限。省略时使用 Go 的默认值，路径后的 `-- -timeout=30m` 则优先。
- 模糊测试：`nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`。

只在应用的 goroutine 上访问 signal 和 scope；在工作 goroutine 中用 `cx.Post`。测试会发现违规。

## 在平台上运行

同样的测试可以在真实窗口中运行，使用平台自己的输入：

```sh
nsgo test -target macos
```

目标：`macos`、`windows`、`linux`、`web`、`ios`、`ios_simulator`、`tvos_simulator`、`watchos_simulator`、`android` 或 `all`。

- `app.Screenshot("en/library")` 把 PNG 保存到 `.nsgo/test/screenshots/<target>/` 下。`app.Capture()` 返回图像。
- 测试窗口不会抢走你正在使用的应用的焦点。测试需要时，`-activate` 允许它抢焦点。
- 在手机上，测试安装在你的应用旁边，结束后移除。
- `-timeout` 设置每个测试的时限，默认三分钟。
- `-env KEY=VALUE` 向测试传递环境变量，手机上也可以。
- `nsgotest.Measure()` 使用真实时钟以测量性能；`app.Mark` 标注读数，`nsgotest.ProcessMemory()` 读取内存。
- 在网页视图中，`page.SendInput(core.WebClick(...))` 发送真实的点击和按键；`Env.CanSendWebInput` 说明平台支持哪些。

NSGo 的参数要放在目录之前：`nsgo test -target web ./app`。

## 无窗口绘制

`nsgotest.Render` 不需要窗口就把画布记录的绘制转成图像，用于比较像素：

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` 在桌面上使用系统真实的文字度量。
- `GPUReadPixels` 读取 GPU 视图的像素；软件 GPU 在同一架构上结果完全一致，跨机器比较时请留出少量容差。
- `nsgotest.NoGPU()` 测试没有 GPU 时的回退。
- `nsgotest.TranslateShader` 检查着色器能为每个后端编译。

## 小组件与实时活动

`nsgotest.Widgets(true)` 记录应用发布的内容；`app.Widgets()` 读取时间线。`nsgotest.LiveActivities(true)` 记录实时活动；`app.LiveActivities()` 读取它们。传入 `false` 测试不可用的情况。

## 媒体报告

`app.Play(selector, core.VideoInfo{Duration: time.Second})` 报告视频已加载。`app.NowPlaying()` 读取应用发布到系统媒体控件的内容，`app.MediaCommand` 向它发送命令。

## TSX 测试

NSGo TSX 应用的 `*.test.tsx` 文件与 Go 测试一起运行；见 [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx)。
