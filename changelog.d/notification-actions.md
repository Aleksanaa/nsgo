### Added

- Give notifications buttons and text replies with `core.Notification.Actions`, heard through `cx.OnNotificationAction` without bringing the app to the front, on macOS, iOS, watchOS, Android, Windows and Linux where the notification server offers them, reported by `Env.CanNotificationActions` and `Env.CanNotificationReply`, and chosen in tests with `nsgotest`'s `App.ChooseNotificationAction` (#3008 by @houko).
