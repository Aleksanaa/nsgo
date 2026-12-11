### Fixed

- Pass `--env NSGO_RESTART_GUARD=1` to `/usr/bin/open` when restarting a macOS `.app` bundle so restart-loop protection works across Launch Services relaunches (#3863).
