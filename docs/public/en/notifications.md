---
title: Notifications
description: Ask to show notifications, show, schedule and close them, give them buttons and replies, count them and show a task's progress on the app's icon and hear presses.
group: Platform features
order: 73
---

## Permission

`cx.RequestNotificationPermission` asks the user to let the app show notifications, with the system's prompt the first time, and answers with a `core.NotificationPermission`: `NotificationsGranted`, `NotificationsDenied` or `NotificationsUnavailable` where the platform or the build shows none. Ask as the user does something that needs notifications: iOS and Android ask only once, and browsers refuse a prompt the user did not cause. `cx.NotificationPermission` reads the answer without asking.

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "Lunch?"}, nil)
	}
})
```

## Showing one

`cx.ShowNotification` shows a notification, also while the app is in front, and replaces one of the same `ID`; `Silent` leaves out the system's sound and vibration. It answers `done` with whether the system took the notification, false without the permission, and returns `core.ErrNotification`, calling no `done`, for one without an ID or a title. `cx.CloseNotification` removes the one an ID names.

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "Synced", Body: "12 notes"}, func(shown bool) {})
cx.CloseNotification("sync")
```

`Sound` picks what a notification plays instead of the system's default, so the user tells events apart without looking: `File`, a sound file under `resources/`, by its path there (`"sounds/approval.caf"`), or `Name`, a sound the platform names. The system plays it as it shows the notification, also one scheduled with `At` while the app does not run, and leaves it out where Focus or Do Not Disturb keeps the notification quiet; `Silent` wins over it.

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "Approval needed",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

| Platform | `File` | `Name` |
| --- | --- | --- |
| macOS, iOS, watchOS (in an app bundle) | `.caf`, `.aiff` or `.wav`, 30 seconds or less | no |
| Android | any file it plays, as the sound of a channel of the file's own, named after it, which the user can change in the system's settings | no |
| Windows | in an MSIX package only: `.m4a`, `.mp3`, `.wav`, `.wma`, `.aac` or `.flac` | `ms-winsoundevent` sounds (`Notification.Reminder`, `Notification.SMS`) |
| Linux | where the notification server plays sounds, through the `sound-file` hint | [freedesktop sound names](https://specifications.freedesktop.org/sound-naming-spec/latest/) (`message-new-instant`), through `sound-name` |
| tvOS, the web, mini programs | no | no |

A platform without the one given plays its default; set both to cover Windows outside a package. `cx.Env().CanNotificationSound()` says whether `Sound` plays here, and `ShowNotification` returns `core.ErrNotification` for a `File` that is not a path under `resources/`. Tests read the sound asked for in `app.Notifications`.

`cx.CloseNotifications` removes every notification the app showed and cancels those it scheduled. On macOS, iOS, watchOS, Windows and Android that includes those earlier runs left in Notification Center, Action Center or the shade; on Linux and the web it reaches only those this run showed or scheduled. Call it as the app comes to the front when its window shows what they told:

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## Scheduling one

A notification whose `At` is later than now is scheduled, and calling `cx.ShowNotification` again with its `ID` moves it, while `cx.CloseNotification` cancels it before it shows. `Repeat` shows it every day at `At`'s time of day, or every week on its weekday too, from the next such time, in the device's time zone. `cx.Env().CanScheduleNotifications()` says whether the platform schedules them: macOS, iOS and watchOS apps in a bundle, Android and Windows schedule them natively whether the app runs or not (with Windows chaining daily and weekly repeats while the app runs and rearming them on launch), while Linux and the web (where `Notification` is available) keep them while the app or page runs. Elsewhere (tvOS, whose center shows badges only, and mini programs) `done` answers false.

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "Cards to review", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "Practice",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

Android may show a scheduled notification some minutes after its time while the phone dozes; an app that needs it on the minute, such as an alarm clock, lists `android.permission.SCHEDULE_EXACT_ALARM` in `android.permissions`, which the user grants in the system's settings from Android 12, or `USE_EXACT_ALARM`, which Google Play allows only alarm and calendar apps. A force-stopped Android app's notifications wait until it next starts. To test delivery after process death, wait for `ShowNotification` to answer true, then kill its processes without force-stopping the package.

## Presses

`cx.OnNotificationPress` runs its function with the `ID` of a notification the user pressed, while the component that set it lives, and brings the app to the front. A press that started the app reaches the first handler registered. Keep in `ID` what the press opens (`"chat:42"`), as a press can start the app anew. On Windows it does so for an app its installer put in the Start menu; one run otherwise hears presses only while it runs.

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

An Android app asking from Android 13 lists `android.permission.POST_NOTIFICATIONS` in `nsgo.yaml`'s `android.permissions`.

## Actions and replies

`Actions` gives a notification buttons, so the user answers from the notification without opening the app. Choosing one closes the notification and runs `cx.OnNotificationAction`'s function with a `core.NotificationResponse`: the notification's `ID`, the action's `ID`, and for a `Reply` action the `Text` typed into it. It leaves the app where it is, in the background or not running: macOS and iOS start the app in the background for it, and on Windows the installer's Start menu shortcut does; choices that come before any handler, the one that started the app included, reach the first one registered. On Android a choice made while the app does not run reaches it as it next starts. A press of the notification itself still goes to `OnNotificationPress`. `Destructive` shows a button in red on Apple platforms and as a critical button on Windows 11.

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

| Platform | Buttons | Replies |
| --- | --- | --- |
| macOS, iOS, watchOS (in an app bundle) | yes | yes |
| Android | yes | yes |
| Windows | up to five | yes |
| Linux | where the notification server lists `actions` | the first reply action, where the server lists `inline-reply`, as KDE Plasma's does |
| tvOS, the web, mini programs | no | no |

`cx.Env().CanNotificationActions()` and `cx.Env().CanNotificationReply()` say which this platform does; where buttons do not show, the notification shows without them, and where replies do not, a reply action is a plain button whose `Text` is empty, so offer the same choices in the app. The web's page notifications have no buttons, which browsers show only for a service worker's. `ShowNotification` returns `core.ErrNotification` for an action without an ID or a title, or with another's ID. A test chooses an action of a notification in `app.Notifications` with `app.ChooseNotificationAction(id, action, text)`, as `app.PressNotification` presses one.

## Badge

`cx.SetBadge` puts a count on the app's icon: the Dock's on macOS, the Home Screen's on iOS, which needs the notification permission, the taskbar button's on Windows, Unity-compatible Linux launchers and an installed web app's. A count of 0 or less clears it. A macOS app needs no permission for its Dock badge until it checks or asks for the notification permission or shows a notification; from then on, in that run and later ones, the Dock shows the badge only while the user allows the app's badges in System Settings, which `cx.RequestNotificationPermission` asks for with the alerts. Launchers without a Linux badge interface and Android have no count to set; Android launchers mark an app whose notifications show.

```go
cx.SetBadge(len(unread.Get()))
```

## Task progress

`cx.SetTaskProgress` shows how far a long task has gone on the app's icon: a bar over the Dock tile on macOS, the taskbar button on Windows and Unity-compatible Linux launchers. It needs no permission and shows beside the badge. `TaskProgressNormal` shows `Value`, a fraction from 0 to 1; `TaskProgressPaused` and `TaskProgressError` color it on Windows and macOS; `TaskProgressIndeterminate` moves on Windows and is a still, half-filled bar on macOS and Linux; the zero `TaskProgress` clears it. On Windows it shows on the button of the scope's window, and progress set where no window has a button of its own, such as the app's own scope or a tray panel, shows on every window of the app that sets none. iOS, Android and the web show nothing.

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // no fraction yet
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // done
```

## Next

- [Permissions](permissions.md): the system's other permissions, such as the microphone and Accessibility.
- [Haptics](haptics.md): the feedback the device plays under the user's finger.
- [Platform services](services.md): alerts, the clipboard, files, storage and networking.
- [Live Activities](live-activities.md): what the app follows, on the Lock Screen and in the Dynamic Island.
- [nsgo.yaml](building/configuration.md): the permissions a package needs.
