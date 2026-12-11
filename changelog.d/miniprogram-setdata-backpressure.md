### Fixed

- Chunk and pace mini-program `setData` calls under a 256 KiB payload budget, emit incremental indexed child diffs, coalesce scroll and touch moves per frame, unregister global host listeners on `stop()`, bound and unlink temporary image and canvas files in `USER_DATA_PATH`, and skip unused op and CSS serialization in mini games (#3847).
