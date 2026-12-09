### Added

- `file_types` entries now accept `folders: true` without extensions, registering `public.folder` with `LSHandlerRank: Alternate` in macOS `Info.plist` (so `desktop.AddRecentFile` keeps folders in Open Recent and the Dock menu) and `inode/directory` in Linux desktop entries (#3596).
