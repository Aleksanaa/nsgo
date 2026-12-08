### Added

- Add `nsgo publish vitals` to report post-release Google Play crash/ANR rates and error clusters and App Store Connect performance metrics, diagnostic signatures and TestFlight crash/feedback counts, gate CI with exit code 7 against flag or `store.vitals` thresholds, watch releases with optional `-on-breach halt|pause` rollout stopping, and upload native debug symbols (`nativeCode`) with Google Play App Bundle releases (#2634).
