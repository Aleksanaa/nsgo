---
title: 화면 속 화면
description: Apple 플랫폼, Android, 웹에서 화면 속 화면으로 비디오를 재생하고, iOS에서는 직접 만든 뷰를 보여 줍니다.
group: 플랫폼 기능
order: 72
---

## 비디오

iOS에서는 먼저 백그라운드 재생을 선언합니다.

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

`PictureInPicture`를 켜고 `Ref`를 두고, `Possible`이 true가 되면 직접 만든 버튼에서 시작합니다.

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

- `AutoPictureInPicture`는 iOS나 Android 앱이 백그라운드로 가면 자동으로 시작합니다.
- `OnPictureInPictureRestore`는 사용자가 돌아오면 플레이어를 되돌립니다.
- 작은 창에서 재생하는 동안 비디오를 마운트해 두세요.
- `Error`를 처리하세요. `Possible`이 true여도 시스템이 거부할 수 있습니다.

iOS, tvOS, macOS, Android, 표준 API가 있는 브라우저에서 동작하며, 그 밖에서는 `Supported: false`입니다. 웹에서는 누를 때 시작하세요.

NSGo를 임베드한 Android 호스트는 `android:supportsPictureInPicture="true"`를 선언하고, `onPictureInPictureModeChanged`와 `onUserLeaveHint`를 `NsgoView`로 전달합니다.

## 직접 만든 뷰(iOS)

`mobile.PictureInPicture`는 작은 창에 직접 만든 뷰 트리(기본 320 × 180포인트)를 보여 줍니다. 앱이 자막을 그리는 비디오 등입니다. `Ref`로 시작과 멈춤을 하고, `OnPlay`, `OnPause`, `OnSkip`이 작은 창의 버튼을 받으며, `PausedFunc`, `PositionFunc`, `DurationFunc`가 재생 상태를 알려 줍니다. 웹 뷰와 셰이더는 거기에 보이지 않습니다. 비디오와 관계없는 사용은 App Store 심사에서 거절될 수 있습니다.

`nsgo dev -target ios examples/pip`로 둘 다 해 보세요.

## 테스트

`nsgotest.PictureInPictureSupport(supported, possible)`로 시스템 지원을 정하고, `app.ReportPictureInPicture`와 `app.PictureInPictureControl`로 시스템 동작을 흉내 냅니다.
