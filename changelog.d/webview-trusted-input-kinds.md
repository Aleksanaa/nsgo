### Added

- Give a web view's page trusted secondary, middle and double clicks, modifier keys with clicks and keys, pointer moves, drags and the wheel through `Ref.SendInput` (`WebClick`'s `Button`, `Clicks` and `Modifiers`, `WebKey`'s `Modifiers`, `WebMove`, `WebDown`, `WebUp` and `WebWheel`) on macOS, Windows and Linux, and modifier keys and drags on iOS, with `Env.CanSendWebInput` saying which input a platform gives and any other logged instead of dropped silently (#2986 by @houko).

### Fixed

- Press Delete, the arrow keys, Home, End, PageUp, PageDown and single characters through `WebKey` on macOS, which dropped them (#2986 by @houko).
