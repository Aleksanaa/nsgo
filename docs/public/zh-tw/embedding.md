---
title: 嵌入
description: 把 NSGo 應用程式放進你自己的 iOS、tvOS、Android、桌面或 Web 應用程式中。
group: 建置與發佈
order: 88
---

嵌入讓現有應用程式一次遷移一個介面到 NSGo。每個檢視執行一份獨立的應用程式，有自己的狀態。

## 建置可嵌入的應用程式

可嵌入的應用程式就是普通應用程式，用 `-embed` 建置：

```sh
nsgo build -embed -target ios examples/embedded
nsgo build -embed -target tvos examples/embedded
nsgo build -embed -target android_arm64 examples/embedded
nsgo build -target web examples/embedded
```

iOS 和 tvOS 得到 `<Name>.xcframework` 和 `<Name>Resources`，Android 得到 `<Name>.aar`，Web 得到帶 `nsgo.json` 的目錄。`examples/embed-ios`、`embed-android`、`embed-desktop` 和 `embed-web` 展示了各種宿主。

## iOS 與 tvOS

1. 把 framework 作為靜態程式庫新增（不嵌入），把資源目錄作為資料夾引用新增。
2. 啟動時呼叫一次 `NSGoStart()`。
3. 顯示一個 `NSGoView`：

```swift
import Embedded
import UIKit

@main
final class AppDelegate: UIResponder, UIApplicationDelegate {
	func application(_ app: UIApplication, didFinishLaunchingWithOptions: [UIApplication.LaunchOptionsKey: Any]?) -> Bool {
		NSGoStart()
		return true
	}
}

let view = NSGoView(frame: .zero)
view.params = ["user": "Ada"]              // cx.HostParams()
view.dataDirectory = documents.path        // 儲存所在的位置
view.localeIdentifier = "de-CH"            // 替換系統語言
view.setFontScale(1.3)
view.overrideUserInterfaceStyle = .dark
view.tokens = ["accent": "#cf222e"]        // 覆蓋應用主題
view.handle("time") { _, reply in reply(Date().description, nil) }
view.send("message", ["text": "Hello"])    // cx.OnHostEvent("message", …)
view.onOpenURL = { url in router.open(url) }
view.onError = { message in log(message) }
view.register(component: "host.badge") { context in Badge(context) }
```

- `params`、`dataDirectory` 等啟動參數要在檢視加入視窗前設定。
- 宿主的隱私清單需要宣告 NSGo 使用的 API：`CA92.1`、`C617.1` 和 `35F9.1`（`-dynamic` framework 自帶宣告）。
- 使用 `base/terminal` 的應用程式還需要 `GhosttyVT.xcframework`，選擇 **Embed & Sign**。

## Android

新增 AAR，並保持原生函式庫解壓：

```kotlin
implementation(files("libs/Embedded.aar"))

android { packaging { jniLibs { useLegacyPackaging = true } } }
```

在程式碼或版面配置中建立 `NsgoView`。每個檢視在第一次獲得尺寸時啟動應用程式；`stop()` 結束它。

```java
NsgoView app = new NsgoView(context);
app.setParams(Map.of("user", "Ada"));
app.setStorageDirectory(dir);
app.setLocale(Locale.forLanguageTag("de-CH"));
app.setFontScale(1.3f);
app.setAppearance(NsgoView.APPEARANCE_DARK);
app.setTokens(Map.of("accent", "#cf222e"), null);
app.handle("time", (data, reply) -> reply.resolve(now()));
app.handle("tapped", (data, reply) -> status.setText("tapped " + ((Map<?, ?>) data).get("count")));
app.setOpenUrlHandler(url -> router.open(url));
app.setErrorListener(message -> log(message));
app.registerComponent("host.badge", Badge::new);
```

把 Activity 的結果轉發給每個檢視，並在 Activity 中處理配置變化，避免應用程式重啟：

```java
@Override
protected void onActivityResult(int request, int result, Intent data) {
	super.onActivityResult(request, result, data);
	for (NsgoView app : apps) app.activityResult(request, result, data);
}
```

- 要讓檢視離開螢幕而應用程式繼續執行，把它連線到 `NsgoEngine`：

```java
NsgoEngine engine = new NsgoEngine(context.getApplicationContext());
app.attachToEngine(engine);
// 移走檢視前：
app.detachFromEngine();
// 稍後複用同一個檢視：
app.attachToEngine(engine);
// 宿主結束應用時：
engine.destroy();
```

- `setBackgroundVideoPlaybackEnabled(true)` 配合你自己的 `mediaPlayback` 服務，讓 `core.Video` 在後臺繼續播放。
- 要檢查 Google Play 更新，新增 `com.google.android.play:app-update:2.1.0` 並保留它的類（[規則](https://github.com/nsgo-dev/nsgo/blob/main/internal/platform/android/runtime/play-review.pro)）。
- 要使用登入會話，在 Activity 上宣告回呼 scheme，並把它的連結轉發給 `view.openLink`。

## 桌面

Go 宿主把每個檢視的 `Handle` 放進自己的視窗：

```go
channel := core.NewHost()
channel.SetParams(map[string]any{"user": "Ada"})
channel.Handle("time", func(c *core.HostCall) { c.Resolve(time.Now().Format("15:04:05")) })
channel.HandleOpenURL(func(url string, answer func(bool)) {
	answer(strings.HasPrefix(url, "https://example.com/orders/"))
})

view := nsgo.NewView(app.Root, nsgo.HostChannel(channel), nsgo.DataDir(dataDir))
defer view.Close()

view.SetTokens(core.Tokens{Values: map[string]string{"accent": "#cf222e"}})
view.SetLocale("de-CH")
view.SetFontScale(1.3)
view.SetAppearance(core.AppearanceDark)
handle := view.Handle() // NSView、GtkWidget 或子視窗
```

## Web

頁面把應用程式掛載到一個元素中，並充當它的宿主：

```html
<div id="app"></div>
<script type="module">
const url = new URL("./Embedded-0.1.0-web/nsgo.json", location.href);
const config = await (await fetch(url)).json();
const { mount } = await import(new URL(config.loader, url));

const player = await mount(document.getElementById("app"), url.href, {
	config,
	params: { user: "Ada" },
	host: {
		call(name) {
			if (name === "time") return new Date().toLocaleTimeString();
			throw new Error(`no host function ${name}`);
		},
		post(name, data) { console.log(name, data); },
		openURL(url) { return url.startsWith("https://example.com/orders/"); },
	},
});
player.hostEvent("message", { text: "來自頁面的問候" });
</script>
```

- 沒有 `host` 選項時，載入器使用 `web.host` 指定的模組：

```yaml
web:
  host: host.js
```

- `appearance`、`locale` 和 `fontScale` 替代瀏覽器的設定；播放器的 setter 之後可以修改它們。
- `onProgress` 替換載入進度條。
- 儲存屬於頁面所在的源。應用程式不會變更頁面的歷史記錄和標題。

## 宿主通道

`core.Host` 是每個宿主都實現的約定。值以 JSON 的方式傳遞。

- `cx.HostParams()` 讀取啟動參數。
- `cx.OnHostEvent` 接收宿主傳送的事件。
- `cx.CallHost` 呼叫宿主的處理函式並得到答覆；`cx.PostHost` 呼叫但不需要答覆。
- `Host.HandleOpenURL` 先看到 `cx.OpenURL`，並決定系統是否開啟它。

## 原生元件

`core.Native` 顯示由宿主建立的檢視：

```go
core.Native{
	Component: "host.badge",
	PropsFunc: func() map[string]any { return map[string]any{"count": count.Get()} },
	OnEvent:   func(name string, data any) { if name == "tap" { count.Set(0) } },
	Style:     core.Style{MinWidth: core.Pt(120), MinHeight: core.Pt(28)},
}
```

在 iOS 上用 `register(component:)` 註冊，Android 上用 `registerComponent`，桌面上用 `nsgo.Component`。Web 沒有原生元件。

## 設定

`tokens` 按角色覆蓋主題顏色，比如 `accent`。宿主還設定語言、文字大小、外觀和資料目錄，並接收錯誤。panic 只會停止那個檢視的應用程式；新建一個檢視即可重啟。`-embed` 不生成視窗、選單或托盤圖示：這些屬於宿主。
