### Added

- Add `WebView.Subresources`, which lets a web view's pages load only the hosts and schemes a `core.WebSubresources` allows, refusing other scripts, images, `fetch`, WebSockets and frames as they start, on macOS, iOS, Linux, Windows and Android, and for HTML sources on the web, while Windows and Android always load `data:` and `blob:` URLs, which raise no request to refuse there; `nsgotest`'s `WebConfig` reports it (#3027 by @houko).
