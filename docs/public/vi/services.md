---
title: Dịch vụ nền tảng
description: Cảnh báo, bộ nhớ tạm, liên kết và tệp, menu, vòng đời ứng dụng, pin, hướng màn hình và cử chỉ.
group: Tính năng nền tảng
order: 62
---

## Cảnh báo và bộ nhớ tạm

`cx.ShowAlert` hiển thị cảnh báo hoặc bảng hành động của hệ thống, và trả về chỉ số của hành động được nhấn:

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

Đọc và ghi bộ nhớ tạm; thao tác đọc trả lời bất đồng bộ:

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` và `ReadClipboardImage` xử lý ảnh.
- Trên máy tính, `WriteClipboardFiles` sao chép tệp như trình quản lý tệp:

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- Trên macOS và Windows, `ReadClipboardItems` và `WriteClipboardItems` lưu và khôi phục mọi định dạng trong bộ nhớ tạm; `ClipboardChangeCount` phát hiện lần sao chép mới.

## Mở liên kết và tệp

`cx.OpenURL` mở liên kết trong trình duyệt hoặc ứng dụng phù hợp. `core.CheckURL` cho biết URL có chấp nhận được không:

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` mở tệp trong ứng dụng mặc định của nó.
- `cx.Share` hiện bảng chia sẻ cho tệp hoặc văn bản:

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` nhận những gì ứng dụng khác chia sẻ cho ứng dụng của bạn ([nhận nội dung chia sẻ](building/integration.md#nhận-nội-dung-chia-sẻ-trên-ios)).
- Trên máy tính, `desktop.RevealFile` hiện tệp trong Finder hoặc Explorer, và `desktop.TrashFile` chuyển nó vào Thùng rác.
- `desktop.QuickLook` xem trước tệp trên macOS, Windows và GNOME:

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` hiện từ điển của macOS cho văn bản đã chọn:

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## Icon trong menu native

`desktop.MenuItem.Icon` hiện icon trong menu ứng dụng, Dock, khay hệ thống và popup. SVG một màu theo màu chữ của menu.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## Vòng đời và thiết bị

- `cx.Env().Lifecycle()` cho biết ứng dụng đang hoạt động, không hoạt động hay ở nền.
- `cx.OnQuit` lưu công việc khi ứng dụng thoát, có 200 ms để hoàn tất:

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` có thể hủy hoặc hoãn việc thoát, như để hỏi về thay đổi chưa lưu. `Forced()` là true khi đăng xuất và khi trình cài đặt hoặc gỡ cài đặt Windows đóng ứng dụng, lúc không thể chờ.
- `cx.OnKey` gắn phím tắt; `core.KeyOptions` đặt nơi nó hoạt động.
- `cx.OnOpenFiles` nhận tài liệu được mở bằng ứng dụng.
- `desktop.FrontmostApp` cho biết ứng dụng nào đang ở trước, cho thú cưng trên desktop và công cụ theo dõi thời gian.
- `cx.Env().DeviceName()` và `DeviceModel()` nhận diện thiết bị.
- `cx.Env().ThermalState()` và `LowPowerMode()` giúp ứng dụng giảm tải.

## Pin

`cx.Env().Battery()` cho mức pin từ 0 đến 1 và việc đang sạc hay không; `cx.OnBatteryChange` nghe thay đổi.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Giữ màn hình sáng

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` giữ màn hình sáng cho đến khi bạn gọi hàm giải phóng mà nó trả về, hoặc scope kết thúc.

## Hướng giao diện

`cx.RequestOrientation(core.OrientationLandscape)` yêu cầu hướng ngang, như cho trình phát toàn màn hình, đến khi scope kết thúc. Trong trình duyệt, hãy vào toàn màn hình trước bằng `desktop.ToggleFullScreen(cx)` từ một lần nhấn.

## Cử chỉ mép của hệ thống

Game có điều khiển ở mép màn hình có thể yêu cầu hệ thống hoãn cử chỉ mép trong khi chúng hoạt động:

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Lớp phủ trên Android

`mobile.OpenOverlay` hiển thị view phía trên ứng dụng khác trên Android, như bảng điểm nổi. Nó cần `SYSTEM_ALERT_WINDOW` trong `android.permissions`, được cấp trong cài đặt hệ thống:

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
