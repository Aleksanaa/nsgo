---
title: Notificações
description: Mostre, agende e feche notificações, adicione botões e respostas e coloque um badge no ícone do app.
group: Recursos de plataforma
order: 71
---

## Permissão

Peça quando o usuário fizer algo que precise de notificações; celulares só perguntam uma vez:

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` lê a resposta sem perguntar. O Android 13 e posteriores precisam de `android.permission.POST_NOTIFICATIONS` em `android.permissions`.

## Mostrar uma

`cx.ShowNotification` mostra uma notificação, substituindo a que tem o mesmo `ID`. `cx.CloseNotification` a remove.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` pula o som.
- `Sound` toca um arquivo de som de `resources/`, ou um som que a plataforma nomeia, onde houver suporte:

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` limpa todas, por exemplo quando o app vem para a frente:

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## Agendar uma

Uma notificação cujo `At` está no futuro é agendada; `Repeat` a repete todo dia ou toda semana:

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Plataformas Apple, Android e Windows a mostram mesmo com o app fechado; Linux e a web só enquanto ele roda. Um alarme exato no Android precisa de `SCHEDULE_EXACT_ALARM`.

## Toques

`cx.OnNotificationPress` ouve qual notificação o usuário tocou. Coloque no `ID` o que ela abre, pois um toque pode iniciar o app:

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## Ações e respostas

`Actions` adiciona botões e campos de resposta; `cx.OnNotificationAction` ouve a escolha, sem abrir o app:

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

Os botões funcionam nas plataformas Apple, Android, Windows e alguns desktops Linux; ofereça as mesmas escolhas dentro do app também. Os testes tocam com `app.PressNotification` e `app.ChooseNotificationAction`.

## Badge

`cx.SetBadge` coloca um número no ícone do app, no macOS, iOS, Windows, alguns launchers Linux e apps web instalados; 0 o limpa.

```go
cx.SetBadge(len(unread.Get()))
```

## Progresso de tarefas

`cx.SetTaskProgress` mostra o progresso de uma tarefa longa no ícone do Dock ou da barra de tarefas:

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
