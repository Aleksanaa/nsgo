---
title: Уведомления
description: Показывайте, планируйте и закрывайте уведомления, добавляйте кнопки и ответы и ставьте бейдж на значок приложения.
group: Возможности платформ
order: 71
---

## Разрешение

Запрашивайте, когда пользователь делает что-то, для чего нужны уведомления; телефоны спрашивают только один раз:

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` читает ответ, не спрашивая. Android 13 и новее нужен `android.permission.POST_NOTIFICATIONS` в `android.permissions`.

## Показать уведомление

`cx.ShowNotification` показывает уведомление, заменяя уведомление с тем же `ID`. `cx.CloseNotification` убирает его.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` отключает звук.
- `Sound` воспроизводит звуковой файл из `resources/` или звук, названный платформой, где это поддерживается:

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` убирает все уведомления, например когда приложение выходит на передний план:

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## Запланировать уведомление

Уведомление с `At` в будущем планируется; `Repeat` повторяет его ежедневно или еженедельно:

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Платформы Apple, Android и Windows показывают его, даже если приложение не запущено; Linux и веб — только пока оно работает. Точный будильник на Android требует `SCHEDULE_EXACT_ALARM`.

## Нажатия

`cx.OnNotificationPress` слышит, какое уведомление нажал пользователь. Кладите в `ID` то, что оно открывает, так как нажатие может запустить приложение:

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## Действия и ответы

`Actions` добавляет кнопки и поля ответа; `cx.OnNotificationAction` слышит выбор, не открывая приложение:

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

Кнопки работают на платформах Apple, Android, Windows и некоторых окружениях Linux; предлагайте те же варианты и внутри приложения. Тесты нажимают через `app.PressNotification` и `app.ChooseNotificationAction`.

## Бейдж

`cx.SetBadge` ставит число на значок приложения на macOS, iOS, Windows, в некоторых лаунчерах Linux и установленных веб-приложениях; 0 убирает его.

```go
cx.SetBadge(len(unread.Get()))
```

## Прогресс задачи

`cx.SetTaskProgress` показывает прогресс долгой задачи на значке в Dock или на панели задач:

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
