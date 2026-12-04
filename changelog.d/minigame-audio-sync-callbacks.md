### Fixed

- Keep a mini game running when the host calls an audio player's listeners from within play or pause, as WeChat DevTools does; resuming a player used to deadlock the Go program (#3184 by @houko).
