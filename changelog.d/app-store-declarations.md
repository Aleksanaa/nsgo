### Added

- Sync App Store Connect age rating, content rights, non-exempt encryption declarations/documents and custom EULA idempotently from `store/app_store/declarations.yaml` in `nsgo publish -store appstore` (with `-dry-run` diffing and automatic suppression of the `compliance.app_store.age_rating` reminder) (#2619).
