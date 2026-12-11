### Security

- Bind Linux WebKitGTK bridge messages to per-navigation generation tokens and document-start URLs so stale in-flight messages during rapid cross-origin navigations or redirects are dropped instead of attributed to the new page (#3813).

### Added

- Add `core.Ref.EvaluateContext`, `core.WebEvaluateTimeout`, `core.ErrWebPageLeft`, `core.ErrWebViewClosed` and `core.ErrWebEvaluateTimeout` for cancellable, bounded web view script evaluation (#3815).

### Fixed

- Settle pending `core.Ref.Evaluate` callbacks exactly once when a web view unmounts or closes, lacks `Env.HasWebView()`, times out on a vanished bridge or unresolved Promise, or receives a late reply after settlement (#3815).
