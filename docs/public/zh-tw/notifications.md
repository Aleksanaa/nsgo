---
title: 通知
description: 顯示、定時和關閉通知，新增按鈕和回覆，以及給應用程式圖示加角標。
group: 平台功能
order: 71
---

## 權限

在使用者做需要通知的事時請求；手機只會詢問一次：

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "一起吃午飯？"}, nil)
	}
})
```

`cx.NotificationPermission` 不詢問就讀取結果。Android 13 及以上需要在 `android.permissions` 中宣告 `android.permission.POST_NOTIFICATIONS`。

## 顯示通知

`cx.ShowNotification` 顯示一條通知，相同 `ID` 的會被替換。`cx.CloseNotification` 移除它。

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "已同步", Body: "12 條筆記"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` 不播放聲音。
- `Sound` 播放 `resources/` 中的聲音檔案，或平台提供的聲音（在支援的平台上）：

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "需要批准",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` 清除全部通知，比如應用程式回到前臺時：

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## 定時通知

`At` 在未來的通知會定時發出；`Repeat` 讓它每天或每週重複：

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "有卡片要複習", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "練習",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Apple 平台、Android 和 Windows 即使應用程式沒在執行也會顯示；Linux 和 Web 只在應用程式執行時顯示。Android 的精確鬧鐘需要 `SCHEDULE_EXACT_ALARM`。

## 點按

`cx.OnNotificationPress` 接收使用者點按了哪條通知。把要開啟的內容放在 `ID` 裡，因為點按可能會重新啟動應用程式：

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## 按鈕與回覆

`Actions` 新增按鈕和回覆框；`cx.OnNotificationAction` 接收選擇，不需要開啟應用程式：

```go
cx.OnNotificationAction(func(r core.NotificationResponse) {
	switch r.ActionID {
	case "allow", "deny":
		answerTool(r.NotificationID, r.ActionID == "allow")
	case "reply":
		sendMessage(r.NotificationID, r.Text)
	}
})
cx.ShowNotification(core.Notification{ID: "tool:42", Title: "執行 `make test`？", Actions: []core.NotificationAction{
	{ID: "allow", Title: "允許一次"},
	{ID: "deny", Title: "拒絕", Destructive: true},
	{ID: "reply", Title: "回覆", Reply: true, ReplyPlaceholder: "告訴智慧體"},
}}, nil)
```

按鈕支援 Apple 平台、Android、Windows 和部分 Linux 桌面；請在應用程式內也提供同樣的選擇。測試用 `app.PressNotification` 和 `app.ChooseNotificationAction` 操作。

## 角標

`cx.SetBadge` 在應用程式圖示上顯示數字，支援 macOS、iOS、Windows、部分 Linux 啟動器和已安裝的 Web 應用程式；0 清除。

```go
cx.SetBadge(len(unread.Get()))
```

## 任務進度

`cx.SetTaskProgress` 在程式塢或工作列圖示上顯示長任務的進度：

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // 還沒有完成比例
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // 完成
```
