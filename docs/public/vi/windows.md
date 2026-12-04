---
title: Cửa sổ và bảng
description: Đặt kích thước, vị trí và lớp của cửa sổ máy tính, mở bảng và biểu tượng khay, đăng ký phím tắt toàn cục, đọc con trỏ, màn hình và chế độ toàn màn hình.
group: Tính năng nền tảng
order: 65
---

## Kích thước và vị trí

`desktop.SetWindowConstraints` giới hạn kích thước nội dung và điều khiển việc thay đổi kích thước, thu nhỏ và phóng to; đặt `WindowOptions.Constraints` khi mở một cửa sổ hoặc dùng `nsgo.WindowConstraints` cho cửa sổ chính. Linux áp dụng giới hạn tối đa không cố định trên X11 và gỡ các nút thu nhỏ/phóng to bị cấm khỏi thanh tiêu đề gốc của GTK trên X11 và Wayland. Wayland hiện chỉ hỗ trợ kích thước cố định cho giới hạn trên.

Khi thay đổi kích thước trên máy tính macOS, Windows và Linux, hệ thống chờ tối đa 16 ms để có bố cục mới trước khi vẽ. Hãy giữ các phép tính phản ứng và trình xử lý sự kiện nhanh để bố cục kịp thời hạn đó; thực hiện I/O chậm trên một goroutine và gửi kết quả qua `cx.Post`. Một ứng dụng bận vẫn tiếp tục thay đổi kích thước và hiển thị bố cục của nó khi bắt kịp.

`desktop.SetWindowFrame` di chuyển một cửa sổ khi `WindowFrame.Move` là true, dùng `X` và `Y` tính bằng point từ góc trên bên trái của màn hình chính. Các kích thước không được đặt giữ nguyên giá trị hiện tại. Kiểm tra `desktop.CanPlaceWindows`: macOS, Windows và Linux trên X11 hỗ trợ định vị; một toplevel Wayland thông thường giữ vị trí của compositor. `desktop.Frame` theo vị trí của cửa sổ gốc trên các máy tính này.

Trên macOS và Windows, `WindowFrame{Animated: true}` chuyển mượt một bảng đang hiển thị sang khung mới, kể cả kích thước của một bảng được neo. Các bảng bị ẩn và chế độ giảm chuyển động áp dụng khung mới ngay lập tức. Các cửa sổ macOS thông thường dùng hoạt ảnh của AppKit.

`desktop.SetWindowLevel` đặt một cửa sổ nổi phía trên các cửa sổ khác, và `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` hoặc `WindowOptions.Workspaces` giữ nó trên mọi không gian làm việc, như một thú cưng trên màn hình, một HUD hay một đồng hồ hẹn giờ: trên macOS là trên mọi Space và phía trên các không gian toàn màn hình của ứng dụng khác, ngoài Cmd-`, và trên Linux là trên mọi màn hình ảo của một trình quản lý cửa sổ X11. Windows và Wayland để nó ở không gian nơi nó được mở, và `desktop.CanSetWindowWorkspaces` cho biết nó có tác dụng không: true trên macOS và dưới một trình quản lý cửa sổ X11 hỗ trợ `_NET_WM_DESKTOP`. Một cửa sổ chính được đặt trên mọi không gian làm việc bằng cách gọi `desktop.SetWindowWorkspaces` từ nội dung của nó. Trong kiểm thử, `nsgotest.App.Window` liệt kê các yêu cầu, và `nsgotest.Environment` đặt `CanSetWindowWorkspaces`.

Đặt `desktop.WindowOptions.Parent` thành một cửa sổ đang mở của ứng dụng để đóng cả hai khi cửa sổ cha đóng. Trên máy tính, cửa sổ con ở phía trên cửa sổ cha và theo nó khi nó ẩn hoặc thu nhỏ; một cửa sổ con bị ẩn tường minh vẫn ẩn khi cửa sổ cha quay lại. Trên macOS, nó cũng được căn giữa trên cửa sổ cha khi `Frame` không được đặt và theo cửa sổ cha vào chế độ toàn màn hình.

`WindowOptions.NoShadow` và `desktop.SetWindowShadow(cx, false)` cũng bỏ bóng của một cửa sổ Windows có thanh tiêu đề bị ẩn, vốn tự vẽ phần khung của mình; một cửa sổ có thanh tiêu đề của hệ thống giữ khung và bóng của nó, cũng như một cửa sổ Linux được trình quản lý cửa sổ trang trí, nơi `NoShadow` chỉ xóa bóng của phần trang trí riêng của GTK.

## Thanh tiêu đề

Với `desktop.TitleBarHidden`, Windows và Linux cung cấp menu ứng dụng dưới dạng menu bật lên khi Alt được nhấn và thả một mình hoặc F10. Alt cùng chữ cái hoặc chữ số đầu tiên của một nhãn cấp cao nhất sẽ mở menu con đó hoặc chọn lệnh đó, theo hệ chữ viết của nhãn. Các binding của ứng dụng giữ phím của chúng; Shift+F10 vẫn là phím menu ngữ cảnh, và các tổ hợp Alt khác thuộc về hệ thống. Escape đóng menu bật lên và khôi phục tiêu điểm bàn phím.

## Cửa sổ cho con trỏ đi xuyên qua

`desktop.SetWindowPointerEvents` cho con trỏ xuyên qua một cửa sổ tới các cửa sổ bên dưới, của bất kỳ ứng dụng nào: `WindowPointerNone` ở mọi nơi, như một màn hình hiển thị thông tin (HUD), và `WindowPointerPainted` ở bất cứ nơi nào không có view nào vẽ gì hoặc nghe con trỏ, như xung quanh một thú cưng trên màn hình vẫn nhận nhấn, kéo và nhấp chuột phải trên chính nó; thanh tiêu đề do hệ thống vẽ được tính là không vẽ gì. `WindowOptions.PointerEvents` và `PanelOptions.PointerEvents` mở một cửa sổ theo cách đó. Một vùng `Desktop.WindowDrag` vẫn kéo được bên trong một tổ tiên có thể nhấn; một điều khiển có thể nhấn hoặc chỉnh sửa ở gần hơn giữ đầu vào của riêng nó thay vì kéo cửa sổ. Một cửa sổ không nhận con trỏ sẽ không nghe được lần nhấn nào, vì vậy ứng dụng trả lại nó từ một phím tắt, một biểu tượng khay hoặc một cửa sổ khác. Mã do một `Access` giữ cần `core.AccessOverlay`.

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

Trên macOS và Windows, một hình ảnh trong một cửa sổ painted có thể đặt `Image.HitTestAlpha` thành một giá trị lớn hơn 0 và tối đa là 1. Ví dụ, 0.5 nhận con trỏ trên các pixel hình ảnh có độ mờ đục ít nhất một nửa. Ngưỡng này cũng áp dụng cho `OnPress` của hình ảnh. Nền hoặc viền của view vẫn được tính là đã vẽ. Giá trị 0 dùng toàn bộ view hình ảnh, cũng như các hình ảnh trên Linux.

Trong một cửa sổ painted trên macOS, `Video.HitTestAlpha` áp dụng cùng ngưỡng cho các khung video đã giải mã. Nó hoạt động khi `Controls` tắt và với một track video không biến đổi, chẳng hạn HEVC có alpha cho một thú cưng trên màn hình. Giá trị 0, một khung không khả dụng và các host máy tính khác dùng biên của view video.

## Bảng

`desktop.OpenPanel` mở một bảng mà một phím tắt như vậy hoặc một biểu tượng khay hiển thị: một cửa sổ không viền nằm phía trên các cửa sổ khác. Giống như `desktop.OpenWindow`, `desktop.NewTray`, `mobile.OpenOverlay`, `audio.NewPlayer`, `audio.LoadSound` và `core.NewHolder`, nó thuộc trực tiếp về `cx` bạn truyền vào chứ không phải chủ sở hữu của trình xử lý đang chạy, nên truyền scope của ứng dụng từ `OnPress` của một nút sẽ giữ cửa sổ, bảng hoặc trình phát tồn tại sau khi scope của nút đó biến mất; các primitive phản ứng (`Effect`, `Cleanup`, `AfterFunc`, `OnKey`) thì ngược lại thuộc về chủ sở hữu đang chạy, mà `cx.Run` chuyển đổi. Một thẻ bật lên tự vẽ trên một bảng với `Transparent`, vốn không có nền, khung hay bóng riêng, nên các góc bo tròn và `BoxShadow` của thẻ là tất cả những gì hiển thị, với chỗ cho bóng bên trong bảng; `FitContent` đặt kích thước bảng theo nội dung của nó, tối đa `Width` và `Height`, trước khi nó hiển thị lần đầu và khi nội dung thay đổi. `desktop.Transparent` cho biết hiện tại bảng có không tự vẽ gì không, như với một cửa sổ trong suốt, trong khi `desktop.CanMakeWindowsTransparent` chỉ cho biết một cửa sổ có thể trong suốt hay không: ở nơi nó là false, như trên Linux không có compositor, hãy cho nội dung một nền.

Trên macOS, một bảng không có `Transparent` dùng góc vuông khi một trong hai chiều nhỏ hơn 24 point và khôi phục góc bo tròn ở kích thước bình thường.

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock` giữ một bảng ở giữa dọc theo cạnh khả dụng của một màn hình qua `Show`, `Focus`, `Toggle` và việc thay đổi kích thước nội dung. Đặt `Edge` thành `core.PlaceTop`, `PlaceBottom`, `PlaceLeft` hoặc `PlaceRight`, `Display` thành một ID của `Env.Displays` (để trống cho màn hình chính), và `Margin` thành khoảng cách từ cạnh đó tính bằng point. Một bảng được neo không thể dùng `ShowAt` hoặc `MoveTo`; `SetWindowFrame` chỉ thay đổi kích thước của nó. Một biểu tượng khay hiển thị nó tại vị trí neo thay vì dưới biểu tượng.

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` báo cáo khả năng neo riêng biệt với khả năng đặt cửa sổ tùy ý. macOS, Windows và X11 hỗ trợ nó; Wayland cần thư viện runtime tùy chọn `libgtk4-layer-shell.so.0` và một compositor triển khai `zwlr_layer_shell_v1`. NSGo tải thư viện đó trước GTK; một host nhúng đã tải Wayland phải tải trước gtk4-layer-shell trước khi khởi động host. Thiếu thư viện, giao thức hoặc màn hình được chọn sẽ để bảng ẩn và gọi `OnPlacementError`. Một bảng neo trên Wayland dùng lớp trên cùng mà không dành riêng không gian làm việc: `NoActivate` để bàn phím lại cho cửa sổ hiện tại, còn một bảng không có nó sẽ nhận tiêu điểm bàn phím độc quyền cho đến khi bị ẩn. Các cửa sổ Wayland thông thường giữ vị trí thông thường do compositor đặt.

## Biểu tượng khay

`desktop.NewTray` có thể vẽ một biểu tượng động bằng `TrayOptions.View` trên macOS, Windows và Linux. Windows khớp bản kết xuất trong suốt của view với kích thước biểu tượng của vùng thông báo, còn Linux vẽ nó ở các kích thước biểu tượng mà các host StatusNotifierItem như KDE Plasma và tiện ích AppIndicator của GNOME dùng; cả hai cập nhật nó khi view thay đổi hoặc một hình ảnh tải xong. Dùng `TrayOptions.OnClick`, `Panel` và `Menu` cho các hành động của nó.

`desktop.NewTray` hiển thị `TrayOptions.Title` bên cạnh hình ảnh hoặc view được vẽ của nó trên macOS. Với một cửa sổ bật lên tùy chỉnh, hãy đọc `tray.ClickBounds()` bên trong `OnClick` hoặc `Menu` và truyền hình chữ nhật khả dụng cho `panel.ShowAt(bounds, core.PlaceBottom)`. Nó dùng cùng các point màn hình như `Env.Displays` và bao gồm cả tiêu đề. Biên không khả dụng trước lần nhấp đầu tiên, sau khi gỡ bỏ, trên Linux và khi shell của Windows không cung cấp được. Mỗi lần nhấp thay thế biên trước đó, nên một kết quả không khả dụng không bao giờ dùng lại một hình chữ nhật cũ. Đặt `TrayOptions.Panel` sẽ giữ hành vi nhấp-để-bật-tắt có sẵn thay vào đó.

## Phím tắt toàn cục

`desktop.RegisterHotKey` gắn một phím tắt toàn cục, hoạt động khi bất kỳ ứng dụng nào ở phía trước, trên macOS, trên Linux và trong một ứng dụng Windows chạy bằng `nsgo.Run(App)`. `State` của handle cho biết hệ thống có nhận nó không: `HotKeyPending` cho đến khi hệ thống trả lời, sau đó là `HotKeyRegistered`, `HotKeyTaken` khi một đăng ký khác giữ tổ hợp đó, hoặc `HotKeyUnsupported` cho một phím hoặc một nền tảng không có phím tắt toàn cục, để một trình ghi phím tắt có thể yêu cầu một tổ hợp khác. Trên macOS, một tổ hợp chỉ được coi là đã bị chiếm khi ứng dụng đã giữ nó hoặc một ứng dụng khác đã đăng ký nó độc quyền. Trên Wayland, compositor yêu cầu người dùng gắn phím tắt: nó được đăng ký khi họ đã gắn, và bị coi là đã chiếm khi họ hoặc compositor bỏ qua nó. Trong kiểm thử, `nsgotest.HotKeyTaken` và `nsgotest.HotKeyUnsupported` khiến các tổ hợp trả lời như vậy.

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## Con trỏ và thời gian rảnh

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` đọc vị trí con trỏ kể cả bên ngoài các cửa sổ của ứng dụng trên macOS, Windows và X11. Nó lấy một mẫu cho mỗi lần gọi. Điểm này dùng cùng hệ tọa độ màn hình với `desktop.Monitors(cx)` và `Window.ShowAt`. Trên Wayland và các target không được hỗ trợ khác, hoặc nếu scope thiếu `core.AccessCursorPoint`, `available` là false.

## Toàn màn hình

`desktop.SetFullScreen(cx, true, displayID)` lấp đầy màn hình được đặt tên bởi `cx.Env().Displays()` trên macOS, Windows và Linux. Bỏ ID để dùng màn hình hiện tại của cửa sổ. Một ID không xác định để cửa sổ ở nguyên chỗ. Lặp lại cùng một yêu cầu không có tác dụng. `desktop.SetFullScreen(cx, false)` thoát toàn màn hình và khôi phục khung trước đó của cửa sổ. Trên web, hãy vào toàn màn hình từ một trình xử lý nhấn. Trình duyệt chọn màn hình, và `cx.Env().FullScreen()` theo việc vào và thoát, kể cả Esc.

## Màn hình

`cx.Env().Display()` trả về `core.DisplayInfo` hiện tại của cửa sổ và cập nhật các binding khi cửa sổ chuyển sang màn hình khác. `cx.Env().Displays()` liệt kê các màn hình mà nền tảng báo cáo. `RefreshRate` và `MaxRefreshRate` tính bằng Hz, bằng 0 khi tần số không khả dụng. iOS báo cáo tần số tối đa của tấm nền. HarmonyOS báo cáo màn hình của cửa sổ, tần số hiện tại và tần số cao nhất được hỗ trợ. Web báo cáo màn hình hiện tại và đánh dấu số đo từ frame callback của nó bằng `RefreshRateEstimated`. Trong kiểm thử, đặt `Displays` và `DisplayID` qua `nsgotest.Environment`.
