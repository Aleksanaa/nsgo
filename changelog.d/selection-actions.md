### Added

- Add the app's own items to the native selection menu of a selectable `core.View` on iOS, iPadOS and macOS with `SelectionActions` or `SelectionActionsFunc`, each a `Name` and a `Label`, and receive the chosen one in `OnSelectionAction`; tests choose them with `nsgotest.App.SelectionAction` (#3251 by @iFwu).

### Fixed

- Clear a selection area's selection when the app focuses an input, and hide its edit menu before a pointer's secondary click opens the app's context menu, on iOS and iPadOS (#3251 by @iFwu).
