### Fixed

- Cap total per-commit Android text RPC wait time (`textCommitBudget` alongside bounded `textTimeout`), short-circuit immediately on closed pipes, cache confirmed prepared/measured text entries per surface with unwrapped-fit reuse and generation-clean invalidation, batch `Prepare`/`Measure`/`Layout` round-trips when `FEAT_TEXT_BATCH` is negotiated, and automatically schedule re-measurement recovery after transient timeouts so blank or mismeasured text does not persist (#3806).
