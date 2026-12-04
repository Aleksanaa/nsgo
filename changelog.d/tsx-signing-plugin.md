### Breaking

- Signed TSX packages are signed, verified and revoked with the commands of nsgo-tsx's plugin, which `nsgo tsx` runs in a module whose `go.mod` declares the plugin (#3156 by @oneo-me): run `nsgo tsx keygen`, `nsgo tsx certify`, `nsgo tsx publish -cert …`, `nsgo tsx verify` and `nsgo tsx revoke`, with the same flags, in place of `nsgo certify`, `nsgo publish -cert …`, `nsgo verify` and `nsgo revoke`; `nsgo keygen` prints update keys alone, and keys either printed stay valid.
- `nsgo.yaml`'s `capabilities` is a setting of nsgo-tsx's plugin (#3156 by @oneo-me): indent it under the plugin, as

  ```yaml
  plugins:
    github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
      capabilities:
        host: [greet]
  ```
- `project.Config.ParseCapabilities` is gone, as `project` no longer reads capabilities (#3156 by @oneo-me): a tool reading them takes nsgo-tsx's plugin settings from `Config.ParsePlugins`.

### Added

- Add package `updater/updatekey`, the text form of the keys that sign an app's updates, which `nsgo keygen` prints and `updates.key` and `NSGO_UPDATES_KEY` hold (#3156 by @oneo-me).
- Add `project.Config.VersionCode`, a build's number as Android's `versionCode` gives it (#3156 by @oneo-me).
