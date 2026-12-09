### Breaking

- `nsgo keygen` prints update keys alone; existing update and TSX signing keys stay valid (#3156 by @oneo-me).
- `project.Config.ParseCapabilities` is gone, as `project` no longer reads capabilities (#3156 by @oneo-me): a tool reading them takes nsgo-tsx's plugin settings from `Config.ParsePlugins`.

### Added

- Add package `updater/updatekey`, the text form of the keys that sign an app's updates, which `nsgo keygen` prints and `updates.key` and `NSGO_UPDATES_KEY` hold (#3156 by @oneo-me).
- Add `project.Config.VersionCode`, a build's number as Android's `versionCode` gives it (#3156 by @oneo-me).
