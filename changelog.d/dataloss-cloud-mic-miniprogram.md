### Fixed

- Recognize evicted `.<name>.icloud` placeholders in `cloud.ListFiles` on Apple targets and return `cloud.ErrDownloading` (after requesting download) instead of `cloud.ErrNotFound` from `cloud.ReadFile` so apps do not overwrite undownloaded cloud saves (#4032).
- Buffer local desktop and iOS `microphone.RecordWAV` capture by duration (4 s) instead of a 64-slice count, write silence for any longer write-stall gap to preserve timing, and expose lost duration through `microphone.Recording.Dropped()` (#4034).
- Implement `WriteErr` and return load/clear exceptions in the mini program and mini game `Storage` backend so failed `setStorageSync`, `getStorageInfoSync`, `getStorageSync`, or `removeStorageSync` calls propagate errors instead of reporting silent success or starting an empty writable store (#4035).
