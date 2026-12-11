### Fixed

- Clear stale `Available` version and `Notes` in `updater.Status` when switching release channels on macOS, Windows, Linux, and Android, and trigger a Sparkle background check on macOS when automatic checks are enabled (#3981).

### Security

- Share one HTTPS URL and redirect validator (`imageload.ParseHTTPSURL`, `imageload.ResolveRedirect`, `imageload.FollowHTTPSRedirects`, and `imageload.IsRedirectStatus`) across the appcast fetch, package download, and checked image loader, enforcing URL canonicalization, backslash rejection, redirect caps, and downgrade protection consistently (#3990).
