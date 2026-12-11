### Fixed

- Run macOS context and tray menu tracking on the main run loop outside `_dispatch_main_q` and schedule `apple.OnMain` on `CFRunLoop` common modes one task per turn so open menus and nested modal loops do not stall `OnMain` or `OnMainSync` (#3839).
