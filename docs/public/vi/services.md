---
title: Dịch vụ nền tảng
description: Hộp thoại cảnh báo, bộ nhớ tạm, mở liên kết và tệp, biểu tượng menu, vòng đời ứng dụng, pin, hướng màn hình và cử chỉ hệ thống.
group: Tính năng nền tảng
order: 64
---

## Hộp cảnh báo và bảng nhớ tạm

`cx.ShowAlert` hiển thị hộp cảnh báo hoặc bảng hành động (action sheet) của nền tảng. Các `Actions` của nó được trả về theo chỉ số, và một vai trò sẽ vẽ nút hủy và nút phá hủy theo cách của nền tảng. Trên macOS, hộp cảnh báo và bộ chọn tệp dùng một sheet khi cửa sổ của chúng đang hiển thị. Một cửa sổ bị ẩn, thu nhỏ hoặc nằm ngoài màn hình, hay một ứng dụng khay hệ thống không có cửa sổ, sẽ mở hộp thoại riêng biệt. Đóng cửa sổ đã yêu cầu sẽ hủy các hộp thoại của nó.

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

`SetClipboard` ghi văn bản và `SetClipboardImage` ghi một hình ảnh. `ReadClipboard`, `ReadClipboardImage` và `ReadClipboardFiles` trả lời bất đồng bộ, còn `HasClipboardText` và `HasClipboardImage` đọc xem bảng nhớ tạm đang chứa gì mà không hiện thông báo dán. `core.FileFromURL` mở các URL mà `ReadClipboardFiles` và `View.OnFileDrop` cung cấp thành một `core.File`: URL `file:`, và trên web là URL `blob:`.

tvOS không có bảng nhớ tạm công khai. Việc ghi vào bảng nhớ tạm bị bỏ qua, việc đọc không trả về nội dung và việc kiểm tra sự hiện diện trả về false.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

Trên macOS và Windows, `ReadClipboardItems` cho một ảnh chụp nhanh của mọi biểu diễn dạng byte có sẵn, tối đa 48 MiB. Mỗi mục mang các giá trị `ClipboardRepresentation` có thứ tự, với `Type` gốc và `Data` thô của nó, kể cả những định dạng chỉ báo hiện diện có dữ liệu rỗng. `ClipboardFormats` liệt kê tên các định dạng gốc mà không sao chép nội dung của chúng. Để khôi phục một ảnh chụp nhanh, hãy truyền nó cho `WriteClipboardItems` cùng một hàm gọi lại tùy chọn nhận lỗi ghi. Một slice rỗng sẽ xóa sạch bảng nhớ tạm. So sánh bằng nhau các giá trị từ `ClipboardChangeCount` để phát hiện một lần sao chép mới, kể cả khi văn bản được sao chép giống hệt.

macOS giữ ranh giới giữa các mục và tên kiểu của pasteboard. Windows dùng một mục duy nhất và giữ nguyên các tên Win32 dựa trên byte như `CF_HDROP` cùng các định dạng đã đăng ký như `Rich Text Format`. Khi ghi, nó gộp các mục có định dạng khác nhau và dùng một byte 0 cho nội dung rỗng. Các handle GDI, định dạng owner-display và ID định dạng số riêng tư bị bỏ qua. Trên các nền tảng khác, hàm gọi lại đọc và ghi nhận `CodeUnavailable` còn hàm gọi lại đếm nhận `-1`.

## Mở liên kết và tệp

`cx.OpenURL` mở một URL trong trình duyệt hoặc ứng dụng của hệ thống, và `core.CheckURL` cho biết những gì nó từ chối: không có scheme, dài hơn 16 KiB, có khoảng trắng, địa chỉ web không có host, và `javascript:`, `data:`, `blob:`, `file:`, `about:` cùng `asset:`.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` mở một tệp mà ứng dụng có trong ứng dụng gắn với kiểu của tệp đó, và `cx.Share` hiển thị bảng chia sẻ của hệ thống cho tệp, văn bản hoặc cả hai trên macOS, iOS, Android, Windows, Linux (thông qua desktop portal hoặc trình quản lý tệp) và web (`navigator.share`). Một `core.SharedFile` là một đường dẫn trên đĩa — hoặc, với `Share` trên web và ở bất cứ đâu tệp được giữ trong bộ nhớ, là các byte `Data` của nó — cùng tên và kiểu mà ứng dụng kia nhìn thấy. Trên máy tính để bàn, `desktop.RevealFile` hiển thị một tệp hoặc thư mục được chọn trong Finder, Explorer hoặc trình quản lý tệp, và `desktop.TrashFile` chuyển nó vào Thùng rác hoặc Recycle Bin; nó không bao giờ xóa vĩnh viễn, mà trả lời `core.ErrNoTrash` và để nguyên mục đó khi ổ đĩa không có thùng rác hoặc thùng rác không giữ được nó, chẳng hạn một tệp lớn hơn Recycle Bin.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` nhận văn bản và tệp cho [`android.share_types`](building/integration.md#nội-dung-chia-sẻ-đến-trên-android) hoặc [`apple.share_types`](building/integration.md#nội-dung-chia-sẻ-đến-trên-ios). Nội dung chia sẻ trên Android có thể khởi động ứng dụng; iOS xếp chúng vào hàng đợi trong một App Group cho đến khi ứng dụng hoạt động hoặc người dùng mở nó lần tiếp theo. Các nội dung chia sẻ đang chờ sẽ đợi trình xử lý đầu tiên. iOS giữ lô hộp thư đến cho đến khi hàm gọi lại trả về; việc chuyển giao diễn ra ít nhất một lần qua mỗi lần tiến trình thoát. Văn bản đến trong `Text`, còn tệp đến dưới dạng bản sao bộ nhớ đệm có thể đọc với `Path`, `Name` và `MIME`. Hãy di chuyển hoặc sao chép tệp sang bộ lưu trữ lâu dài nếu nó cần tồn tại lâu hơn bộ nhớ đệm.

`desktop.LookUp` hiển thị bảng từ điển của hệ thống cho một đoạn văn bản, như thao tác chạm ba ngón trên macOS, được vẽ phía trên một hộp trong một view: văn bản và hộp của một vùng chọn cùng `Ref` của view `Selectable` chứa nó. `desktop.CanLookUp` cho biết nó có làm được không, trong một cửa sổ trên macOS; Windows, Linux và web không có bảng như vậy. Trong kiểm thử, `nsgotest.App.LookUps` liệt kê các bảng đã hiển thị khi `nsgotest.Environment` đặt `CanLookUp`.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` yêu cầu xem trước tệp, bắt đầu tại một chỉ số, và cập nhật các tệp khi được gọi lại trong lúc bảng đang mở. `desktop.CanQuickLook` báo cáo khả năng sử dụng trong cửa sổ riêng của ứng dụng trên macOS và Windows, và trên Linux khi phiên làm việc cung cấp dịch vụ D-Bus đang chạy hoặc có thể kích hoạt của GNOME Sushi. Windows dùng trình xử lý xem trước đã đăng ký cho kiểu tệp; các định dạng được hỗ trợ phụ thuộc vào các trình xử lý hoặc trình xem trước đã cài đặt. Kết quả true nghĩa là nền tảng đã được yêu cầu, không có nghĩa là nó đã hiển thị tệp.

Phím Space hoặc Escape đóng bảng. Các phím mũi tên chọn tệp trong yêu cầu trên Windows và trong các phiên bản Sushi báo cáo vùng chọn và quyền sở hữu trên X11. Trên Wayland, Linux hiện mở một bản xem trước không có cửa sổ cha; tính năng tự đóng theo chủ sở hữu và chọn bằng phím mũi tên không khả dụng. Các trình xem trước dành riêng cho KDE và web không được hỗ trợ.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## Biểu tượng menu gốc

`desktop.MenuItem.Icon` hiển thị một biểu tượng bên cạnh một mục trong menu ứng dụng, Dock, khay hệ thống và menu bật lên trên macOS, Windows và Linux. Một `desktop.MenuIcon` nhận một biểu tượng vector đã phân tích (`SVG`, chẳng hạn `lucide.Folder()`), các byte hình ảnh đã mã hóa (`Data`, PNG, JPEG, GIF, WebP hoặc SVG) hoặc một `core.ImageSource` cục bộ/asset/pixel (`Source`). Đặt `Template` sẽ tô màu một hình ảnh đơn sắc bằng màu chữ của menu, theo giao diện sáng và tối (và trạng thái tô sáng trên macOS); các biểu tượng `SVG` đơn sắc mặc định được coi là template.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

Biểu tượng được tải đồng bộ từ nguồn cục bộ; URL từ xa và hình ảnh không hợp lệ sẽ để mục đó không có biểu tượng. Nhãn menu, phím tắt và chỉ báo check/radio giữ nguyên hành vi gốc của chúng.

Trong kiểm thử, `nsgotest.MenuItem.Icon` ghi lại biểu tượng của mỗi mục trong `app.Menu`, `app.DockMenu` và `app.PopupMenu`.

## Vòng đời và thiết bị

`cx.Env().Lifecycle()` cho biết ứng dụng đang hoạt động, không hoạt động hay ở nền: trên máy tính để bàn là cửa sổ chứa `cx`, nên nội dung của một cửa sổ bị thu nhỏ có thể tạm dừng trong khi một cửa sổ khác đang hiển thị, và trong scope của chính ứng dụng là tất cả các cửa sổ của nó gộp lại. `desktop.Minimized(cx)` cho biết cửa sổ đó có bị thu nhỏ không, và `desktop.FrontmostApp(cx)` cho biết ứng dụng nào đang ở phía trước trên máy tính, kể cả chính ứng dụng, và cửa sổ của nó có ở chế độ toàn màn hình không, như một thú cưng trên màn hình hay một trình theo dõi thời gian theo dõi nó; `desktop.CanReadFrontmostApp(cx)` cho biết nó có được theo dõi không, trên macOS, Windows, X11 và các compositor Wayland được hỗ trợ. `cx.OnQuit` dọn dẹp khi ứng dụng thoát, dù thoát theo cách nào, với 200 ms cho công việc của nó. `desktop.OnQuitRequest` có thể hủy hoặc hoãn một mục menu Quit trên máy tính hoặc `desktop.RequestQuit(cx)`. Trên macOS, Windows và Linux, nó cũng chạy sau `OnClosing` khi việc đóng một cửa sổ sẽ kết thúc ứng dụng. `desktop.RequestRestart(cx)` hỏi các trình xử lý tương tự trước khi khởi động lại; `desktop.Restart(cx)` vẫn diễn ra ngay lập tức. Các lần khởi chạy lại do trình cập nhật trên Linux và Windows cũng hỏi, nên việc lưu có thể hủy hoặc hoãn chúng. Khi hệ thống báo đăng xuất, khởi động lại hoặc tắt máy, `q.Forced()` là true và ứng dụng tiếp tục qua `OnQuit`. Kiểm tra `Forced()` trước khi hỏi người dùng đưa ra quyết định. `cx.SetAppearance` ép giao diện sáng hoặc tối, `cx.SetLocale` chọn ngôn ngữ, `cx.OnKey` gắn một phím tắt bàn phím, phím tắt này nghỉ khi những gì chủ sở hữu của nó hiển thị bị ẩn hoặc nằm dưới một hộp thoại trừ khi `core.KeyOptions{OverModals: true}` giữ nó, nó nhận phím trước menu ứng dụng trừ khi `YieldsToMenu` nhường phím cho một mục menu đang bật dùng cùng phím tắt ở nơi có tiêu điểm (khi một trường văn bản hoặc web view có tiêu điểm, một mục `MenuNotEditing` để lại phím cho binding và giữ phím khỏi các mục sau có cùng phím tắt, còn menu của Linux không nhận phím nào được nhấn mà không có Control, Alt hoặc phím logo, nên binding giữ phím như vậy ở đó), nó hoạt động trong cửa sổ chứa `cx` trừ khi `AllSurfaces` gắn nó vào mọi cửa sổ và bảng của ứng dụng, kể cả những cái được mở sau, cho một phím tắt toàn ứng dụng, phím tắt này nghỉ trong tất cả chúng khi những gì chủ sở hữu của nó hiển thị bị ẩn trong cửa sổ mà nó được gắn vào, và nó để lại cho một điều khiển đang có tiêu điểm những phím mà điều khiển đó dùng, Return và Space cho một nút, các phím mũi tên cho một thanh trượt, thanh thẻ hoặc nhóm radio, trừ khi được gắn với `core.KeyAlways` hoặc `core.KeyNotEditing`; `cx.OnOpenFiles` nhận các tài liệu được mở trên macOS, Windows, Linux và iOS. iOS nhập các tệp thông thường vào bộ lưu trữ tạm thời do ứng dụng sở hữu; hãy di chuyển chúng sang `cx.DataDir()` để giữ lại. Trên macOS, đóng cửa sổ đã cung cấp menu ứng dụng sẽ khôi phục menu của cửa sổ còn tồn tại gần đây nhất, hoặc menu mặc định khi không còn cửa sổ nào.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

Trên Wayland, việc theo dõi ứng dụng ở phía trước cần phiên bản 2 trở lên của giao thức wlr foreign-toplevel của compositor; các compositor khác báo `CanReadFrontmostApp` là false. ID của nó là ID ứng dụng Wayland, tên của nó lấy từ desktop entry khi có, và PID của nó là 0. Các ứng dụng Windows đóng gói dùng AUMID thay vì đường dẫn frame-host. macOS theo trạng thái trình bày toàn màn hình của AppKit thay vì suy ra từ kích thước cửa sổ.

`cx.Env().DeviceName()` là tên mà người dùng đặt cho thiết bị, và `cx.Env().DeviceModel()` là mẫu phần cứng của nó, chẳng hạn `Mac15,7`, `iPhone15,2` hoặc `Google Pixel 8`, để ứng dụng có thể phân biệt hai thiết bị đã ghép đôi. macOS, Android, Windows và Linux cung cấp cả hai; iOS cung cấp mẫu, và chỉ cung cấp tên cho ứng dụng có entitlement tên thiết bị do người dùng đặt của Apple. watchOS cung cấp mã định danh phần cứng, HarmonyOS cung cấp tên thương mại hoặc mẫu sản phẩm, và mini program cung cấp thương hiệu và mẫu của nền tảng; các target đó để trống tên do người dùng đặt. Web không cung cấp cả hai. Các bài kiểm thử đặt chúng bằng `nsgotest.Environment`.

`cx.Env().ThermalState()` báo cáo `core.ThermalNominal`, `ThermalFair`, `ThermalSerious` hoặc `ThermalCritical` trên các nền tảng Apple và Android API 29 trở lên. `cx.Env().LowPowerMode()` báo cáo `core.LowPowerOn` hoặc `LowPowerOff` trên các nền tảng Apple, Android, Windows và các phiên Linux có power-profiles-daemon. Ở nơi hệ thống không cung cấp giá trị, các lần đọc trả về `ThermalUnknown` và `LowPowerUnknown`. Mỗi lần đọc theo dõi thay đổi độc lập, nên ứng dụng có thể điều chỉnh khối lượng công việc trong khi chạy. Trong kiểm thử, đặt `ThermalState` và `LowPowerMode` trên `core.Environment` qua `nsgotest.Environment` hoặc `app.SetEnvironment`.

## Giữ màn hình luôn sáng

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` giữ màn hình luôn sáng cho đến khi hàm giải phóng được trả về chạy hoặc scope hiện tại bị hủy. Trên Android, việc giữ áp dụng trong khi ứng dụng đang hiển thị. Trên web, nó hoạt động trong một ngữ cảnh bảo mật có hỗ trợ Screen Wake Lock, và trang yêu cầu khóa lại khi nó hiển thị trở lại. Safari có thể yêu cầu một lần nhấn hoặc một phím trước khi chấp thuận yêu cầu đầu tiên. Các yêu cầu chỉ giữ máy tính không có tác dụng trên hai nền tảng này.

## Hướng giao diện

Gọi `cx.RequestOrientation(core.OrientationLandscape)` trong scope của một trình phát toàn màn hình để yêu cầu iOS, Android, HarmonyOS hoặc trình duyệt chuyển sang hướng ngang. Yêu cầu mới nhất có scope còn sống sẽ có hiệu lực. Khi scope đó kết thúc, yêu cầu trước đó được khôi phục hoặc ứng dụng quay về chính sách hướng thông thường.

Trên iOS 16 trở lên, yêu cầu có thể xoay giao diện ngay lập tức. Trên các phiên bản iOS cũ hơn, nó hạn chế lần xoay tiếp theo của hệ thống. `IOS.SupportedOrientations` của một modal đang được trình bày được ưu tiên. Trên Android và HarmonyOS, một tổ hợp hướng dọc và ngang mà hệ thống không biểu diễn được sẽ bị rút gọn thành một hướng được phép, ưu tiên hướng đang hiển thị. Android có thể bỏ qua yêu cầu hướng ở chế độ màn hình lớn hoặc đa cửa sổ.

Trong một ứng dụng web, gọi `desktop.ToggleFullScreen(cx)` từ một trình xử lý nhấn mở scope của trình phát. Trình duyệt vào toàn màn hình từ lần nhấn, rồi NSGo áp dụng yêu cầu hướng của trình phát. Thoát toàn màn hình sẽ giải phóng khóa. Bảng điều khiển của trình duyệt báo cáo các thao tác không được hỗ trợ và các lần từ chối.

`nsgotest.App.Orientation` ghi lại mặt nạ được yêu cầu gần nhất, bằng 0 cho chính sách hướng thông thường.

## Cử chỉ cạnh hệ thống

Một trò chơi có điều khiển cảm ứng ở mép màn hình có thể gọi `mobile.DeferSystemGestures` trong khi các điều khiển đang hoạt động. Dùng hàm được trả về để giải phóng yêu cầu sớm. Nó cũng kết thúc khi scope của nó được dọn dẹp. Các yêu cầu từ nhiều scope trong cùng một cửa sổ được kết hợp.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS dùng các cạnh màn hình vật lý. Android 10 trở lên dùng các hình chữ nhật tính bằng point của surface đo từ góc trên bên trái. Hãy giữ các hình chữ nhật quanh những điều khiển cần chúng. Android dành riêng cử chỉ về màn hình chính và giới hạn vùng mà ứng dụng có thể loại trừ khỏi cử chỉ Quay lại. `nsgotest.App.SystemGestures` cung cấp cho kiểm thử yêu cầu kết hợp hiện tại trên surface chính của chúng. Dùng `Surface.SystemGestures()` cho một cửa sổ khác.

## Lớp phủ trên Android

`mobile.OpenOverlay` hiển thị một view của ứng dụng phía trên các ứng dụng khác trên Android, một cây riêng dùng chung các signal của ứng dụng, và một dịch vụ tiền cảnh giữ ứng dụng chạy trong khi nó hiển thị. Ứng dụng liệt kê `SYSTEM_ALERT_WINDOW` trong `android.permissions`, và người dùng cấp quyền đó trong cài đặt hệ thống, mà `mobile.RequestOverlayPermission` mở ra; nếu không có quyền, lớp phủ kết thúc ngay và `OnEnd` nghe lý do. Nó nhận các lần chạm nhưng để lại các phím và các lần chạm xung quanh nó cho ứng dụng ở phía trước, trừ khi nó là `Focusable` hoặc `Passive`, và di chuyển bằng `desktop.SetWindowFrame` từ nội dung của nó. Các nền tảng khác không mở lớp phủ nào.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## Tiếp theo

- [Thông báo](notifications.md): quyền, huy hiệu và các lần nhấn.
- [Biểu mẫu](forms.md): trường văn bản và bàn phím.
- [Nhúng](embedding.md): các dịch vụ mà một ứng dụng host cung cấp cho ứng dụng được nhúng của nó.
- [Dựng và phát hành](building/index.md): các quyền và tệp mà một gói cần.
