### Added

- Choose a notification's sound with `core.Notification.Sound`: a sound file in the app's resources on macOS, iOS, watchOS, Android, Linux and MSIX-packaged Windows apps, or a sound the platform names on Windows and Linux, also for notifications scheduled while the app does not run, reported by `Env.CanNotificationSound` and recorded in `nsgotest`'s `App.Notifications` (#3026 by @houko).
