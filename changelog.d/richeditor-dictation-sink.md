### Fixed

- Keep `base/richeditor`'s hidden input sink alive across continuous voice dictation past 256 bytes and skip re-applying iOS input text attributes and keyboard traits when only `InputConfig.Content` changes (#3247 by @iFwu).
