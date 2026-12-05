---
title: Picture in Picture
description: Play video in Picture in Picture on Apple platforms, Android and the web, or show your own view on iOS.
group: Platform features
order: 72
---

## A video

On iOS, declare background playback first:

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

Enable `PictureInPicture`, keep a `Ref`, and start it from your own button once `Possible` is true:

```go
ref := &core.Ref{}
state := core.NewSignal(cx, core.PictureInPictureState{})
video := core.Video{
    Source: "asset:clip.mp4", Ref: ref,
    PictureInPicture: true, AutoPictureInPicture: true,
    OnPictureInPicture: state.Set,
}
start := ui.Button{
    Text: "Picture in Picture", OnPress: ref.StartPictureInPicture,
    Disabled: func() bool { return !state.Get().Possible },
}
```

- `AutoPictureInPicture` enters it when an iOS or Android app goes to the background.
- `OnPictureInPictureRestore` brings the player back when the user returns.
- Keep the video mounted while it plays in the window.
- Handle `Error`: the system can refuse even when `Possible` was true.

It works on iOS, tvOS, macOS, Android and browsers with the standard API; `Supported: false` elsewhere. On the web, start it from a press.

An Android host that embeds NSGo declares `android:supportsPictureInPicture="true"` and forwards `onPictureInPictureModeChanged` and `onUserLeaveHint` to `NsgoView`.

## Your own view, on iOS

`mobile.PictureInPicture` shows a tree of your own in the window, 320 × 180 points by default, such as a video with captions drawn by the app. Its `Ref` starts and stops it; `OnPlay`, `OnPause` and `OnSkip` deliver the window's buttons, and `PausedFunc`, `PositionFunc` and `DurationFunc` describe playback. Web views and shaders do not show there. App Store review may reject uses unrelated to video.

Try both with `nsgo dev -target ios examples/pip`.

## Testing

`nsgotest.PictureInPictureSupport(supported, possible)` sets what the system offers; `app.ReportPictureInPicture` and `app.PictureInPictureControl` act as the system.
