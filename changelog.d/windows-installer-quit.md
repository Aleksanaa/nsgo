### Added

- `windows.before_uninstall` in `nsgo.yaml`, the arguments the Windows uninstaller runs the installed app with before it removes anything, such as `[--restore]` (#3714).

### Fixed

- Let a running app quit, its `OnQuit` and `Cleanup` functions included, before the Windows setup or uninstaller ends it (#3714).
- Remove the entry `desktop.SetLaunchAtLogin` made when the Windows uninstaller removes the app (#3714).
