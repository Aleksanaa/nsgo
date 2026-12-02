### Added

- Add `apple.share_open_app`, which has the iOS share extension open the app at `<first url_scheme>://nsgo-share` once a share is saved instead of saying to open it, falling back to the confirmation if the app does not open; it calls `UIApplication` from the extension, an App Review risk the app opts into (#2921 by @houko).
