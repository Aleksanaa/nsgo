---
title: 子母畫面
description: 在 Apple 平台、Android 和 Web 上以子母畫面播放影片，或在 iOS 上顯示你自己的檢視。
group: 平台功能
order: 72
---

## 影片

在 iOS 上，先宣告後臺播放：

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

啟用 `PictureInPicture`，保留一個 `Ref`，在 `Possible` 為 true 後從你自己的按鈕啟動：

```go
ref := &core.Ref{}
state := core.NewSignal(cx, core.PictureInPictureState{})
video := core.Video{
    Source: "asset:clip.mp4", Ref: ref,
    PictureInPicture: true, AutoPictureInPicture: true,
    OnPictureInPicture: state.Set,
}
start := ui.Button{
    Text: "畫中畫", OnPress: ref.StartPictureInPicture,
    Disabled: func() bool { return !state.Get().Possible },
}
```

- `AutoPictureInPicture` 在 iOS 或 Android 應用程式進入後臺時自動進入子母畫面。
- `OnPictureInPictureRestore` 在使用者返回時恢復播放器。
- 影片在小窗中播放時，請保持它掛載。
- 處理 `Error`：即使 `Possible` 為 true，系統也可能拒絕。

支援 iOS、tvOS、macOS、Android 和提供標準 API 的瀏覽器；其他平台 `Supported: false`。在 Web 上請在按下時啟動。

嵌入 NSGo 的 Android 宿主需要宣告 `android:supportsPictureInPicture="true"`，並把 `onPictureInPictureModeChanged` 和 `onUserLeaveHint` 轉發給 `NsgoView`。

## 你自己的檢視（iOS）

`mobile.PictureInPicture` 在小窗中顯示你自己的檢視樹，預設 320 × 180 點，比如帶應用程式繪製字幕的影片。它的 `Ref` 啟動和停止子母畫面；`OnPlay`、`OnPause` 和 `OnSkip` 接收小窗的按鈕，`PausedFunc`、`PositionFunc` 和 `DurationFunc` 描述播放狀態。網頁檢視和著色器不會顯示在其中。與影片無關的用法可能被 App Store 稽核拒絕。

用 `nsgo dev -target ios examples/pip` 體驗兩種方式。

## 測試

`nsgotest.PictureInPictureSupport(supported, possible)` 設定系統提供的能力；`app.ReportPictureInPicture` 和 `app.PictureInPictureControl` 模擬系統操作。
