---
title: Notifikasi
description: Tampilkan, jadwalkan, dan tutup notifikasi, tambahkan tombol dan balasan, dan beri badge pada ikon aplikasi.
group: Fitur platform
order: 71
---

## Izin

Minta saat pengguna melakukan sesuatu yang butuh notifikasi; ponsel hanya bertanya sekali:

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

`cx.NotificationPermission` membaca jawabannya tanpa bertanya. Android 13 dan setelahnya butuh `android.permission.POST_NOTIFICATIONS` di `android.permissions`.

## Menampilkan satu

`cx.ShowNotification` menampilkan notifikasi, menggantikan yang ber-`ID` sama. `cx.CloseNotification` menghapusnya.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

- `Silent` melewati suara.
- `Sound` memutar file suara dari `resources/`, atau suara yang dinamai platform, bila didukung:

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

`cx.CloseNotifications` menghapus semuanya, seperti saat aplikasi ke depan:

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## Menjadwalkan satu

Notifikasi dengan `At` di masa depan akan dijadwalkan; `Repeat` mengulanginya harian atau mingguan:

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Platform Apple, Android, dan Windows menampilkannya meski aplikasi tidak berjalan; Linux dan web hanya selama berjalan. Alarm tepat di Android butuh `SCHEDULE_EXACT_ALARM`.

## Tekanan

`cx.OnNotificationPress` mendengar notifikasi mana yang ditekan pengguna. Taruh apa yang dibukanya di `ID`, karena tekanan bisa memulai aplikasi:

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

## Aksi dan balasan

`Actions` menambahkan tombol dan kolom balasan; `cx.OnNotificationAction` mendengar pilihannya, tanpa membuka aplikasi:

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

Tombol berfungsi di platform Apple, Android, Windows, dan sebagian desktop Linux; tawarkan pilihan yang sama di dalam aplikasi juga. Tes menekan dengan `app.PressNotification` dan `app.ChooseNotificationAction`.

## Badge

`cx.SetBadge` menaruh angka di ikon aplikasi, di macOS, iOS, Windows, sebagian launcher Linux, dan aplikasi web terpasang; 0 menghapusnya.

```go
cx.SetBadge(len(unread.Get()))
```

## Kemajuan tugas

`cx.SetTaskProgress` menampilkan kemajuan tugas panjang di ikon Dock atau taskbar:

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```
