### Breaking

- TSX moves out of NSGo into [nsgo-tsx](https://github.com/nsgo-dev/nsgo-tsx), a module of its own with its plugin, templates and examples (#3157 by @oneo-me, #3535): when upgrading a TSX app from v0.5.0 or earlier, replace `github.com/nsgo-dev/nsgo/tsx` with `github.com/nsgo-dev/nsgo-tsx/pkg/tsx`.

  For old `github.com/nsgo-dev/nsgo/tsx/...` imports, keep the suffix under `github.com/nsgo-dev/nsgo-tsx/pkg/`: `compiler`, `bundler`, `tsxtest`, `ui`, `ui/chat`, `ui/richeditor`, `editor`, `diff`, `textview`, `richeditor` and `terminal` all keep their names. The old `github.com/nsgo-dev/nsgo/tsx/pkg` instead becomes `github.com/nsgo-dev/nsgo-tsx/pkg/nsgopkg`; use `nsgopkg` to qualify its names.

  In the app's module, drop the old tool if it is pinned, add the new one and tidy the dependencies:

  ```sh
  go mod edit -droptool=github.com/nsgo-dev/nsgo/tsx/cmd/nsgo-tsx
  go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
  go mod tidy
  ```

  Enable the new plugin in `nsgo.yaml` (replace the old plugin entry if present) and move any `theme`, `tailwind`, `status_bar`, `capabilities` and `limits` settings under it:

  ```yaml
  plugins:
    github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
      theme: theme.json
      tailwind:
        colors: { brand: { 500: "#7c3aed" } }
      status_bar:
        foreground: light
      capabilities:
        host: [greet]
      limits: default
  ```

  Use `nsgo init -template github.com/nsgo-dev/nsgo-tsx#tsx myapp` instead of the built-in `tsx` template. On the same module path, `#mixed` replaces `tsx-mixed` and `#server-todolist` replaces `server-tsx-todolist`; `#notes` and `#plugin` are also available.

  In the app's module, use `nsgo tsx keygen`, `nsgo tsx certify`, `nsgo tsx publish -cert …`, `nsgo tsx verify`, `nsgo tsx revoke`, `nsgo tsx manifest` and `nsgo tsx verify-manifest` for TSX package and manifest signing. Store publishing still uses `nsgo publish`.
