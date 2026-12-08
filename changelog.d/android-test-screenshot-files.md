### Fixed

- Copy Android target test screenshots from the app's private cache directory with `adb exec-out run-as` instead of streaming base64 chunks through `logcat`, avoiding dropped chunks on large high-DPI screenshots (#3449).
