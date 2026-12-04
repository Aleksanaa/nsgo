---
title: 原生代码
description: 在各个平台上调用系统 API、分发自己的库、显示自己的视图，从纯 Go 到 Objective-C、Win32、GTK、Java 和 DOM；或者把应用放进你自己的原生项目。
group: 工具链
order: 23
---

NSGo 没有自己的插件格式。写平台代码之前，先在 NSGo 的 API 中找这项服务（[平台服务](services.md)），再找能做这件事的纯 Go 库。剩下的部分放进按平台构建的文件，通过该平台的 Go 程序能接触到的途径实现：

| 平台 | 系统调用 | 你自己的库 | 你自己的视图（`core.Native`） |
| --- | --- | --- | --- |
| macOS、iOS、tvOS | purego 及其 `objc` 包 | 在 [`nsgo-natives.yaml`](native-libraries.md) 中声明的 dylib 或框架 | `NSView` 或 `UIView` |
| Windows | `syscall`、COM | 在 `nsgo-natives.yaml` 中声明的 DLL | 子窗口 |
| Linux | purego | 在 `nsgo-natives.yaml` 中声明的 `.so` | `GtkWidget` |
| Android | 经由 Java 类 | [`android.classes`](building/configuration.md#android-原生类) 中的 Java | `View` 类 |
| Web | `syscall/js`；页面的宿主模块 | 宿主模块导入的 JavaScript | DOM 元素 |
| HarmonyOS、watchOS、小程序、终端 | 只有纯 Go | — | — |

这些方式都做不到的，例如权限以外的 Android 清单条目、NSGo 不写的 Apple entitlement，就交给你自己的原生项目，把应用[嵌入](embedding.md)其中。

## 纯 Go

Go 程序在每个平台上都运行在应用的进程里，在 Android 上则运行在 Java 运行时旁边的独立进程里，两种情况都拥有应用的网络权限。只用标准库和纯 Go 包的 Go 库，无需 NSGo 知晓就能为所有平台构建；所以只要工作是协议、文件格式或编解码，就优先用这样的库。

例如 DLNA 控制端就是纯 Go：通过 UDP 组播发送 SSDP 的 `M-SEARCH` 并读取回复来查找渲染器，用基于 HTTP 的 SOAP 请求控制它们，还可以用 `net/http` 提供它们播放的媒体。仍有两条平台规则：

- 在 iOS 上，以及 macOS 15 起，用户必须允许应用访问局域网：在第一次搜索前请求 [`core.PermissionLocalNetwork`](permissions.md#本地网络)，并在 `apple.info` 的 `NSLocalNetworkUsageDescription` 中说明用途。iOS 应用发送组播还需要 Apple 的 `com.apple.developer.networking.multicast` entitlement，独立构建目前还不会写入它；嵌入宿主在自己的 target 中添加。
- Android 只在应用持有 Wi-Fi 组播锁时才把组播投递给它，而 Go 进程拿不到这把锁。`M-SEARCH` 的回复以单播到达，不需要锁；渲染器自己发出的通告则需要，可以由 Java 类获取（[Android](#android)）。

## 平台代码

把每个平台的代码放进由构建标签选中的文件，例如 `cast_darwin.go`、`cast_windows.go` 和 `cast_android.go`，对应用只暴露同一个 Go API。所有平台上的应用代码都不能使用 cgo。

应用自己的代码运行在引擎的 goroutine 上，而不是平台的主线程，所以只能在主线程调用的 API 要经由原生组件，它的工厂和方法都在主线程上运行。用 `nsgo.Run(root, nsgo.Component(name, factory))` 注册它，用 `core.Native` 显示它：`Props` 变化时到达 `SetProp`，`Ref.Command` 到达 `Command`，组件用 `NativeContext.Emit` 发出的事件到达 `OnEvent`。没有内容可显示的组件取零尺寸。各平台之间只有 `View` 返回的东西不同，gallery 的 [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) 在每个平台上各实现了一个滑块。

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### 窗口句柄

`desktop.NativeWindow(cx)` 返回系统 API 用来指代 `cx` 的视图所在窗口或面板的值，`Window.NativeHandle` 对应用持有的窗口或面板返回同样的值，在平台创建该窗口之后可用：macOS 上 `Handle` 是 `NSWindow` 的 `windowNumber`，即 ScreenCaptureKit 和 `CGWindowListCopyWindowInfo` 匹配的 `CGWindowID`，`Object` 是 `NSWindow` 本身，供原生组件在主线程上调用 AppKit；Windows 上 `Handle` 是顶层 `HWND`；X11 上是窗口的 XID，GTK 在窗口第一次显示时才创建它，所以隐藏打开的窗口在显示之前没有句柄。两者都会被追踪，所以 effect 能在句柄到达时重新运行。窗口关闭后、应用自身的作用域不在窗口里时、Wayland 上（窗口没有全局 ID）、手机和 Web 上，以及 `nsgotest` 的无头模型中，它们返回 false；无头模型里用 `App.SetWindowEnvironment` 给某个窗口设置句柄。

```go
cx.Effect(func() {
	h, ok := desktop.NativeWindow(cx) // or w.NativeHandle() for a window the app opened
	if !ok {
		return // not created yet, closed, or no handle on this platform
	}
	switch h.Kind {
	case desktop.NativeHandleAppKit:
		excluded = append(excluded, uint32(h.Handle)) // a CGWindowID for SCContentFilter
	case desktop.NativeHandleWin32:
		hwnd = h.Handle // for IGraphicsCaptureItemInterop.CreateForWindow
	case desktop.NativeHandleX11:
		parent = fmt.Sprintf("x11:%x", h.Handle) // an XDG portal's parent_window
	}
})
```

### macOS、iOS 和 tvOS

用 purego 的 `objc` 包访问 Objective-C 类；Go 程序就是应用的进程。

```go
//go:build darwin

import "github.com/ebitengine/purego/objc"

var sel = objc.RegisterName

func newLabel(cx *core.NativeContext) core.NativeComponent {
	view := objc.ID(objc.GetClass("UILabel")).Send(sel("new")) // NSTextField on macOS
	cx.SetSize(core.Size{Width: 220, Height: 28})
	return &label{view: view, cx: cx} // View returns view
}
```

NSGo 的 `apple` 包把它自己的后端所用的能力提供给这类代码，写在为 Apple 目标构建的文件里：

- `apple.NewBlock` 和 `apple.NewBlockWithCleanup` 创建 completion handler 和枚举所接收的 Objective-C block。请用它们，不要用 purego 的 `objc.NewBlock`，后者的 block 可能指向已经移动过的 Go 栈。接收它的 API 复制了 block 之后，释放返回的 block。
- `apple.OnMain` 在主线程上运行一个函数且不等待，用于只有主线程才能调用的接口，例如弹出系统选择器；应用自身的代码运行在引擎的 goroutine 上。这些函数只在主线程的 run loop 运行时执行：在运行中的应用里、在 Apple 目标上的测试里，以及在 `TestMain` 中调用 `nsgotest.Main` 或 `nsgotest.MainFunc` 的 macOS 无头测试里。[测试](testing.md)
- `apple.WithAutoreleasePool` 在一个 OS 线程上、在 autorelease pool 内运行一个函数，用于 goroutine 发起的 Objective-C 调用，例如追加捕获流送来的每一帧。

```go
//go:build darwin

handler := apple.NewBlock(func(_ objc.Block, content, err objc.ID) { /* … */ })
objc.ID(objc.GetClass("SCShareableContent")).Send(sel("getShareableContentWithCompletionHandler:"), handler)
handler.Release() // the framework copied it
apple.OnMain(func() { /* present SCContentSharingPicker */ })
```

回调需要的 target 和 delegate 用 `objc.RegisterClass` 创建。只有 Swift 才能访问的能力，用 Xcode 构建一个以 `@_cdecl` 导出 C 函数的动态框架，在某个 Go 包的 `nsgo-natives.yaml` 中把它的二进制声明在 `ios` 和 `ios_simulator` 下（macOS 则以 dylib 声明在 `macos_arm64` 下），再用 `purego.Dlopen` 从可执行文件旁的 `Frameworks` 目录加载（[原生库](native-libraries.md#打包与加载)）。

### Windows

通过 `syscall.NewLazyDLL` 调用 Win32，通过接口的虚函数表调用 COM。组件的视图是子窗口，用你自己注册的窗口类经 `CreateWindowExW` 创建，跟随其元素。你自己的 DLL 声明在 `nsgo-natives.yaml` 的 `windows_x64` 和 `windows_arm64` 下，从可执行文件旁加载。

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

用 `purego.Dlopen` 加载系统库，用 `purego.RegisterLibFunc` 绑定其函数；NSGo 自己也这样加载 GTK 4，组件的视图是 `GtkWidget` 指针。你自己的库声明在 `nsgo-natives.yaml` 的 `linux_x64` 和 `linux_arm64` 下，其 `linux` 部分列出它需要的发行版软件包（[Linux 软件包](native-libraries.md#linux-软件包)）。

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Go 程序不能直接调用 Java：Java 代码以 `View` 子类的形式接入，由 Java 运行时通过反射构建。对应 Go 组件的 `View` 返回这个类的名字。

```java
package com.example.cast;

public final class CastView extends android.view.View {
	public interface OnFoundListener { void onFound(String location); }

	public CastView(android.content.Context context) { super(context); }

	public void setOnFoundListener(OnFoundListener l) { /* keep it, call it */ }
	public void setRenderer(String location) { /* a prop */ }
	public void search(double seconds) { /* a command */ }
}
```

```go
//go:build android

type castView struct{}

func (castView) View() any           { return "com.example.cast.CastView" }
func (castView) SetProp(string, any) {}
func (castView) Command(string, any) {}
func (castView) Close()              {}
```

- 一个 prop 调用类中同名的单参数 `set` 方法：`renderer` 调用 `setRenderer`。值按 JSON 的方式传递。
- `ref.Command("search", []any{5.0})` 调用参数能接收这些实参的公开 `search` 方法。
- 类声明的每个 `setOn…Listener` 都会得到一个监听器，其回调以方法名到达 `OnEvent`，参数是一个列表：`onFound` 带来 `[]any{location}`。
- 类要有接收 `Context` 的公开构造函数，并且只在其元素位于树中时存在。

用 D8（`--min-api 28`）把这个类和它用到的 Java 库编译成 `.dex` 或 DEX JAR，列在 `nsgo.yaml` 的 `android.classes` 中；运行时之外还需要的清单权限列在 `android.permissions` 中。运行时已经声明了组播锁所需的 `CHANGE_WIFI_MULTICAST_STATE`。准备 DEX 需要 Android 工具链，构建应用则不需要。

```yaml
android:
  classes: [java/cast.jar]
```

[Android 原生示例](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native)展示了一个带 Go prop 的类。

### Web

应用是页面中的 WebAssembly，所以 `syscall/js` 能访问浏览器的 API，组件的视图是 DOM 元素。你自己的 JavaScript 放进 `nsgo.yaml` 的 `web.host` 指定的模块：它的 `createHost(player)` 返回回应 `cx.CallHost` 和 `cx.PostHost` 的宿主，和嵌入应用的页面一样（[嵌入](embedding.md#web)）。

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS、watchOS、小程序和终端

这些平台不承载应用自己的原生组件，也不加载应用声明的库：NSGo 的 API 没有覆盖的能力在这里只能用纯 Go。小程序的 `core.Native` 通过 `OnError` 报告 `errors.ErrUnsupported`。

## 围绕应用的原生项目

当应用需要独立构建无法声明的东西时，用 `-embed` 构建它，放进你自己的 Xcode、Gradle 或 Go 项目，或者网页。宿主用自己的语言编写原生代码，为每个视图注册原生组件，并通过[宿主通道](embedding.md#宿主通道)回应应用：`cx.CallHost` 和 `cx.PostHost` 调用宿主的处理函数，`cx.OnHostEvent` 接收宿主发来的事件。[嵌入](embedding.md)一页展示了每种宿主。
