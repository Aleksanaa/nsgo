### Fixed

- Avoid panicking on embedded NUL bytes in Windows alert text, tray tooltips, dialog filters, and notification/registry UTF-16 conversions (#3978).
- Read multi-chunk message-mode named pipe launches up to a shared 1 MiB limit on Windows and reject oversized single-instance payloads with a logged reason on Windows and Unix (#3979).
- Release dismissed and failed Windows toast notifications and their COM event handlers from `toasts.shown` without letting stale callbacks evict reused notification IDs (#4026).
