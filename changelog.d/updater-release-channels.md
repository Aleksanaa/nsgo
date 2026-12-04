### Added

- Add release channels to the updater: `updater.SetChannel` and `updater.Status(cx).Channel` (and TSX's `setChannel` and `status().channel`) opt a user into a stream such as beta, which Sparkle allows through its delegate, Linux and Android honour by skipping other channels' `sparkle:channel` items, and Windows reads from its own `appcast-<target>-<channel>.xml`, and `nsgo build -release-channel` writes them (#2983 by @houko).
- Roll direct releases out in phases with `nsgo build -phased-rollout 24h`, which writes `sparkle:phasedRolloutInterval`, and which Linux and Android now apply to background checks as Sparkle does on macOS (#2983 by @houko).
- Pace automatic update checks with `updates.interval` in `nsgo.yaml`, an hour at least and a day by default, for Sparkle, WinSparkle and `updater.CheckDaily` (#2983 by @houko).

### Breaking

- `core.Scope.CheckForUpdates` takes a `core.UpdateRequest` in place of its background flag (#2983 by @houko): replace `cx.CheckForUpdates(background, done)` with

  ```go
  cx.CheckForUpdates(core.UpdateRequest{Background: background}, done)
  ```
