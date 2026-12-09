### Fixed

- Application menu editing roles with `OnSelect` now register their shortcuts on Windows and Linux (and in `nsgotest` headless), routing presses to the focused input or web view first and falling back to `OnSelect` when none takes the action (#3599).
