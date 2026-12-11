### Added

- Add `dev.oneo.nsgo.NsgoBillingBridge` and `NsgoEngine.setBillingBridge` so embedded Android Gradle hosts can wire Google Play Billing (`com.android.billingclient:billing`) to `core`'s in-app purchase API with `Transaction.Signed` carrying the Play purchase token (#4011).
