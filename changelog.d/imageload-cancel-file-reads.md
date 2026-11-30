### Fixed

- Cancel in-flight local `file:` image reads when their context is cancelled, report progress across chunks, and avoid caching cancelled reads (#2793 by @jiaz).
