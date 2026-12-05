---
title: Benachrichtigungen
description: Benachrichtigungen zeigen, planen und schließen, Buttons und Antworten hinzufügen und das App-Icon mit einem Badge versehen.
group: Plattformfunktionen
order: 71
---

## Berechtigung

Frage, wenn der Nutzer etwas tut, das Benachrichtigungen braucht; Telefone fragen nur einmal:

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` liest die Antwort, ohne zu fragen. Android 13 und neuer brauchen `android.permission.POST_NOTIFICATIONS` in `android.permissions`.

## Eine zeigen

`cx.ShowNotification` zeigt eine Benachrichtigung und ersetzt eine mit derselben `ID`. `cx.CloseNotification` entfernt sie.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` lässt den Ton weg.
- `Sound` spielt eine Tondatei aus `resources/` oder einen Ton, den die Plattform benennt, wo unterstützt:

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` löscht alle, etwa wenn die App in den Vordergrund kommt:

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## Eine planen

Eine Benachrichtigung, deren `At` in der Zukunft liegt, wird geplant; `Repeat` wiederholt sie täglich oder wöchentlich:

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Apple-Plattformen, Android und Windows zeigen sie, auch wenn die App nicht läuft; Linux und das Web nur, während sie läuft. Ein exakter Alarm auf Android braucht `SCHEDULE_EXACT_ALARM`.

## Drücke

`cx.OnNotificationPress` hört, welche Benachrichtigung der Nutzer gedrückt hat. Lege in die `ID`, was sie öffnet, da ein Druck die App starten kann:

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## Aktionen und Antworten

`Actions` fügt Buttons und Antwortfelder hinzu; `cx.OnNotificationAction` hört die Wahl, ohne die App zu öffnen:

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

Buttons funktionieren auf Apple-Plattformen, Android, Windows und einigen Linux-Desktops; biete dieselben Wahlmöglichkeiten auch in der App an. Tests drücken mit `app.PressNotification` und `app.ChooseNotificationAction`.

## Badge

`cx.SetBadge` setzt eine Zahl auf das App-Icon, auf macOS, iOS, Windows, einigen Linux-Launchern und installierten Web-Apps; 0 löscht sie.

```go
cx.SetBadge(len(unread.Get()))
```

## Aufgabenfortschritt

`cx.SetTaskProgress` zeigt den Fortschritt einer langen Aufgabe auf dem Dock- oder Taskleisten-Icon:

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
