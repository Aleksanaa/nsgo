---
title: 알림
description: 알림을 보여 주고, 예약하고, 닫으며, 버튼과 답장을 더하고, 앱 아이콘에 배지를 답니다.
group: 플랫폼 기능
order: 71
---

## 권한

사용자가 알림이 필요한 일을 할 때 요청하세요. 휴대폰은 한 번만 묻습니다.

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission`은 묻지 않고 답을 읽습니다. Android 13 이상에서는 `android.permissions`에 `android.permission.POST_NOTIFICATIONS`가 필요합니다.

## 보여 주기

`cx.ShowNotification`은 알림을 보여 주며 같은 `ID`의 알림을 바꿉니다. `cx.CloseNotification`이 닫습니다.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent`는 소리를 내지 않습니다.
- `Sound`는 지원하는 플랫폼에서 `resources/`의 소리 파일이나 플랫폼이 이름 붙인 소리를 냅니다.

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications`는 앱이 앞으로 올 때 등에 모두 닫습니다.

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## 예약

`At`이 미래인 알림은 예약되고, `Repeat`은 매일이나 매주 반복합니다.

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Apple 플랫폼, Android, Windows는 앱이 실행 중이 아니어도 보여 주고, Linux와 웹은 실행 중에만 보여 줍니다. Android의 정확한 알람에는 `SCHEDULE_EXACT_ALARM`이 필요합니다.

## 탭

`cx.OnNotificationPress`는 어떤 알림을 눌렀는지 받습니다. 탭으로 앱이 새로 시작될 수 있으니 열 것을 `ID`에 넣으세요.

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## 버튼과 답장

`Actions`는 버튼과 답장 칸을 더하고, `cx.OnNotificationAction`은 앱을 열지 않고 선택을 받습니다.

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

버튼은 Apple 플랫폼, Android, Windows, 일부 Linux 데스크톱에서 동작합니다. 같은 선택을 앱 안에도 두세요. 테스트는 `app.PressNotification`과 `app.ChooseNotificationAction`으로 조작합니다.

## 배지

`cx.SetBadge`는 macOS, iOS, Windows, 일부 Linux 런처, 설치된 웹 앱에서 앱 아이콘에 숫자를 표시합니다. 0이면 지웁니다.

```go
cx.SetBadge(len(unread.Get()))
```

## 작업 진행률

`cx.SetTaskProgress`는 긴 작업의 진행률을 Dock이나 작업 표시줄 아이콘에 보여 줍니다.

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
