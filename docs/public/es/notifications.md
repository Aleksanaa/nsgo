---
title: Notificaciones
description: Muestra, programa y cierra notificaciones, añade botones y respuestas, y pon un distintivo en el icono de la app.
group: Funciones de plataforma
order: 71
---

## Permiso

Pídelo cuando el usuario haga algo que necesite notificaciones; los teléfonos solo preguntan una vez:

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` lee la respuesta sin preguntar. Android 13 y posteriores necesitan `android.permission.POST_NOTIFICATIONS` en `android.permissions`.

## Mostrar una

`cx.ShowNotification` muestra una notificación, sustituyendo a la del mismo `ID`. `cx.CloseNotification` la quita.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` omite el sonido.
- `Sound` reproduce un archivo de sonido de `resources/`, o un sonido con nombre de la plataforma, donde se admite:

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` las borra todas, por ejemplo cuando la app pasa al frente:

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## Programar una

Una notificación cuyo `At` está en el futuro se programa; `Repeat` la repite cada día o cada semana:

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Las plataformas Apple, Android y Windows la muestran aunque la app no esté en marcha; Linux y la web solo mientras se ejecuta. Una alarma exacta en Android necesita `SCHEDULE_EXACT_ALARM`.

## Pulsaciones

`cx.OnNotificationPress` recibe qué notificación pulsó el usuario. Pon en el `ID` lo que abre, ya que una pulsación puede iniciar la app:

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## Acciones y respuestas

`Actions` añade botones y campos de respuesta; `cx.OnNotificationAction` recibe la elección, sin abrir la app:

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

Los botones funcionan en plataformas Apple, Android, Windows y algunos escritorios Linux; ofrece las mismas opciones dentro de la app también. Las pruebas pulsan con `app.PressNotification` y `app.ChooseNotificationAction`.

## Distintivo

`cx.SetBadge` pone un número en el icono de la app, en macOS, iOS, Windows, algunos lanzadores de Linux y apps web instaladas; 0 lo quita.

```go
cx.SetBadge(len(unread.Get()))
```

## Progreso de tareas

`cx.SetTaskProgress` muestra el progreso de una tarea larga en el icono del Dock o de la barra de tareas:

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
