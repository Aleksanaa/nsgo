### Added

- Expose `Env.HasIsolatedWebDataStore` (`Environment.HasIsolatedWebDataStore`) and `Env.WebViewCapabilities` (`core.WebViewCapabilities`: `IsolatedDataStore`, `FilterNavigation`, `RestrictSubresources`, `HandleSchemes`, `Proxy`) across all targets, along with `core.ErrWebDataStoreUnsupported` and `core.ErrWebRestrictionUnsupported` wrapping `errors.ErrUnsupported` (#3814, #3816).

### Changed

- Fail closed with `core.ErrWebDataStoreUnsupported` instead of silently sharing the app's default store when a non-incognito `WebView` or named-store cookie/storage call requests a non-empty `DataStore` on targets without isolated data stores (Android, HarmonyOS, Web, and Apple platforms before macOS 14 / iOS 17) (#3814).
- Fail closed with `core.ErrWebRestrictionUnsupported` on the web target when a `WebView` requests restrictions the browser iframe cannot enforce (`ServeScheme`, `Subresources` on external URLs, `Proxy`, or restricted `Access` navigation/scheme allowlists on external cross-origin URLs) while preserving guarded `srcdoc` HTML and unrestricted URLs (#3816).
