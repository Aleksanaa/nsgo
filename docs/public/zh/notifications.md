---
title: 通知
description: 请求显示通知的权限，显示、定时和关闭通知，为通知加上按钮和回复，在应用图标上显示数字和任务进度并接收点按。
group: 平台功能
order: 73
---

## 权限

`cx.RequestNotificationPermission` 在用户做需要通知的操作时请求显示通知的权限，第一次会显示系统弹窗，并以 `core.NotificationPermission` 回答：`NotificationsGranted`、`NotificationsDenied`，或在平台或构建版本不显示通知时为 `NotificationsUnavailable`。iOS 和 Android 只会询问一次，浏览器也会拒绝用户没有触发的弹窗，所以要在用户做需要通知的操作时再请求。`cx.NotificationPermission` 不打扰用户地读取结果。

```go
cx.RequestNotificationPermission(func(p core.NotificationPermission) {
	if p == core.NotificationsGranted {
		cx.ShowNotification(core.Notification{ID: "chat:42", Title: "Ada", Body: "一起吃午饭？"}, nil)
	}
})
```

## 显示通知

`cx.ShowNotification` 显示一条通知，应用在前台时也显示，并替换同一 `ID` 的通知；`Silent` 让通知不带系统的声音和振动。它通过 `done` 回答系统是否接受了这条通知，没有权限时为 false；对于没有 ID 或标题的通知，它返回 `core.ErrNotification`，且不调用 `done`。`cx.CloseNotification` 移除 ID 指定的通知。

```go
err := cx.ShowNotification(core.Notification{ID: "sync", Title: "已同步", Body: "12 条笔记"}, func(shown bool) {})
cx.CloseNotification("sync")
```

`Sound` 选择通知播放的声音，代替系统默认声音，让用户不看屏幕也能分辨事件：`File` 是 `resources/` 下的声音文件，写它在那里的路径（`"sounds/approval.caf"`）；`Name` 是平台自己命名的声音。系统在显示通知时播放它，应用未运行时用 `At` 定时的通知也一样，并在专注模式或勿扰模式让通知静音时不播放；`Silent` 优先于它。

```go
cx.ShowNotification(core.Notification{ID: "approval:42", Title: "需要批准",
	Sound: core.NotificationSound{File: "sounds/approval.caf", Name: "Notification.Reminder"}}, nil)
```

| 平台 | `File` | `Name` |
| --- | --- | --- |
| macOS、iOS、watchOS（在应用包中） | `.caf`、`.aiff` 或 `.wav`，不超过 30 秒 | 不支持 |
| Android | 系统能播放的文件，作为以该文件命名的专属通知渠道的声音，用户可以在系统设置中更改 | 不支持 |
| Windows | 仅在 MSIX 包中：`.m4a`、`.mp3`、`.wav`、`.wma`、`.aac` 或 `.flac` | `ms-winsoundevent` 声音（`Notification.Reminder`、`Notification.SMS`） |
| Linux | 通知服务器播放声音时，通过 `sound-file` 提示 | [freedesktop 声音名称](https://specifications.freedesktop.org/sound-naming-spec/latest/)（`message-new-instant`），通过 `sound-name` |
| tvOS、Web、小程序 | 不支持 | 不支持 |

平台不支持所给的那一项时播放默认声音；两项都设置，可以覆盖未打包的 Windows。`cx.Env().CanNotificationSound()` 说明当前平台是否播放 `Sound`；对于不是 `resources/` 下路径的 `File`，`ShowNotification` 返回 `core.ErrNotification`。测试在 `app.Notifications` 中读取请求的声音。

`cx.CloseNotifications` 移除应用显示过的所有通知，并取消它定时的通知。在 macOS、iOS、watchOS、Windows 和 Android 上，这也包括之前运行留在通知中心、操作中心或通知栏里的通知；在 Linux 和 Web 上，它只能移除或取消本次运行显示和定时的通知。应用的窗口已经显示了通知所说的内容时，在应用回到前台时调用它：

```go
cx.Effect(func() {
	if cx.Env().Lifecycle() == core.LifecycleActive {
		cx.CloseNotifications()
		cx.SetBadge(0)
	}
})
```

## 定时通知

`At` 晚于当前时间的通知会被定时；用同一 `ID` 再次调用 `cx.ShowNotification` 会改动它的时间，在它显示之前调用 `cx.CloseNotification` 会取消它。`Repeat` 让它每天在 `At` 的时刻显示，或者每周在 `At` 的星期几的那个时刻显示，从下一个这样的时刻开始，按设备的时区计算。`cx.Env().CanScheduleNotifications()` 说明平台是否能定时：在应用包中运行的 macOS、iOS 和 watchOS 应用、Android 和 Windows 会由系统定时，应用未运行时也会显示（Windows 会在运行期间衔接每日和每周重复，并在下次启动时重新安排）；Linux 和 Web（在浏览器支持 `Notification` 时）在应用或页面运行期间保持定时。在其他平台上（tvOS 仅支持图标角标，小程序无本地系统通知），`done` 回答 false。

```go
cx.ShowNotification(core.Notification{ID: "review", Title: "有卡片要复习", At: due}, nil)
cx.ShowNotification(core.Notification{ID: "habit", Title: "练习",
	At: time.Date(2026, 1, 1, 9, 0, 0, 0, time.Local), Repeat: core.NotificationDaily}, nil)
```

手机处于低电耗模式时，Android 可能在定时通知的时间过后几分钟才显示它；需要准时显示的应用（如闹钟）要在 `android.permissions` 中列出 `android.permission.SCHEDULE_EXACT_ALARM`，从 Android 12 起由用户在系统设置中授予；或者列出 `USE_EXACT_ALARM`，Google Play 只允许闹钟和日历应用使用它。被强行停止的 Android 应用，它的定时通知要等到下次启动时才会显示。验证进程结束后的投递时，先等 `ShowNotification` 回调返回 true，再结束应用进程，不要强行停止整个应用包。

## 点按

`cx.OnNotificationPress` 在设置它的组件存活期间，以用户点按的通知的 `ID` 调用函数，并把应用带到前台。启动应用的那一次点按会交给第一个注册的处理函数。把点按要打开的内容记在 `ID` 里（如 `"chat:42"`），因为点按也可能重新启动应用。在 Windows 上，只有由安装程序放进开始菜单的应用才会被点按重新启动；以其他方式运行的应用只在运行期间收到点按。

```go
cx.OnNotificationPress(func(id string) { openChat(strings.TrimPrefix(id, "chat:")) })
```

从 Android 13 起请求权限的 Android 应用要在 `nsgo.yaml` 的 `android.permissions` 中列出 `android.permission.POST_NOTIFICATIONS`。

## 按钮和回复

`Actions` 为通知加上按钮，让用户不打开应用就能在通知上作答。选择其中一个会关闭通知，并以 `core.NotificationResponse` 调用 `cx.OnNotificationAction` 的函数：通知的 `ID`、按钮的 `ID`，以及 `Reply` 按钮里输入的 `Text`。它让应用留在原处，无论在后台还是未运行：macOS 和 iOS 会为此在后台启动应用，Windows 上由安装程序放进开始菜单的快捷方式启动；在任何处理函数注册之前的选择，包括启动应用的那一次，会交给第一个注册的处理函数。在 Android 上，应用未运行时做出的选择会在它下次启动时送达。点按通知本身仍交给 `OnNotificationPress`。`Destructive` 在 Apple 平台上把按钮显示为红色，在 Windows 11 上显示为警示按钮。

```go
cx.OnNotificationAction(func(r core.NotificationResponse) {
	switch r.ActionID {
	case "allow", "deny":
		answerTool(r.NotificationID, r.ActionID == "allow")
	case "reply":
		sendMessage(r.NotificationID, r.Text)
	}
})
cx.ShowNotification(core.Notification{ID: "tool:42", Title: "运行 `make test`？", Actions: []core.NotificationAction{
	{ID: "allow", Title: "允许一次"},
	{ID: "deny", Title: "拒绝", Destructive: true},
	{ID: "reply", Title: "回复", Reply: true, ReplyPlaceholder: "告诉智能体"},
}}, nil)
```

| 平台 | 按钮 | 回复 |
| --- | --- | --- |
| macOS、iOS、watchOS（在应用包中） | 支持 | 支持 |
| Android | 支持 | 支持 |
| Windows | 最多五个 | 支持 |
| Linux | 通知服务器列出 `actions` 时 | 第一个回复按钮，在服务器列出 `inline-reply` 时，如 KDE Plasma |
| tvOS、Web、小程序 | 不支持 | 不支持 |

`cx.Env().CanNotificationActions()` 和 `cx.Env().CanNotificationReply()` 说明当前平台支持哪些；不显示按钮的地方，通知不带按钮显示；不支持回复的地方，回复按钮是普通按钮，`Text` 为空，所以要在应用里也提供同样的选择。Web 页面的通知没有按钮，浏览器只为 service worker 的通知显示按钮。对于没有 ID 或标题、或与其他按钮 ID 重复的按钮，`ShowNotification` 返回 `core.ErrNotification`。测试用 `app.ChooseNotificationAction(id, action, text)` 选择 `app.Notifications` 中某条通知的按钮，就像 `app.PressNotification` 点按通知一样。

## 图标角标

`cx.SetBadge` 在应用图标上显示数字：macOS 是程序坞图标，iOS 是主屏幕图标（需要通知权限），Windows 是任务栏按钮，兼容 Unity 的 Linux 启动器，以及已安装的 Web 应用。0 或更小的数字会清除它。macOS 应用在查询或请求通知权限、或显示通知之前，程序坞角标不需要任何权限；此后，在当次及之后的运行中，只有用户在系统设置中允许该应用的标记时程序坞才显示角标，`cx.RequestNotificationPermission` 会连同提醒一起请求它。没有 Linux 角标接口的启动器和 Android 没有可以设置的数字；Android 启动器会标记有通知显示的应用。

```go
cx.SetBadge(len(unread.Get()))
```

## 任务进度

`cx.SetTaskProgress` 在应用图标上显示一个耗时任务的进度：macOS 是程序坞图标上的进度条，Windows 是任务栏按钮，以及兼容 Unity 的 Linux 启动器。它不需要权限，并与角标同时显示。`TaskProgressNormal` 显示 `Value`，即 0 到 1 之间的完成比例；`TaskProgressPaused` 和 `TaskProgressError` 在 Windows 和 macOS 上用颜色区分；`TaskProgressIndeterminate` 在 Windows 上会滚动，在 macOS 和 Linux 上是静止的半满进度条；零值 `TaskProgress` 会清除它。在 Windows 上，进度显示在该作用域所在窗口的按钮上；在没有自己任务栏按钮的地方设置的进度，例如应用自身的作用域或托盘面板，会显示在应用中所有没有自己进度的窗口上。iOS、Android 和 Web 不显示任何内容。

```go
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressIndeterminate}) // 还没有完成比例
cx.SetTaskProgress(core.TaskProgress{State: core.TaskProgressNormal, Value: .43})
cx.SetTaskProgress(core.TaskProgress{}) // 完成
```

## 下一步

- [系统权限](permissions.md)：系统的其他权限，例如麦克风和辅助功能。
- [触感反馈](haptics.md)：设备在用户手指下播放的反馈。
- [平台服务](services.md)：警告框、剪贴板、文件、存储和网络。
- [实时活动](live-activities.md)：应用跟随的事，显示在锁屏和灵动岛里。
- [构建与发布](building/index.md)：应用包需要的权限。
