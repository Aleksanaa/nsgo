### Fixed

- Supply a localized dismissal button for alerts shown with no actions so Android, HarmonyOS, iOS, web and mini programs share the same `-1` dismissal contract without hard-coded English labels or `"a":null` JSON (#4047).
- Replace `core.InstallUpdateInBackground`'s fixed 10-minute total download timeout with a 60-second progress stall watchdog and resume interrupted update downloads via HTTP `Range` and `If-Range` (#4033).
- Answer unsupported service requests on the terminal (`tui`) backend as unavailable instead of dropping them so file, disk space, image picker, permission, sensor, biometric, auth, share and save callbacks complete promptly (#4042).
