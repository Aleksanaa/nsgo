### Fixed

- Remove `sync.Map` allocations and locks from Apple CoreAudio's real-time PCM render callback and stop Windows WASAPI from dropping auto-reset buffer events or blocking on `Position()` RPCs (#3837).
