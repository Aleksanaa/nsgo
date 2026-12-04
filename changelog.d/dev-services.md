### Added

- Start processes beside the app in `nsgo dev` with `nsgo.yaml`'s `dev.services`, in order once each `ready` address answers, restarted when their `watch` files change and stopped with their process groups when `dev` ends, give the apps it starts on this machine `dev.env`, and skip both with `-services=false` (#3206 by @houko).

### Changed

- Have `nsgo dev` start Postgres and `cmd/server` beside the `server-todolist` and `server-tsx-todolist` apps, which call that server on the desktop and the simulators (#3206 by @houko).
