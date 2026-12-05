---
title: Quyền
description: Kiểm tra và xin quyền của hệ thống, và mở cài đặt của chúng.
group: Tính năng nền tảng
order: 76
---

## Kiểm tra và xin quyền

`cx.PermissionStatus` kiểm tra quyền mà không hỏi; `cx.RequestPermission` hiện lời nhắc của hệ thống ở lần đầu. Hãy xin khi người dùng làm gì đó cần nó:

```go
cx.RequestPermission(core.PermissionCamera, func(s core.PermissionStatus) {
	if s.Allowed() {
		startScanner()
	}
})
```

`core.Permissions()` liệt kê chúng: micro, camera, danh bạ, lịch, lời nhắc, ảnh, Bluetooth, thư viện đa phương tiện, mạng cục bộ, vị trí, chuyển động và thông báo, cùng Accessibility, Screen Recording, Input Monitoring, Full Disk Access và Automation của macOS. Face ID và Touch ID thuộc [sinh trắc học](accounts.md#sinh-trắc-học).

| Trạng thái | Ý nghĩa |
| --- | --- |
| `PermissionNotAsked` | Yêu cầu sẽ hiện lời nhắc |
| `PermissionGranted` | Được phép |
| `PermissionLimited` | Được phép một phần, như ảnh đã chọn |
| `PermissionDenied` | Bị từ chối; chỉ cài đặt mới đổi được |
| `PermissionUnknown` | Hệ thống không cho biết |
| `PermissionNotGated` | Không gì hạn chế, như trên Linux |
| `PermissionUnavailable` | Nền tảng không có thứ này |

`Allowed()` là true với được phép, một phần và không hạn chế.

## Mô tả mục đích sử dụng

Nền tảng Apple cần lý do cho mỗi quyền trong `apple.info`, và Android cần từng quyền trong `android.permissions`. Thiếu chúng, yêu cầu trả về không khả dụng:

```yaml
apple:
  info:
    NSMicrophoneUsageDescription: Records your voice notes.
    NSCameraUsageDescription: Scans the codes you point it at.
    NSContactsUsageDescription: Finds friends who already use the app.
    NSCalendarsFullAccessUsageDescription: Adds your bookings to your calendar.  # macOS 14 and iOS 17; NSCalendarsUsageDescription before
    NSRemindersFullAccessUsageDescription: Turns tasks into reminders.            # NSRemindersUsageDescription before
    NSPhotoLibraryUsageDescription: Imports photos from your library.
    NSBluetoothAlwaysUsageDescription: Finds your headphones.
    NSAppleMusicUsageDescription: Plays your library.                            # iOS
    NSLocalNetworkUsageDescription: Finds your computer to sync with.            # iOS, macOS 15
    NSAppleEventsUsageDescription: Reveals files in Finder.                      # macOS Automation
android:
  permissions:
    - RECORD_AUDIO
    - CAMERA
    - READ_CALENDAR
    - WRITE_CALENDAR
    - BLUETOOTH_CONNECT      # Android 12+; BLUETOOTH on Android 9–11
    - READ_MEDIA_AUDIO       # Android 13+; READ_EXTERNAL_STORAGE on Android 9–12
windows:
  device_capabilities: [microphone, webcam]  # what a store build's MSIX declares
```

Thông điệp catalog có cùng khóa, như `NSCameraUsageDescription`, dịch lý do đó ([bản địa hóa](localization.md)).

Khi chạy `nsgo dev`, macOS hỏi thay cho terminal của bạn; hãy build ứng dụng để kiểm thử quyền của chính nó.

## Mạng cục bộ

Trên iOS và macOS 15+, kết nối mạng cục bộ thất bại cho đến khi người dùng cho phép, và hệ thống không cho biết đã hỏi chưa. Hãy xin `core.PermissionLocalNetwork` trước kết nối đầu tiên:

```go
cx.RequestPermission(core.PermissionLocalNetwork, func(s core.PermissionStatus) {
	if s.Allowed() {
		pair()
	} else if s == core.PermissionDenied {
		showLocalNetworkOff()
	}
})
```

Nó cần `NSLocalNetworkUsageDescription`.

## Mở cài đặt

`cx.OpenPermissionSettings` mở trang cài đặt của một quyền, để người dùng đã từ chối có thể đổi ý.

## Hướng dẫn người dùng

Trên macOS, `desktop.GuidePermission` mở System Settings và hiện một panel nhỏ bên cạnh, chứa ứng dụng để người dùng kéo vào danh sách. Nó kết thúc khi quyền được cấp hoặc người dùng đóng nó:

```go
stop := desktop.GuidePermission(cx, core.PermissionAccessibility, desktop.GuideOptions{}, func(s core.PermissionStatus) {
	trusted.Set(s == core.PermissionGranted)
})
```

## Nền tảng

Mỗi nền tảng báo những gì nó có thể. Windows báo micro, camera và thông báo; Linux báo hầu hết là không hạn chế; web báo micro, camera, thông báo và vị trí; Android báo những gì `android.permissions` khai báo.

## Kiểm thử

Kiểm thử trả lời từ một mô hình: đặt `app.PermissionAnswers`, hoặc cấp bằng `app.GrantPermission`:

```go
app.PermissionAnswers[core.PermissionMicrophone] = core.PermissionDenied
app.Press("id:record")
app.Find("text:The microphone is off")
```

Trên target thật, nền tảng trả lời cho đến khi bài kiểm thử tự đặt câu trả lời.
