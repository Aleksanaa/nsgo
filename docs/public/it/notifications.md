---
title: Notifiche
description: Mostra, pianifica e chiudi notifiche, aggiungi pulsanti e risposte e metti un badge sull'icona dell'app.
group: Funzionalità di piattaforma
order: 71
---

## Permesso

Chiedi quando l'utente fa qualcosa che richiede notifiche; i telefoni chiedono una sola volta:

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` legge la risposta senza chiedere. Android 13 e successivi richiedono `android.permission.POST_NOTIFICATIONS` in `android.permissions`.

## Mostrarne una

`cx.ShowNotification` mostra una notifica, sostituendo quella con lo stesso `ID`. `cx.CloseNotification` la rimuove.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` salta il suono.
- `Sound` riproduce un file audio da `resources/`, o un suono che la piattaforma nomina, dove supportato:

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` le cancella tutte, per esempio quando l'app torna in primo piano:

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## Pianificarne una

Una notifica il cui `At` è nel futuro viene pianificata; `Repeat` la ripete ogni giorno o ogni settimana:

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Le piattaforme Apple, Android e Windows la mostrano anche se l'app non è in esecuzione; Linux e il web solo mentre è in esecuzione. Una sveglia esatta su Android richiede `SCHEDULE_EXACT_ALARM`.

## Pressioni

`cx.OnNotificationPress` sente quale notifica ha premuto l'utente. Metti nell'`ID` ciò che apre, perché una pressione può avviare l'app:

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## Azioni e risposte

`Actions` aggiunge pulsanti e campi di risposta; `cx.OnNotificationAction` sente la scelta, senza aprire l'app:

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

I pulsanti funzionano sulle piattaforme Apple, Android, Windows e alcuni desktop Linux; offri le stesse scelte anche dentro l'app. I test premono con `app.PressNotification` e `app.ChooseNotificationAction`.

## Badge

`cx.SetBadge` mette un numero sull'icona dell'app, su macOS, iOS, Windows, alcuni launcher Linux e app web installate; 0 lo cancella.

```go
cx.SetBadge(len(unread.Get()))
```

## Avanzamento delle attività

`cx.SetTaskProgress` mostra l'avanzamento di un'attività lunga sull'icona del Dock o della barra delle applicazioni:

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
