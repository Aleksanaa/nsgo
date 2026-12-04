### Changed

- Run the `server-todolist` and `server-tsx-todolist` apps' API in their own process on SQLite under `nsgo dev`, so `nsgo dev` alone starts them without Postgres or `cmd/server`, and `SERVER_URL` points them at a running server (#3204 by @houko).
