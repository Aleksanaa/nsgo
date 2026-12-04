### Added

- Open and close a chat transcript's find bar from an app's own button or menu with `ConversationState.OpenSearch` and `CloseSearch`, which give the focus back as Mod+F and Escape do (#2974 by @houko).

### Fixed

- Stop Escape in a chat find bar from focusing where an earlier Mod+F found the focus after the search was closed through `Search().Close` (#2974 by @houko).
