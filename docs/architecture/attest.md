# Device attestation

Issue [#2681](https://github.com/nsgo-dev/nsgo/issues/2681) adds native device attestation so apps and games can prove to their servers that requests come from a genuine binary on a genuine device.

## Package split

- **`attest`** is the client package beside `gameservices`, `cloud`, `audio` and `gamepad`. Apps that do not import `attest` link neither `DeviceCheck.framework` nor Play Integrity bridge code ([what an app links](layers.md#what-an-app-links)). `core` holds only the `Attester` interface alias and `RootOptions.Attest` / `core.AttestOf` for `nsgotest`'s per-app fake.
- **`attest/appattest`** is a pure-Go standard-library verifier for Apple App Attest attestations and per-request assertions. Servers import it directly without pulling in `core`, `internal/driver` or platform bindings, and client apps that import `attest` alone do not link `crypto/x509` or Apple's embedded root certificate. Android Play Integrity tokens are decoded by Google's Play Integrity server API.

## Public API

### Client (`attest`)

- `Supported(cx *core.Scope) bool` reports whether the platform and runtime can perform device attestation here.
- Apple App Attest (`DCAppAttestService`, iOS 14+, macOS 11+, tvOS 15+):
  - `GenerateKey(cx, done func(keyID string, err error))`
  - `AttestKey(cx, keyID string, clientDataHash []byte, done func(attestation []byte, err error))`
  - `Assert(cx, keyID string, clientDataHash []byte, done func(assertion []byte, err error))`
- Apple DeviceCheck (`DCDevice`):
  - `DeviceToken(cx, done func(token []byte, err error))`
- Android Play Integrity Standard API:
  - `IntegrityToken(cx, requestHash string, done func(token string, err error))`
- Errors: `ErrUnsupported`, `ErrUnavailable`, `ErrInvalidInput`, `ErrInvalidKey`.

Every callback runs on `cx`'s engine goroutine through `core.Scope.Post` so frames never block and disposed scopes are skipped. `AttestKey` and `Assert` require a non-empty `keyID` and a 32-byte SHA-256 `clientDataHash`.

### Server verifier (`attest/appattest`)

- `VerifyAttestation(attestation []byte, keyID string, clientDataHash []byte, appID string, opts *Options) (*Attestation, error)` verifies CBOR structure (`fmt == "apple-appattest"`), X.509 certificate chain to Apple's embedded App Attestation Root CA (`AppleRootCertificate`), leaf extension `1.2.840.113635.100.8.2` nonce against `SHA-256(authData || clientDataHash)`, public-key hash against `keyID`, RP ID hash against `SHA-256(appID)`, `counter == 0`, AAGUID environment (`Production`, `Development` or `AnyEnvironment`), credential ID, and COSE P-256 public key coordinates.
- `VerifyAssertion(assertion []byte, clientDataHash []byte, publicKey *ecdsa.PublicKey, appID string, previousCounter uint32) (*Assertion, error)` verifies CBOR structure, RP ID hash, ECDSA-SHA256 signature over `SHA-256(SHA-256(authenticatorData || clientDataHash))`, and strictly increasing `counter > previousCounter` (returning `ErrCounterReused` on replay).

## Platform backends and packaging

| Target | `attest.Supported(cx)` | Backend | `nsgo.yaml` |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | True when `DeviceCheck.framework` loads and `DCAppAttestService.sharedService.isSupported` or `DCDevice.currentDevice.isSupported` is true | `purego` + `objcblock` (`attest_apple.go`), zero cgo, lazy `dlopen` | `apple.app_attest: development\|production` claims `com.apple.developer.devicecheck.appattest-environment` in Xcode, iOS signing and Mac App Store builds |
| Android | True when `com.google.android.play.core.integrity.IntegrityManagerFactory` is on the classpath and `android.play_integrity_project` is set (`capAttest = 8` in the fifth capability byte) | `internal/driver` attestation JSON bridge (`extAttest = 17` / `msgAttestReport = 45`) backed by `Attestation.java` reflecting onto the Play Integrity Standard API (`prepareIntegrityToken` once per process with concurrent request coalescing and automatic single re-prepare on `INTEGRITY_TOKEN_PROVIDER_INVALID`, then `request`) | `android.play_integrity_project: <cloud project number>` writes `<meta-data android:name="dev.oneo.nsgo.play_integrity_project" android:value="..." />` to `AndroidManifest.xml` |
| Windows, Linux, Web, watchOS, mini programs, HarmonyOS | False | Unsupported stubs (`attest_other.go`) answering `ErrUnsupported` | — |

## Testing with `nsgotest`

Each `nsgotest.App` owns an isolated fake (`nsgotest/attest.go`) wired through `core.RootOptions.Attest`:

- `App.SetAttestSupported(bool)` (defaults to false).
- `App.SetAttester(core.Attester)` to plug in a custom implementation (such as a real ECDSA P-256 test signer verified with `attest/appattest`).
- `App.SetAttestError(error)` and `App.SetAttestResponses(attestation, assertion, deviceToken, integrityToken)`.
- `App.AttestKeyRequests()`, `App.AttestAssertRequests()`, and `App.AttestIntegrityRequests()`.
