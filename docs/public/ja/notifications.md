---
title: 通知
description: 通知を表示、予約、消去し、ボタンと返信を加え、アプリのアイコンにバッジを付ける。
group: プラットフォーム機能
order: 71
---

## 許可

通知が必要なことをユーザーがしたときに求めてください。スマートフォンが尋ねるのは一度だけです。

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` は尋ねずに答えを読みます。Android 13 以降では `android.permissions` に `android.permission.POST_NOTIFICATIONS` が必要です。

## 表示する

`cx.ShowNotification` は通知を表示し、同じ `ID` のものを置き換えます。`cx.CloseNotification` で消します。

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` は音を鳴らしません。
- `Sound` は対応するプラットフォームで、`resources/` の音声ファイルかプラットフォームが名付けた音を鳴らします。

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` は、アプリが前面に来たときなどにすべてを消します。

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## 予約する

`At` が未来の通知は予約され、`Repeat` で毎日か毎週繰り返します。

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Apple プラットフォーム、Android、Windows ではアプリが動いていなくても表示され、Linux と Web では動いているあいだだけです。Android で正確なアラームには `SCHEDULE_EXACT_ALARM` が必要です。

## タップ

`cx.OnNotificationPress` はどの通知がタップされたかを受け取ります。タップでアプリが起動し直すこともあるので、開くものは `ID` に入れてください。

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## ボタンと返信

`Actions` はボタンと返信欄を加え、`cx.OnNotificationAction` はアプリを開かずに選択を受け取ります。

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

ボタンは Apple プラットフォーム、Android、Windows、一部の Linux デスクトップで使えます。同じ選択肢をアプリ内にも用意してください。テストでは `app.PressNotification` と `app.ChooseNotificationAction` で操作します。

## バッジ

`cx.SetBadge` は macOS、iOS、Windows、一部の Linux ランチャー、インストールした Web アプリでアプリのアイコンに数を表示します。0 で消えます。

```go
cx.SetBadge(len(unread.Get()))
```

## タスクの進捗

`cx.SetTaskProgress` は長いタスクの進み具合を Dock かタスクバーのアイコンに表示します。

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
