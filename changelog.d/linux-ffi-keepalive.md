### Fixed

- Keep Go buffers, C strings, and `GValue` pointers alive across Linux Cairo/GLib/GObject purego FFI calls and unref looked-up `GSettingsSchema` handles (#3858).
