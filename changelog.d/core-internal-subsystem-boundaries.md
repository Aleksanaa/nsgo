### Changed

- Document `core`'s seven internal subsystem boundaries and `Scope`'s reactive-owner vs. explicit-resource lifetime contracts in `docs/architecture/layers.md`, extract cohesive internal packages (`core/internal/parse`, `core/internal/scheduler`, `core/internal/scroll`, `core/internal/text`) behind `core`'s facade without changing public APIs, and enforce both the `core/internal/*` package DAG and per-file subsystem import boundaries in CI (#3764).
