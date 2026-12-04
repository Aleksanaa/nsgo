### Breaking

- `nsgo.yaml` refuses top-level `theme`, `tailwind` and `status_bar`, which are nsgo-tsx's plugin settings now, and `nsgo dev -preview` no longer offers the app's theme (#3207 by @oneo-me): move them under the plugin, unchanged

  ```yaml
  plugins:
    github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
      theme: theme.json
      tailwind:
        colors: { brand: { 500: "#7c3aed" } }
      status_bar:
        foreground: light
  ```
