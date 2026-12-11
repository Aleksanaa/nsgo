### Security

- Allowlist terminal OSC 8 and detected URL link schemes (`http`, `https`, `mailto`, `tel`, the app's `nsgo.yaml` `url_schemes`, and `View.LinkSchemes`) through `core.CheckLinkURL` in `base/terminal` and `ui/terminal` before calling `Scope.OpenURL` (#3959).
