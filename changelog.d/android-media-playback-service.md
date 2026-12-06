### Added

- Add `android.media_playback: true` in `nsgo.yaml` and `MediaPlaybackService` (`foregroundServiceType="mediaPlayback"`) on top of Android's `NowPlaying` `MediaSession` backend to keep playback and `NsgoEngine` alive in the background, reporting `Env.CanShowNowPlaying` only when the service is declared.
