### Security

- Allowlist untrusted content link schemes (`http`, `https`, `mailto`, `tel`, the app's `nsgo.yaml` `url_schemes`, and per-component `LinkSchemes`) through `core.CheckLinkURL` in `base/textview`, `base.Link`, `ui.Link`, `base/richeditor` click handling and web `<a href>` rendering, and refuse `search-ms:`, `search:`, `ms-msdt:` and `ms-officecmd:` in `core.CheckURL` (#3959).

### Fixed

- Compare `http` and `https` schemes case-insensitively in the web backend's `OpenURL` so upper- or mixed-case web URLs open in a new tab instead of navigating the app's own tab away (#3986).
