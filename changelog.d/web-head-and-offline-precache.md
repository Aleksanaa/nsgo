### Breaking

- Change `project.WebConfig.Offline` from `bool` to `project.WebOfflineConfig` so `web.offline` supports both boolean and selective-precache mapping forms in `nsgo.yaml` (#2689): in Go tools reading `project.Config`, replace `cfg.Web.Offline` checks with `cfg.Web.Offline.Enabled` (and set `project.WebOfflineConfig{Enabled: true, PrecacheAll: true}` instead of `true`).

### Added

- Add `web.head` in `nsgo.yaml` to insert validated `<script>`, `<meta>` and `<link>` tags at the start of `<head>` before the web loader in release and dev builds (#2689).
- Allow `web.offline` in `nsgo.yaml` to take `precache` globs and `runtime: cache-first` so only core files and matching resources download during service worker install while other verified assets cache on first fetch (#2689).
