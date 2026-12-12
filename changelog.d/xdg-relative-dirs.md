### Fixed

- Ignore a relative `XDG_DATA_HOME`, `XDG_CACHE_HOME`, `XDG_STATE_HOME` or `HOME` on Linux when placing the app's data, cache and logs, as the XDG Base Directory specification has it, instead of putting them under the directory the app was started in
