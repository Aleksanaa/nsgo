---
title: Thông báo
description: Hiển thị, lên lịch và đóng thông báo, thêm nút và trả lời, và gắn huy hiệu lên icon ứng dụng.
group: Tính năng nền tảng
order: 71
---

## Quyền

Hãy xin khi người dùng làm gì đó cần thông báo; điện thoại chỉ hỏi một lần:

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` đọc câu trả lời mà không hỏi. Android 13 trở lên cần `android.permission.POST_NOTIFICATIONS` trong `android.permissions`.

## Hiển thị một thông báo

`cx.ShowNotification` hiển thị thông báo, thay thế thông báo có cùng `ID`. `cx.CloseNotification` gỡ nó.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` bỏ âm thanh.
- `Sound` phát một tệp âm thanh từ `resources/`, hoặc âm thanh mà nền tảng đặt tên, nơi có hỗ trợ:

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` xóa tất cả, như khi ứng dụng lên tiền cảnh:

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## Lên lịch một thông báo

Thông báo có `At` trong tương lai sẽ được lên lịch; `Repeat` lặp lại nó hằng ngày hoặc hằng tuần:

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Nền tảng Apple, Android và Windows hiển thị nó kể cả khi ứng dụng không chạy; Linux và web chỉ khi đang chạy. Báo thức chính xác trên Android cần `SCHEDULE_EXACT_ALARM`.

## Nhấn

`cx.OnNotificationPress` nghe người dùng đã nhấn thông báo nào. Đặt những gì nó mở vào `ID`, vì một lần nhấn có thể khởi động ứng dụng:

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## Hành động và trả lời

`Actions` thêm nút và ô trả lời; `cx.OnNotificationAction` nghe lựa chọn, mà không mở ứng dụng:

```go
cx.OnNotificationAction(func(r core.NotificationResponse) {
	switch r.ActionID {
	case "allow", "deny":
		answerTool(r.NotificationID, r.ActionID == "allow")
	case "reply":
		sendMessage(r.NotificationID, r.Text)
	}
})
cx.ShowNotification(core.Notification{ID: "tool:42", Title: "Run `make test`?", Actions: []core.NotificationAction{
	{ID: "allow", Title: "Allow once"},
	{ID: "deny", Title: "Deny", Destructive: true},
	{ID: "reply", Title: "Reply", Reply: true, ReplyPlaceholder: "Tell the agent"},
}}, nil)
```

Nút hoạt động trên nền tảng Apple, Android, Windows và một số desktop Linux; hãy cung cấp cùng lựa chọn ngay trong ứng dụng. Kiểm thử nhấn bằng `app.PressNotification` và `app.ChooseNotificationAction`.

## Huy hiệu

`cx.SetBadge` đặt một con số lên icon ứng dụng, trên macOS, iOS, Windows, một số launcher Linux và ứng dụng web đã cài; 0 xóa nó.

```go
cx.SetBadge(len(unread.Get()))
```

## Tiến độ tác vụ

`cx.SetTaskProgress` hiện tiến độ của tác vụ dài trên icon ở Dock hoặc thanh tác vụ:

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
