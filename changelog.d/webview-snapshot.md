### Added

- Add `Ref.Snapshot`, which renders a `WebView`'s page to a PNG, its viewport or with `WebSnapshot.FullPage` its whole document, through the platform's web view rather than the window's pixels, on macOS, iOS, Windows, Linux and Android (viewport only), answering `CodeUnavailable` elsewhere (#2984 by @houko).
