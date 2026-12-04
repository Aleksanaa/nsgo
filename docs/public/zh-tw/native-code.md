---
title: 原生程式碼
description: 在各個平台上呼叫系統 API、隨附自己的函式庫、顯示自己的視圖，從純 Go 到 Objective-C、Win32、GTK、Java 和 DOM；或者把應用程式放進你自己的原生專案。
group: 工具鏈
order: 23
---

NSGo 沒有自己的外掛格式。撰寫平台程式碼之前，先在 NSGo 的 API 中找這項服務（[平台服務](services.md)），再找能做這件事的純 Go 函式庫。剩下的部分放進依平台建置的檔案，透過該平台的 Go 程式能觸及的途徑實作：

| 平台 | 系統呼叫 | 你自己的函式庫 | 你自己的視圖（`core.Native`） |
| --- | --- | --- | --- |
| macOS、iOS、tvOS | purego 及其 `objc` 套件 | 在 [`nsgo-natives.yaml`](native-libraries.md) 中宣告的 dylib 或框架 | `NSView` 或 `UIView` |
| Windows | `syscall`、COM | 在 `nsgo-natives.yaml` 中宣告的 DLL | 子視窗 |
| Linux | purego | 在 `nsgo-natives.yaml` 中宣告的 `.so` | `GtkWidget` |
| Android | 經由 Java 類別 | [`android.classes`](building/configuration.md#android-原生類別) 中的 Java | `View` 類別 |
| 網頁 | `syscall/js`；頁面的宿主模組 | 宿主模組匯入的 JavaScript | DOM 元素 |
| HarmonyOS、watchOS、小程式、終端機 | 只有純 Go | — | — |

這些方式都做不到的，例如權限以外的 Android 資訊清單項目、NSGo 不寫入的 Apple entitlement，就交給你自己的原生專案，把應用程式[嵌入](embedding.md)其中。

## 純 Go

Go 程式在每個平台上都在應用程式的行程裡執行，在 Android 上則在 Java 執行環境旁的獨立行程裡執行，兩種情況都擁有應用程式的網路權限。只使用標準函式庫和純 Go 套件的 Go 函式庫，不需要 NSGo 知道就能為所有平台建置；所以只要工作是協定、檔案格式或編解碼，就優先使用這樣的函式庫。

例如 DLNA 控制端就是純 Go：透過 UDP 群播送出 SSDP 的 `M-SEARCH` 並讀取回應來尋找渲染器，用基於 HTTP 的 SOAP 請求控制它們，還可以用 `net/http` 提供它們播放的媒體。仍有兩條平台規則：

- 在 iOS 上，以及 macOS 15 起，使用者必須允許應用程式存取區域網路：在第一次搜尋前請求 [`core.PermissionLocalNetwork`](permissions.md)，並在 `apple.info` 的 `NSLocalNetworkUsageDescription` 中說明用途。iOS 應用程式送出群播還需要 Apple 的 `com.apple.developer.networking.multicast` entitlement，獨立建置目前還不會寫入它；嵌入宿主在自己的 target 中加入。
- Android 只在應用程式持有 Wi-Fi 群播鎖時才把群播送給它，而 Go 行程拿不到這把鎖。`M-SEARCH` 的回應以單播抵達，不需要鎖；渲染器自己發出的通告則需要，可以由 Java 類別取得（[Android](#android)）。

## 平台程式碼

把每個平台的程式碼放進由建置標籤選取的檔案，例如 `cast_darwin.go`、`cast_windows.go` 和 `cast_android.go`，對應用程式只提供同一個 Go API。所有平台上的應用程式程式碼都不能使用 cgo。

應用程式自己的程式碼在引擎的 goroutine 上執行，而不是平台的主執行緒，所以只能在主執行緒呼叫的 API 要經由原生元件，它的工廠和方法都在主執行緒上執行。用 `nsgo.Run(root, nsgo.Component(name, factory))` 註冊它，用 `core.Native` 顯示它：`Props` 變化時到達 `SetProp`，`Ref.Command` 到達 `Command`，元件用 `NativeContext.Emit` 送出的事件到達 `OnEvent`。沒有內容可顯示的元件取零尺寸。各平台之間只有 `View` 回傳的東西不同，gallery 的 [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) 在每個平台上各實作了一個滑桿。

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS、iOS 和 tvOS

用 purego 的 `objc` 套件存取 Objective-C 類別；Go 程式就是應用程式的行程。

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

回呼需要的 target 和 delegate 用 `objc.RegisterClass` 建立。只有 Swift 才能存取的能力，用 Xcode 建置一個以 `@_cdecl` 匯出 C 函式的動態框架，在某個 Go 套件的 `nsgo-natives.yaml` 中把它的二進位檔宣告在 `ios` 和 `ios_simulator` 下（macOS 則以 dylib 宣告在 `macos_arm64` 下），再用 `purego.Dlopen` 從執行檔旁的 `Frameworks` 目錄載入（[原生函式庫](native-libraries.md#打包與載入)）。

### Windows

透過 `syscall.NewLazyDLL` 呼叫 Win32，透過介面的虛擬函式表呼叫 COM。元件的視圖是子視窗，用你自己註冊的視窗類別經 `CreateWindowExW` 建立，跟隨其元素。你自己的 DLL 宣告在 `nsgo-natives.yaml` 的 `windows_x64` 和 `windows_arm64` 下，從執行檔旁載入。

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

用 `purego.Dlopen` 載入系統函式庫，用 `purego.RegisterLibFunc` 繫結其函式；NSGo 自己也這樣載入 GTK 4，元件的視圖是 `GtkWidget` 指標。你自己的函式庫宣告在 `nsgo-natives.yaml` 的 `linux_x64` 和 `linux_arm64` 下，其 `linux` 部分列出它需要的發行版套件（[Linux 套件](native-libraries.md#linux-套件)）。

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Go 程式不能直接呼叫 Java：Java 程式碼以 `View` 子類別的形式接入，由 Java 執行環境透過反射建構。對應 Go 元件的 `View` 回傳這個類別的名稱。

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

- 一個 prop 呼叫類別中同名的單參數 `set` 方法：`renderer` 呼叫 `setRenderer`。值依 JSON 的方式傳遞。
- `ref.Command("search", []any{5.0})` 呼叫參數能接收這些引數的公開 `search` 方法。
- 類別宣告的每個 `setOn…Listener` 都會得到一個監聽器，其回呼以方法名稱到達 `OnEvent`，引數是一個列表：`onFound` 帶來 `[]any{location}`。
- 類別要有接收 `Context` 的公開建構子，並且只在其元素位於樹中時存在。

用 D8（`--min-api 28`）把這個類別和它用到的 Java 函式庫編譯成 `.dex` 或 DEX JAR，列在 `nsgo.yaml` 的 `android.classes` 中；執行環境之外還需要的資訊清單權限列在 `android.permissions` 中。執行環境已經宣告了群播鎖所需的 `CHANGE_WIFI_MULTICAST_STATE`。準備 DEX 需要 Android 工具鏈，建置應用程式則不需要。

```yaml
android:
  classes: [java/cast.jar]
```

[Android 原生範例](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native)展示了一個帶 Go prop 的類別。

### 網頁

應用程式是頁面中的 WebAssembly，所以 `syscall/js` 能存取瀏覽器的 API，元件的視圖是 DOM 元素。你自己的 JavaScript 放進 `nsgo.yaml` 的 `web.host` 指定的模組：它的 `createHost(player)` 回傳回應 `cx.CallHost` 和 `cx.PostHost` 的宿主，和嵌入應用程式的頁面一樣（[嵌入](embedding.md#網頁)）。

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS、watchOS、小程式和終端機

這些平台不承載應用程式自己的原生元件，也不載入應用程式宣告的函式庫：NSGo 的 API 沒有涵蓋的能力在這裡只能用純 Go。小程式的 `core.Native` 透過 `OnError` 回報 `errors.ErrUnsupported`。

## 圍繞應用程式的原生專案

當應用程式需要獨立建置無法宣告的東西時，用 `-embed` 建置它，放進你自己的 Xcode、Gradle 或 Go 專案，或者網頁。宿主用自己的語言撰寫原生程式碼，為每個視圖註冊原生元件，並透過[宿主通道](embedding.md#宿主通道)回應應用程式：`cx.CallHost` 和 `cx.PostHost` 呼叫宿主的處理函式，`cx.OnHostEvent` 接收宿主送來的事件。[嵌入](embedding.md)一頁展示了每種宿主。
