### Fixed

- Sign iOS, tvOS, watchOS and extension bundles with explicit `keychain-access-groups` (`<TEAM>.<bundle id>` by default, matching Xcode automatic signing) instead of copying a provisioning profile's `<TEAM>.*` wildcard, and pin `core.Secrets` on those platforms to an explicit `kSecAttrAccessGroup` with one-time migration from legacy wildcard entries (#2703).

### Added

- Add `apple.keychain_access_groups` in `nsgo.yaml` to declare explicit Apple keychain access groups validated against signing profiles, including temporary `"*"` entries for migrating secrets from earlier wildcard-signed IPAs (#2703).
