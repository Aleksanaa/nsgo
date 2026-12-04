### Breaking

- `nsgo dev -limits` is the `limits` setting of nsgo-tsx's plugin (#3155 by @oneo-me): set `limits: default`, or limits such as `limits: nodes=1000,call=500ms`, under the plugin in `nsgo.yaml`, or pass `-plugin tsx.limits=default` for one run.
- A web release's `nsgo.json` lists the realm's scripts, the runtime's first, in `scripts` alone, without `runtime` (#3155 by @oneo-me): a page that loads a release with its own loader reads the runtime from `scripts[0]`.

### Added

- Add tool plugins, Go tools an app's `go.mod` pins and `nsgo.yaml`'s `plugins` enables, which join `nsgo build`, `dev`, `check` and `test` through package `toolplugin`, with `-plugin name.setting=value` on `build` and `dev`, and run a module tool named `nsgo-X` as the extension `nsgo X` (#3155 by @oneo-me).
