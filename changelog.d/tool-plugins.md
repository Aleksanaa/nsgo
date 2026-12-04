### Breaking

- `nsgo` builds, reloads, type-checks and tests TSX only through the TSX plugin, which an app adds to its module and enables in `nsgo.yaml` (#3155 by @oneo-me): run

  ```sh
  go get -tool github.com/nsgo-dev/nsgo/tsx/cmd/nsgo-tsx
  ```

  and add

  ```yaml
  plugins:
    github.com/nsgo-dev/nsgo/tsx/cmd/nsgo-tsx:
  ```

  An app without it still runs, compiling its TSX as it starts.
- `nsgo dev -limits` is the TSX plugin's `limits` setting (#3155 by @oneo-me): set `limits: default`, or limits such as `limits: nodes=1000,call=500ms`, under the plugin in `nsgo.yaml`, or pass `-plugin tsx.limits=default` for one run.
- `nsgo init -template tsx` and `-template mixed` are module templates (#3155 by @oneo-me): use `nsgo init -template github.com/nsgo-dev/nsgo#tsx` and `-template github.com/nsgo-dev/nsgo#tsx-mixed`.
- A web release's `nsgo.json` lists the realm's scripts, the runtime's first, in `scripts` alone, without `runtime` (#3155 by @oneo-me): a page that loads a release with its own loader reads the runtime from `scripts[0]`.

### Added

- Add tool plugins, Go tools an app's `go.mod` pins and `nsgo.yaml`'s `plugins` enables, which join `nsgo build`, `dev`, `check` and `test` through package `toolplugin`, with `-plugin name.setting=value` on `build` and `dev`, and run a module tool named `nsgo-X` as the extension `nsgo X` (#3155 by @oneo-me).
