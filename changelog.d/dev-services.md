### Added

- Start processes beside the app in `nsgo dev` with `nsgo.yaml`'s `dev.services`, in order once each `ready` address or command answers, restarted when their `watch` files or `dev.services` change and stopped with their process groups when `dev` ends, give the app `dev.env` on every target but mini programs, built into phone and web dev builds with `localhost` URLs reaching this machine, and skip both with `-services=false` (#3206 by @houko).

### Changed

- Have `nsgo dev` start Postgres and `cmd/server` beside the `server-todolist` app, which calls that server (#3206 by @houko).
