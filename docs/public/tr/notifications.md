---
title: Bildirimler
description: Bildirim gösterin, zamanlayın ve kapatın; düğme ve yanıt ekleyin, uygulama simgesine rozet koyun.
group: Platform özellikleri
order: 71
---

## Bildirim izni

Kullanıcı bildirim gerektiren bir şey yaptığında isteyin; telefonlar yalnızca bir kez sorar:

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` sormadan yanıtı okur. Android 13 ve sonrası, `android.permissions` içinde `android.permission.POST_NOTIFICATIONS` gerektirir.

## Bir bildirim göstermek

`cx.ShowNotification` bir bildirim gösterir ve aynı `ID`'ye sahip olanın yerine geçer. `cx.CloseNotification` onu kaldırır.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` sesi atlar.
- `Sound`, desteklendiği yerde `resources/` içinden bir ses dosyasını veya platformun adlandırdığı bir sesi çalar:

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications`, örneğin uygulama öne geldiğinde hepsini temizler:

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## Bir bildirim zamanlamak

`At` değeri gelecekte olan bir bildirim zamanlanır; `Repeat` onu her gün veya her hafta tekrarlar:

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Apple platformları, Android ve Windows uygulama çalışmasa bile gösterir; Linux ve web yalnızca çalışırken. Android'de kesin bir alarm `SCHEDULE_EXACT_ALARM` gerektirir.

## Basışlar

`cx.OnNotificationPress` kullanıcının hangi bildirime bastığını duyar. Bir basış uygulamayı başlatabileceği için açacağı şeyi `ID` içine koyun:

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## Eylemler ve yanıtlar

`Actions` düğmeler ve yanıt alanları ekler; `cx.OnNotificationAction` seçimi uygulamayı açmadan duyar:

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

Düğmeler Apple platformlarında, Android'de, Windows'ta ve bazı Linux masaüstlerinde çalışır; aynı seçimleri uygulamanın içinde de sunun. Testler `app.PressNotification` ve `app.ChooseNotificationAction` ile basar.

## Rozet

`cx.SetBadge`, macOS, iOS, Windows, bazı Linux başlatıcıları ve kurulu web uygulamalarında uygulama simgesine bir sayı koyar; 0 onu temizler.

```go
cx.SetBadge(len(unread.Get()))
```

## Görev ilerlemesi

`cx.SetTaskProgress`, uzun bir görevin ilerlemesini Dock veya görev çubuğu simgesinde gösterir:

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
