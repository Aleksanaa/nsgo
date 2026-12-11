### Fixed

- Register `CGContextGetClipBoundingBox` in `loadSharedCG` and guard zero handles in `apple.DrawImageFilling` so macOS QuickLook thumbnails do not panic before canvas shader or atlas initialization (#4017).
- Coalesce concurrent Apple `gameservices.Authenticate` calls onto a single pending `GKLocalPlayer.authenticateHandler` so every overlapping caller receives the authentication result (#4022).
- Run `OnQuit` handlers and flush storage on iOS when standalone apps, multi-scene apps, and embedded `NSGoView`s enter the background, re-arming on foreground and avoiding duplicate runs on immediate termination (#3984).
