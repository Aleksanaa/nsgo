### Fixed

- Answer the permissions a test answers (`PermissionAnswers`, `NotificationAnswer`, `GrantPermission`) from `nsgotest`'s model under `nsgo test -target` too, with the notifications they allow, so a request no longer waits on the system's prompt on an unattended machine (#3090 by @houko).
