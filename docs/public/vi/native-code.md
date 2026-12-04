---
title: Mã gốc
description: Gọi API hệ thống, đóng gói thư viện và hiển thị view của riêng bạn trên từng nền tảng, từ Go thuần đến Objective-C, Win32, GTK, Java và DOM, hoặc đặt ứng dụng vào dự án gốc của riêng bạn.
group: Bộ công cụ
order: 23
---

NSGo không có định dạng plugin riêng. Trước khi viết mã nền tảng, hãy tìm dịch vụ đó trong các API của NSGo ([Dịch vụ nền tảng](services.md)), rồi tìm một thư viện Go thuần làm được việc đó. Phần còn lại nằm trong các tệp được build cho từng target, thông qua những gì chương trình Go của target đó với tới được:

| Target | Gọi hệ thống | Thư viện của riêng bạn | View của riêng bạn (`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego và gói `objc` của nó | Một dylib hoặc framework trong [`nsgo-natives.yaml`](native-libraries.md) | Một `NSView` hoặc `UIView` |
| Windows | `syscall`, COM | Một DLL trong `nsgo-natives.yaml` | Một cửa sổ con |
| Linux | purego | Một `.so` trong `nsgo-natives.yaml` | Một `GtkWidget` |
| Android | Qua một lớp Java | Java trong [`android.classes`](building/configuration.md#lớp-gốc-android) | Một lớp `View` |
| Web | `syscall/js`; module host của trang | JavaScript mà module host import | Một phần tử DOM |
| HarmonyOS, watchOS, mini program, terminal | Chỉ Go thuần | — | — |

Những gì không cách nào ở trên làm được, chẳng hạn một mục trong manifest Android ngoài quyền hoặc một entitlement của Apple mà NSGo không ghi, thuộc về dự án gốc của riêng bạn [nhúng](embedding.md) ứng dụng.

## Go thuần

Chương trình Go chạy trong tiến trình của ứng dụng trên mọi target, còn trên Android thì chạy trong tiến trình riêng bên cạnh runtime Java, và cả hai trường hợp đều có quyền mạng của ứng dụng. Một thư viện Go chỉ dùng thư viện chuẩn và các gói Go thuần sẽ build được cho mọi target mà NSGo không cần biết đến nó, nên hãy ưu tiên loại này khi công việc là một giao thức, một định dạng tệp hay một codec.

Ví dụ, một bộ điều khiển DLNA là Go thuần: nó tìm các renderer bằng cách gửi `M-SEARCH` của SSDP qua multicast UDP và đọc các phản hồi, điều khiển chúng bằng yêu cầu SOAP qua HTTP, và có thể phục vụ media mà chúng phát bằng `net/http`. Dù vậy vẫn có hai quy tắc nền tảng:

- Trên iOS, và trên macOS từ 15, người dùng phải cho phép ứng dụng truy cập mạng cục bộ: hãy xin [`core.PermissionLocalNetwork`](permissions.md) trước lần tìm kiếm đầu tiên và giải thích trong `NSLocalNetworkUsageDescription` của `apple.info`. Gửi multicast từ ứng dụng iOS còn cần entitlement `com.apple.developer.networking.multicast` của Apple, thứ mà bản build độc lập chưa ghi; host nhúng ứng dụng sẽ thêm nó vào target của mình.
- Android chỉ chuyển multicast đến ứng dụng khi ứng dụng đang giữ khóa multicast Wi-Fi, mà tiến trình Go không lấy được. Phản hồi cho `M-SEARCH` đến bằng unicast nên không cần khóa; thông báo của chính renderer thì cần, và một lớp Java có thể lấy khóa đó ([Android](#android)).

## Mã nền tảng

Đặt mã của từng target vào các tệp do build tag của nó chọn, như `cast_darwin.go`, `cast_windows.go` và `cast_android.go`, phía sau một API Go duy nhất mà ứng dụng gọi. Mã ứng dụng không thể dùng cgo trên bất kỳ target nào.

Mã của chính ứng dụng chạy trên goroutine của engine chứ không phải luồng chính của nền tảng, nên một API chỉ luồng chính mới được gọi phải đi qua một component gốc, có factory và các phương thức chạy trên luồng chính. Đăng ký nó bằng `nsgo.Run(root, nsgo.Component(name, factory))` và hiển thị bằng `core.Native`: `Props` của nó đến `SetProp` khi thay đổi, `Ref.Command` đến `Command`, và những gì component gửi bằng `NativeContext.Emit` đến `OnEvent`. Component không có gì để hiển thị thì lấy kích thước bằng không. Giữa các target chỉ khác ở giá trị `View` trả về, và các tệp [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) của gallery dựng một thanh trượt trên mỗi target.

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS, iOS và tvOS

Truy cập các lớp Objective-C bằng gói `objc` của purego; chương trình Go chính là tiến trình của ứng dụng.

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

`objc.RegisterClass` tạo các target và delegate mà callback cần. Với những gì chỉ Swift với tới được, hãy dùng Xcode build một framework động xuất các hàm C bằng `@_cdecl`, khai báo tệp nhị phân của nó dưới `ios` và `ios_simulator` (hoặc dưới dạng dylib trong `macos_arm64`) trong `nsgo-natives.yaml` của một gói Go, rồi nạp bằng `purego.Dlopen` từ thư mục `Frameworks` của ứng dụng bên cạnh tệp thực thi ([Thư viện gốc](native-libraries.md#đóng-gói-và-nạp)).

### Windows

Gọi Win32 qua `syscall.NewLazyDLL`, và COM qua vtable của các interface. View của component là một cửa sổ con, tạo bằng `CreateWindowExW` với lớp cửa sổ của riêng bạn, và đi theo phần tử của nó. DLL của riêng bạn nằm dưới `windows_x64` và `windows_arm64` trong `nsgo-natives.yaml` và được nạp từ cạnh tệp thực thi.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

Nạp thư viện hệ thống bằng `purego.Dlopen` và gắn các hàm của chúng bằng `purego.RegisterLibFunc`; NSGo cũng đã nạp GTK 4 theo cách này, và view của component là một con trỏ `GtkWidget`. Thư viện của riêng bạn nằm dưới `linux_x64` và `linux_arm64` trong `nsgo-natives.yaml`, có phần `linux` nêu các gói của bản phân phối mà nó cần ([Gói Linux](native-libraries.md#gói-linux)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Chương trình Go không thể gọi Java trực tiếp: mã Java đến với nó dưới dạng một lớp con của `View` do runtime Java dựng bằng reflection. `View` của component Go tương ứng trả về tên lớp đó.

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

- Một prop gọi phương thức `set` một tham số cùng tên của lớp: `renderer` gọi `setRenderer`. Giá trị được truyền như JSON.
- `ref.Command("search", []any{5.0})` gọi phương thức công khai `search` có tham số nhận được các đối số đó.
- Mỗi `setOn…Listener` mà lớp khai báo đều nhận một listener, các callback của nó đến `OnEvent` theo tên phương thức, với đối số là một danh sách: `onFound` mang theo `[]any{location}`.
- Lớp có một hàm khởi tạo công khai nhận `Context`, và chỉ tồn tại khi phần tử của nó còn trong cây.

Biên dịch lớp và các thư viện Java nó dùng bằng D8 (`--min-api 28`) thành `.dex` hoặc DEX JAR rồi liệt kê dưới `android.classes` trong `nsgo.yaml`, kèm các quyền manifest cần thêm ngoài quyền của runtime dưới `android.permissions`. Runtime đã khai báo sẵn `CHANGE_WIFI_MULTICAST_STATE`, quyền mà khóa multicast cần. Chuẩn bị DEX cần bộ công cụ Android; build ứng dụng thì không.

```yaml
android:
  classes: [java/cast.jar]
```

[Ví dụ gốc Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) cho thấy một lớp có prop từ Go.

### Web

Ứng dụng là WebAssembly trong trang, nên `syscall/js` với tới các API của trình duyệt, và view của component là một phần tử DOM. JavaScript của riêng bạn nằm trong module mà `web.host` trong `nsgo.yaml` chỉ tới: hàm `createHost(player)` của nó trả về host trả lời `cx.CallHost` và `cx.PostHost`, giống như một trang nhúng ứng dụng ([Nhúng ứng dụng](embedding.md#web)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, mini program và terminal

Các target này không chứa component gốc của riêng ứng dụng và không nạp thư viện mà ứng dụng khai báo: những gì API của NSGo không bao quát thì ở đó chỉ có thể viết bằng Go thuần. `core.Native` của mini program báo `errors.ErrUnsupported` qua `OnError`.

## Dự án gốc bao quanh ứng dụng

Khi ứng dụng cần những gì bản build độc lập không khai báo được, hãy build nó bằng `-embed` và đặt vào dự án Xcode, Gradle hoặc Go của riêng bạn, hoặc một trang web. Host viết mã gốc bằng ngôn ngữ của mình, đăng ký component gốc với từng view, và trả lời ứng dụng qua [kênh giao tiếp với ứng dụng chủ](embedding.md#kênh-giao-tiếp-với-ứng-dụng-chủ): `cx.CallHost` và `cx.PostHost` gọi các handler của host, còn `cx.OnHostEvent` nhận những gì host gửi. Trang [Nhúng ứng dụng](embedding.md) trình bày từng loại host.
