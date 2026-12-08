### Added

- Create, list, revoke and check roles for App Store Connect API keys via a cached Apple web session (`nsgo publish apple api-keys create|list|revoke|check`) and verify the configured key's role before uploading with `-check-role` on `nsgo publish ios|macos`, `nsgo publish -store appstore` and `nsgo publish games` (#2637).
