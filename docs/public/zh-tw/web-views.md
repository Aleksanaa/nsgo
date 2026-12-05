---
title: 網頁檢視、影片與相機
description: 在應用程式內顯示網頁、播放影片和預覽相機畫面。
group: 核心概念
order: 25
---

## 網頁檢視

`core.WebView` 顯示網頁或 HTML。

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- 繫結 `core.Ref` 後可以呼叫 `Load`、`Reload`、`GoBack`、`GoForward` 和 `Evaluate`。
- `OnNavigationStateChange` 報告 URL、標題和歷史記錄。
- `UserAgent` 替換使用者代理；`UserAgentSuffix` 在後面追加。
- `InjectedJavaScriptBeforeContent` 在頁面自己的指令碼之前執行指令碼。

tvOS 和小程式沒有網頁檢視：那裡 `cx.Env().HasWebView()` 為 false，檢視會透過 `OnError` 報錯。在這些目標上請顯示別的內容。

### 權限與限制

- **相機和麥克風**：把 `Media` 設為 `core.WebCamera`、`core.WebMicrophone` 或兩者，並在 `nsgo.yaml` 中宣告權限（[系統權限](permissions.md)）。
- **頁面能載入什麼**：`Subresources` 限制指令碼、圖片和請求，比如對不是你寫的 HTML 用 `&core.WebSubresources{Schemes: []string{"data"}}`。
- **彈窗**：`OnOpenWindow` 接收新視窗請求，由你開啟 URL 或忽略。
- **下載**：`OnDownload` 把檔案儲存到應用程式的資料目錄；沒有它時下載會被取消。
- **聲音**：`Muted` 讓頁面靜音。
- **手機版面配置**：`Mobile` 在桌面上以手機的方式顯示頁面。

## 影片

`core.Video` 用平台的播放器播放檔案或 URL。

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`、`Rate` 和 `Muted` 控制播放，它們的 `Func` 形式跟隨 訊號。`OnPlay` 和 `OnPause` 報告內建控制項的操作，請據此同步你的狀態。
- `OnLoad` 給出 `VideoInfo`，比如能否調節倍速。
- `Headers` 在 Android、Apple 平台和 Linux 上傳送 HTTP 請求頭，比如 `Referer`。
- `AudioSource` 在 Apple 平台上從單獨的檔案播放聲音。
- 透明影片：Apple 平台用帶 alpha 的 HEVC，Linux 和支援的瀏覽器用帶 alpha 的 VP9 WebM。保不住 alpha 時，`OnError` 收到 `Reason` 為 `core.MediaErrorAlphaUnsupported` 的 `*core.MediaError`。

在 Linux 上，影片需要 GStreamer 外掛，倍速需要 `scaletempo`，HTTP 需要 `souphttpsrc`。

## 相機預覽

`core.CameraPreview` 在 macOS 上把即時相機畫面放進你的版面配置。

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` 從 `cx.Env().Cameras()` 中選擇相機；留空表示預設相機。
- 首次顯示時會請求相機權限，需要 `apple.info` 中的 `NSCameraUsageDescription`。被拒絕時 `OnError` 收到 `core.CodeDenied`。
- `cx.Env().CanPreviewCamera()` 說明平台是否支援。
