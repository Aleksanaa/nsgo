### Breaking

- Name a `chat.Composer`'s editor and suggestion list after its `TestID`, as `TestID-input` and `TestID-suggestions`, so two composers' editors differ; tests that find a composer with a `TestID` by `id:composer` find it by `id:<TestID>-input` instead (#2971 by @houko).

### Added

- Give `chat.Composer` its editor's `Ref`, `OnFocus`, `OnBlur`, `OnSelectionChange` and `OnCaretMove`, so an app can focus it and follow its caret (#2971 by @houko).
