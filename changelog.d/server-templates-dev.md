### Changed

- Run the `server-todolist` and `server-tsx-todolist` apps' API in their own process on SQLite under `nsgo dev` when no `SERVER_URL` reaches them, as under `nsgo dev -services=false`, on a phone and on the web (#3204 by @houko).
