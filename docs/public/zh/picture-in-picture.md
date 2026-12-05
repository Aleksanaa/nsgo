---
title: 画中画
description: 在 Apple 平台、Android 和 Web 上以画中画播放视频，或在 iOS 上显示你自己的视图。
group: 平台功能
order: 72
---

## 视频

在 iOS 上，先声明后台播放：

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

启用 `PictureInPicture`，保留一个 `Ref`，在 `Possible` 为 true 后从你自己的按钮启动：

```go
ref := &core.Ref{}
state := core.NewSignal(cx, core.PictureInPictureState{})
video := core.Video{
    Source: "asset:clip.mp4", Ref: ref,
    PictureInPicture: true, AutoPictureInPicture: true,
    OnPictureInPicture: state.Set,
}
start := ui.Button{
    Text: "画中画", OnPress: ref.StartPictureInPicture,
    Disabled: func() bool { return !state.Get().Possible },
}
```

- `AutoPictureInPicture` 在 iOS 或 Android 应用进入后台时自动进入画中画。
- `OnPictureInPictureRestore` 在用户返回时恢复播放器。
- 视频在小窗中播放时，请保持它挂载。
- 处理 `Error`：即使 `Possible` 为 true，系统也可能拒绝。

支持 iOS、tvOS、macOS、Android 和提供标准 API 的浏览器；其他平台 `Supported: false`。在 Web 上请在按下时启动。

嵌入 NSGo 的 Android 宿主需要声明 `android:supportsPictureInPicture="true"`，并把 `onPictureInPictureModeChanged` 和 `onUserLeaveHint` 转发给 `NsgoView`。

## 你自己的视图（iOS）

`mobile.PictureInPicture` 在小窗中显示你自己的视图树，默认 320 × 180 点，比如带应用绘制字幕的视频。它的 `Ref` 启动和停止画中画；`OnPlay`、`OnPause` 和 `OnSkip` 接收小窗的按钮，`PausedFunc`、`PositionFunc` 和 `DurationFunc` 描述播放状态。网页视图和着色器不会显示在其中。与视频无关的用法可能被 App Store 审核拒绝。

用 `nsgo dev -target ios examples/pip` 体验两种方式。

## 测试

`nsgotest.PictureInPictureSupport(supported, possible)` 设置系统提供的能力；`app.ReportPictureInPicture` 和 `app.PictureInPictureControl` 模拟系统操作。
