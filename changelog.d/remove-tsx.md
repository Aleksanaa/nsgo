### Breaking

- TSX moves out of NSGo into [nsgo-tsx](https://github.com/nsgo-dev/nsgo-tsx), a module of its own with its plugin, templates and examples (#3157 by @oneo-me): in a TSX app, drop the old plugin and add the module and its plugin

  ```sh
  go mod edit -droptool=github.com/nsgo-dev/nsgo/tsx/cmd/nsgo-tsx
  go get github.com/nsgo-dev/nsgo-tsx
  go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
  ```

  enable the plugin under its new path in `nsgo.yaml`, keeping its settings, such as `limits` and `capabilities`,

  ```yaml
  plugins:
    github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
  ```

  and import `github.com/nsgo-dev/nsgo-tsx/...` in place of `github.com/nsgo-dev/nsgo/tsx/...`, such as `github.com/nsgo-dev/nsgo-tsx/compiler` for `github.com/nsgo-dev/nsgo/tsx/compiler`. New TSX apps start with `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx`, or `#mixed` for one whose TSX imports Go of its own. `nsgo init` no longer takes `tsx` and `tsx-mixed` by name, and the `server-tsx-todolist` template moves to nsgo-tsx too.
