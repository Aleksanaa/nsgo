---
title: Web view, video và camera
description: Hiển thị trang web, phát video và xem trước camera ngay trong ứng dụng.
group: Khái niệm cốt lõi
order: 25
---

## Web view

`core.WebView` hiển thị trang web hoặc HTML.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- Gắn một `core.Ref` để gọi `Load`, `Reload`, `GoBack`, `GoForward` và `Evaluate`.
- `OnNavigationStateChange` báo URL, tiêu đề và lịch sử.
- `UserAgent` thay user agent; `UserAgentSuffix` nối thêm vào nó.
- `InjectedJavaScriptBeforeContent` chạy script trước script của trang.

tvOS và mini program không có web view: ở đó `cx.Env().HasWebView()` là false, và view báo lỗi qua `OnError`. Hãy hiển thị thứ khác trên các target này.

### Quyền và giới hạn

- **Camera và micro**: đặt `Media` thành `core.WebCamera`, `core.WebMicrophone` hoặc cả hai, và khai báo quyền trong `nsgo.yaml` ([quyền](permissions.md)).
- **Trang được tải gì**: `Subresources` hạn chế script, ảnh và yêu cầu, như `&core.WebSubresources{Schemes: []string{"data"}}` cho HTML không do bạn viết.
- **Popup**: `OnOpenWindow` nhận yêu cầu mở cửa sổ mới; tự mở URL hoặc bỏ qua.
- **Tải xuống**: `OnDownload` lưu tệp vào thư mục dữ liệu của ứng dụng; thiếu nó, việc tải xuống bị hủy.
- **Âm thanh**: `Muted` tắt tiếng trang.
- **Bố cục điện thoại**: `Mobile` hiển thị trang như trên điện thoại, trên máy tính.

## Video

`core.Video` phát tệp hoặc URL trong trình phát của nền tảng.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate` và `Muted` điều khiển phát; dạng `Func` của chúng theo signal. `OnPlay` và `OnPause` báo các nút điều khiển sẵn có, nên hãy giữ trạng thái của bạn đồng bộ.
- `OnLoad` cho `VideoInfo`, như tốc độ có đổi được không.
- `Headers` gửi header HTTP, như `Referer`, trên Android, nền tảng Apple và Linux.
- `AudioSource` phát âm thanh từ tệp riêng trên nền tảng Apple.
- Video trong suốt dùng được với HEVC alpha trên nền tảng Apple, WebM VP9 alpha trên Linux và trình duyệt hỗ trợ. Nơi không giữ được alpha, `OnError` nhận `*core.MediaError` với `core.MediaErrorAlphaUnsupported`.

Trên Linux, video cần plug-in của GStreamer, gồm `scaletempo` để đổi tốc độ và `souphttpsrc` cho HTTP.

## Xem trước camera

`core.CameraPreview` hiển thị camera trực tiếp trong bố cục của bạn, trên macOS.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` chọn một trong `cx.Env().Cameras()`; để trống nghĩa là camera mặc định.
- Lần đầu nó xin quyền camera, cần `NSCameraUsageDescription` trong `apple.info`. Bị từ chối thì `OnError` nhận `core.CodeDenied`.
- `cx.Env().CanPreviewCamera()` cho biết nền tảng có hỗ trợ không.
