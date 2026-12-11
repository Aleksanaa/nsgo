### Fixed

- Serialize native `storage.json` reads and writes with a cross-process advisory lock (`storage.json.lock`), unique `0600` temp files in `0700` directories with parent-directory fsync on Unix, delta merging under the lock, and checked `WriteErr` error reporting so concurrent processes do not corrupt or clobber keys and failed writes leave in-memory state intact (#3842).
