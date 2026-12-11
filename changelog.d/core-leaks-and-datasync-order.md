### Fixed

- Remove finished owner cleanups and release animator state for `StartAnimation`, `Tween`, `Animate`, `Speak`, sensors, speech recognition, `KeepAwake`, `KeepImage`, and local service discovery (#3955).
- Drop closed window trees from `audioState.observed` when their surface root scope is disposed (#3956).
- Prune `storageWatch.keys` signals once no computation reads a key and avoid allocating signals for unwatched writes or removals (#4025).
- Serialize Android `dataSync` host commands in state-change order so concurrent `Update`, `Stop`, and `StartDataSync` calls cannot leave a stale notification or wake lock (#4020).
