### Added

- Let `nsgo init` take NSGo's module templates by name, such as `nsgo init -template server-todolist` (#PR by @houko).

### Changed

- Write NSGo's module templates at the `nsgo` tool's own version, or `main`'s for a development build, rather than the latest release, also for `github.com/nsgo-dev/nsgo#<name>` without a version (#PR by @houko).
