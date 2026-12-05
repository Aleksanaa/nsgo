---
title: Notifications
description: Afficher, programmer et fermer des notifications, ajouter boutons et réponses, et badger l'icône de l'application.
group: Fonctionnalités plateforme
order: 71
---

## Autorisation

Demandez quand l'utilisateur fait quelque chose qui demande des notifications ; les téléphones ne demandent qu'une fois :

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` lit la réponse sans demander. Android 13 et plus récent demandent `android.permission.POST_NOTIFICATIONS` dans `android.permissions`.

## En afficher une

`cx.ShowNotification` affiche une notification, en remplaçant celle qui a le même `ID`. `cx.CloseNotification` la retire.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` omet le son.
- `Sound` joue un fichier son de `resources/`, ou un son que nomme la plateforme, là où c'est pris en charge :

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` les efface toutes, par exemple quand l'application passe au premier plan :

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## En programmer une

Une notification dont l'`At` est dans le futur est programmée ; `Repeat` la répète chaque jour ou chaque semaine :

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Les plateformes Apple, Android et Windows l'affichent même si l'application ne tourne pas ; Linux et le web seulement pendant qu'elle tourne. Une alarme exacte sur Android demande `SCHEDULE_EXACT_ALARM`.

## Appuis

`cx.OnNotificationPress` entend quelle notification l'utilisateur a touchée. Mettez ce qu'elle ouvre dans l'`ID`, car un appui peut démarrer l'application :

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## Actions et réponses

`Actions` ajoute des boutons et des champs de réponse ; `cx.OnNotificationAction` entend le choix, sans ouvrir l'application :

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

Les boutons fonctionnent sur les plateformes Apple, Android, Windows et certains bureaux Linux ; proposez aussi les mêmes choix dans l'application. Les tests appuient avec `app.PressNotification` et `app.ChooseNotificationAction`.

## Badge

`cx.SetBadge` place un nombre sur l'icône de l'application, sur macOS, iOS, Windows, certains lanceurs Linux et les applications web installées ; 0 l'efface.

```go
cx.SetBadge(len(unread.Get()))
```

## Progression des tâches

`cx.SetTaskProgress` affiche la progression d'une longue tâche sur l'icône du Dock ou de la barre des tâches :

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // aucune fraction pour l’instant
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // terminé
```
