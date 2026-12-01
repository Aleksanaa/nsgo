### Added

- Frost the desktop and the windows behind a transparent panel or window on macOS through a view whose backdrop blur names an `IOS.BackdropMaterial`, within the view's corner radius and with nothing drawn outside it, as a recorder's controls or a launcher's card do (#2862 by @houko).

### Changed

- Blend a view's `IOS.BackdropMaterial` behind the window in a transparent window or panel on macOS, so it shows the blurred desktop rather than the app's own drawing behind it; give a view over the app's drawing a blur by its radius alone to keep blurring that drawing (#2862 by @houko).
