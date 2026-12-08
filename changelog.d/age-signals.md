### Added

- `core.RequestAgeRange` and `Env.CanRequestAgeRange` for platform age signals without collecting birth dates: Apple's Declared Age Range on iOS 26+ when `nsgo.yaml` sets `ios.declared_age_range: true` (`com.apple.developer.declared-age-range`), Google Play Age Signals on Android through an opt-in reflection hook (`AgeSignals.java`), and `nsgotest.App.AgeRangeAnswer` / `App.AgeRangeRequests` for headless tests (#2680).
