### Breaking

- Move `ui.ShellTab.TestID` from each section's container view to its tab or action button in the bar (and the system bar item's identifier) (#3226): move any test ID meant for a section's container view to `ui.ShellTab.SectionTestID`.

### Added

- Add `ui.ShellTab.OnPress`, `ui.ShellTab.Variant` (`ui.ShellTabAccent`), `ui.ShellTab.Label`/`LabelFunc` and `ui.ShellTab.SectionTestID` so a `ui.TabShell` bar can hold action buttons alongside section tabs, and add `mobile.TabBarItem.TestID` for system tab bar item identifiers (#3226).
