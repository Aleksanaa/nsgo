### Changed

- Isolate private App Store Connect and Developer Portal web-session endpoints behind an opt-in adapter (`NSGO_DISABLE_APPLE_WEB_SESSION=1`) with strict cache permissions, stale-cookie cleanup on 401/403, and structured drift/auth diagnostics (#3826).
