---
title: Hình trong hình
description: Phát video ở chế độ hình trong hình trên nền tảng Apple, Android và web, hoặc hiển thị view riêng trên iOS.
group: Tính năng nền tảng
order: 72
---

## Một video

Trên iOS, khai báo phát ở nền trước:

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

Bật `PictureInPicture`, giữ một `Ref`, và bắt đầu từ nút của bạn khi `Possible` là true:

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

- `AutoPictureInPicture` vào chế độ này khi ứng dụng iOS hoặc Android chuyển xuống nền.
- `OnPictureInPictureRestore` đưa trình phát trở lại khi người dùng quay về.
- Giữ video được gắn khi nó đang phát trong cửa sổ.
- Xử lý `Error`: hệ thống có thể từ chối kể cả khi `Possible` là true.

Nó hoạt động trên iOS, tvOS, macOS, Android và trình duyệt có API chuẩn; ở nơi khác là `Supported: false`. Trên web, bắt đầu từ một lần nhấn.

Host Android nhúng NSGo khai báo `android:supportsPictureInPicture="true"` và chuyển tiếp `onPictureInPictureModeChanged` và `onUserLeaveHint` tới `NsgoView`.

## View riêng, trên iOS

`mobile.PictureInPicture` hiển thị một cây của riêng bạn trong cửa sổ, mặc định 320 × 180 point, như video kèm phụ đề do ứng dụng vẽ. `Ref` của nó bắt đầu và dừng; `OnPlay`, `OnPause` và `OnSkip` chuyển các nút của cửa sổ, và `PausedFunc`, `PositionFunc` và `DurationFunc` mô tả việc phát. Web view và shader không hiện ở đó. Khâu duyệt của App Store có thể từ chối các cách dùng không liên quan đến video.

Thử cả hai với `nsgo dev -target ios examples/pip`.

## Kiểm thử

`nsgotest.PictureInPictureSupport(supported, possible)` đặt những gì hệ thống cung cấp; `app.ReportPictureInPicture` và `app.PictureInPictureControl` đóng vai hệ thống.
