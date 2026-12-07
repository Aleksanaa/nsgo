---
title: Kiểm thử
description: Kiểm thử ứng dụng theo cách người dùng sử dụng, không cửa sổ hoặc trong cửa sổ native.
group: Bộ công cụ
order: 56
---

## Một bài kiểm thử

`nsgotest` khởi động ứng dụng không cửa sổ. Bài kiểm thử tìm điều khiển theo văn bản, vai trò hoặc test ID và dùng chúng như một người:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

`TestMain` phải gọi `nsgotest.Main`, để cùng bài kiểm thử chạy được trên nền tảng thật. Để chuẩn bị và dọn dẹp quanh các bài kiểm thử, dùng `MainFunc`:

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

Ứng dụng khởi động bằng một hàm, `nsgo.Run(func(app *core.Scope) {...})`, được kiểm thử bằng `nsgotest.StartApp`. Agent cũng có thể [ghi một bài kiểm thử](debugging.md#ghi-một-bài-kiểm-thử) cho bạn.

## Tìm view

| Selector | Tìm |
| --- | --- |
| `text:Save` | View hiển thị văn bản đó |
| `id:save` | `TestID` của view |
| `role:header Inbox` | Một vai trò, kèm tên |
| `label:Delete` | Nhãn trợ năng |
| `id:list >> text:Milk` | Kết quả khớp bên trong một kết quả khác |

`app.Find` trả về kết quả khớp duy nhất, `app.Exists` kiểm tra, và `app.Texts` liệt kê văn bản.

## Các bước

- **Nhấn và gõ**: `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **Con trỏ**: `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **Focus**: `Focus`, rồi `Key("Return")`.
- **Menu và cảnh báo**: `ChooseMenu`, `ChoosePopup`; `Alerts()` liệt kê cảnh báo và `Answer` chọn hành động. Cảnh báo không được trả lời nhận hành động hủy.
- **Cửa sổ**: `Surfaces()` liệt kê cửa sổ, panel và icon khay; `Surface("title:Settings")` thao tác trên một cái. `CloseWindow` và `RequestQuit` kiểm thử việc đóng.
- **Hệ thống**: `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut`, và các yêu cầu ứng dụng đã gửi, như `app.Shares`.
- **Tay cầm game**: `ConnectGamepad`, `SetGamepadButton` và `SetGamepadAxis`.
- **Từ phía ứng dụng**: `app.Post(fn)` chạy mã trên goroutine của ứng dụng.

Mỗi bước chờ đến khi ứng dụng ổn định và hoạt ảnh kết thúc.

### Giả lập

- `nsgotest.NewHTTPTransport` trả lời yêu cầu HTTP ngay trong tiến trình, không cửa sổ và trên web.
- `nsgotest.Storage` khởi động với dữ liệu đã lưu; `nsgotest.Environment` đặt nền tảng, chế độ hiển thị, idiom và hơn nữa; `nsgotest.Locale` và `nsgotest.Idiom` đặt một thứ.
- Chạy không cửa sổ dùng idiom điện thoại; truyền `nsgotest.Idiom(core.IdiomDesktop)` cho bố cục máy tính.

## Thời gian

Ứng dụng chạy trên đồng hồ kiểm thử bắt đầu từ 2026-01-01 và chỉ chạy khi bài kiểm thử cho nó chạy. `app.Advance(d)` chạy các bộ hẹn giờ khi đến hạn. `app.FastForward(d)` nhảy tới trước.

- Lấy thời gian trong ứng dụng bằng `cx.Now()` và `cx.WallTime()`, không dùng `time.Now()`, để bài kiểm thử điều khiển được.
- Chờ công việc từ goroutine khác bằng `app.WaitFor`, `WaitForGone` hoặc `WaitUntil`; timeout của chúng là thời gian thật.
- `nsgotest.WallTime(t0)` đặt ngày hôm nay, cho các màn hình phụ thuộc vào nó.
- `nsgotest.ManualFrames()` dừng hoạt ảnh để bạn xem giữa chừng bằng `Advance`.

## Chạy kiểm thử

```sh
nsgo test
```

- `-run` chọn bài kiểm thử; `-failfast` dừng ở lỗi đầu tiên.
- `-junit report.xml` ghi báo cáo; `-trace` in cập nhật của từng bước.
- `-bench` chạy benchmark; `-json` chuyển tiếp đầu ra của `go test`.
- `nsgo test . ./cmd/...` nhận mẫu package; không có mẫu thì kiểm thử mọi thứ bên dưới.
- Cờ sau `--` chuyển cho `go test`: `nsgo test ./pkg -- -count=3`.
- `-timeout 20m` trước đường dẫn đặt giới hạn thời gian của Go cho mỗi gói; `-timeout 0` tắt giới hạn. Nếu bỏ qua, dùng mặc định của Go. `-- -timeout=30m` sau đường dẫn được ưu tiên.
- Fuzz bằng `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`.

Chỉ đụng tới signal và scope từ goroutine của ứng dụng; từ worker hãy dùng `cx.Post`. Kiểm thử bắt được vi phạm.

## Chạy trên một nền tảng

Cùng bài kiểm thử chạy trong cửa sổ thật, với nhập liệu của chính nền tảng:

```sh
nsgo test -target macos
```

Target: `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android` hoặc `all`.

- `app.Screenshot("en/library")` lưu PNG vào `.nsgo/test/screenshots/<target>/`. `app.Capture()` trả về ảnh.
- Cửa sổ kiểm thử không giành focus của ứng dụng bạn đang dùng. `-activate` cho phép điều đó khi bài kiểm thử cần.
- Trên điện thoại, bài kiểm thử được cài cạnh ứng dụng của bạn và gỡ đi sau đó.
- `-timeout` đặt hạn của mỗi bài kiểm thử, mặc định ba phút.
- `-env KEY=VALUE` truyền biến cho bài kiểm thử, kể cả trên điện thoại.
- `nsgotest.Measure()` chạy trên đồng hồ thật, để đo tốc độ; `app.Mark` gắn nhãn số đo và `nsgotest.ProcessMemory()` đọc bộ nhớ.
- Trong web view, `page.SendInput(core.WebClick(...))` gửi nhấp chuột và phím thật; `Env.CanSendWebInput` cho biết nền tảng hỗ trợ gì.

Đặt cờ của NSGo trước thư mục: `nsgo test -target web ./app`.

## Hình vẽ không cửa sổ

`nsgotest.Render` biến hình vẽ đã ghi của canvas thành ảnh, không cần cửa sổ, để so sánh pixel:

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` dùng thông số văn bản thật của hệ thống trên máy tính.
- `GPUReadPixels` đọc pixel của view GPU; GPU phần mềm chính xác trên một kiến trúc, nên hãy chấp nhận sai số nhỏ giữa các máy.
- `nsgotest.NoGPU()` kiểm thử đường dự phòng không GPU.
- `nsgotest.TranslateShader` kiểm tra shader biên dịch được cho mọi backend.

## Widget và Live Activity

`nsgotest.Widgets(true)` ghi lại những gì ứng dụng phát hành; `app.Widgets()` đọc dòng thời gian. `nsgotest.LiveActivities(true)` ghi lại Live Activity; `app.LiveActivities()` đọc chúng. Truyền `false` để kiểm thử trường hợp không khả dụng.

## Báo cáo đa phương tiện

`app.Play(selector, core.VideoInfo{Duration: time.Second})` báo một video đã tải. `app.NowPlaying()` đọc những gì ứng dụng phát hành lên điều khiển đa phương tiện của hệ thống, và `app.MediaCommand` gửi lệnh cho nó.

## Kiểm thử TSX

Các tệp `*.test.tsx` của ứng dụng NSGo TSX chạy cùng kiểm thử Go của nó; xem [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
