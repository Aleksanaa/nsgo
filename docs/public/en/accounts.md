---
title: Sign-in and purchases
description: Biometrics, OAuth, Sign in with Apple, in-app purchases and store reviews.
group: Platform features
order: 69
---

## Biometrics

`cx.BiometricAvailability` says whether Face ID, Touch ID, a fingerprint or Windows Hello is set up; `cx.DeviceCredentialAvailable` says whether a device passcode, PIN, pattern, Mac login password or Windows Hello credential is configured. `cx.AuthenticateBiometric` asks for biometrics alone on Apple, Android and HarmonyOS (and Windows Hello on Windows); `cx.AuthenticateUser` with `AllowDeviceCredential: true` falls back to the device credential when biometrics are unavailable, not enrolled or locked out:

```go
cx.DeviceCredentialAvailable(func(ok bool) {
	if !ok {
		return
	}
	cx.AuthenticateUser("Confirm deleting this account", core.UserAuthOptions{AllowDeviceCredential: true}, func(result core.BiometricResult) {
		switch result {
		case core.BiometricSuccess:
			deleteAccount()
		case core.BiometricLockedOut:
			showLockedOut()
		}
	})
})
```

A biometric-only request after too many failed attempts answers `core.BiometricLockedOut`; retrying with `AllowDeviceCredential: true` lets the OS unlock biometry with the device credential. Face ID needs `NSFaceIDUsageDescription` in `apple.info`; Android needs `USE_BIOMETRIC`. In headless tests, configure `nsgotest.App.BiometricAvailability`, `DeviceCredentialAvailable`, `BiometricAnswer` or `AuthenticationAnswer`, and inspect `AuthenticationRequests`.

## Signing in

`cx.AuthSession` signs in with an OAuth provider through the system's sign-in session or the browser, not a web view. The app keeps the protocol: it makes the PKCE verifier and state, and checks the callback.

```go
verifier, challenge, state := newPKCE() // the app's own
cx.AuthSession(func(redirect string) string {
	q := url.Values{"client_id": {clientID(redirect)}, "redirect_uri": {redirect}, "response_type": {"code"}, "scope": {"openid email"},
		"state": {state}, "code_challenge": {challenge}, "code_challenge_method": {"S256"}}
	return "https://accounts.example.com/authorize?" + q.Encode()
}, core.AuthSessionOptions{Scheme: "com.example.app", Path: "/oauth2redirect", Timeout: 5 * time.Minute}, func(callback string, err error) {
	if errors.Is(err, core.AuthCancelled) {
		return
	}
	if err != nil {
		showError(err)
		return
	}
	u, _ := url.Parse(callback)
	if u.Query().Get("state") == state {
		exchangeCode(u.Query().Get("code"), verifier)
	}
})
```

- Register both redirects with the provider: `com.example.app:/oauth2redirect` with a scheme, and `http://127.0.0.1:<port>/oauth2redirect` on desktops. Android, Windows and Linux need the scheme in `url_schemes`.
- `errors.Is(err, core.AuthCancelled)` means the user closed it, not a failure.
- Give the session a `Timeout` or a cancel button: a closed browser tab says nothing.
- Mini programs use `cx.SignInMiniProgram` instead, which gives a code for your server to exchange.

### Web view cookies

`cx.SetWebCookies` signs web views in with cookies you already have, HttpOnly ones included:

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` reads them back, and `cx.ClearWebsiteData` signs out of every site:

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

For a web view with a named `DataStore` (macOS 14+, iOS 17+, Windows and Linux), pass `DataStore` on `core.WebCookieFilter` and use `cx.SetWebCookiesIn`, `cx.ClearWebsiteDataIn` and `cx.DeleteWebsiteDataStore`.

## Sign in with Apple

`cx.SignInWithApple` shows Apple's sign-in sheet on macOS, iOS and tvOS. Apple gives the email and name only the first time, so keep them. The server checks the token's nonce.

```go
nonce := rand.Text() // also sent to the server, which checks the token's claim against its SHA-256
cx.SignInWithApple(core.AppleSignInOptions{FullName: true, Email: true, Nonce: nonce}, func(c core.AppleCredential, err error) {
	switch {
	case errors.Is(err, core.AppleSignInCancelled):
	case err != nil:
		showError(err)
	default:
		signInOnServer(c.IdentityToken, c.AuthorizationCode, nonce, c.GivenName, c.FamilyName, c.Email)
	}
})
cx.AppleCredentialState(savedUser, func(s core.AppleCredentialState, err error) {
	if err == nil && s == core.AppleCredentialRevoked {
		signOut()
	}
})
```

Turn on the entitlement in `nsgo.yaml`; the provisioning profile must allow it:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## In-app purchases

Sell through the App Store on macOS, iOS and tvOS. Enable StoreKit in `nsgo.yaml`:

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

```go
cx.OnPurchaseUpdate(func(t core.Transaction) { // renewals, approved purchases, other devices', refunds, and unfinished ones at launch
	verifyAndDeliver(t.Signed, func() { cx.FinishTransaction(t.ID, nil) })
})
cx.Products([]string{"com.example.pro.monthly"}, func(products []core.Product, err error) {
	if err == nil && len(products) > 0 {
		price.Set(products[0].DisplayPrice)
	}
})
cx.Purchase("com.example.pro.monthly", core.PurchaseOptions{AccountToken: userUUID}, func(t core.Transaction, err error) {
	switch {
	case errors.Is(err, core.PurchaseCancelled):
	case errors.Is(err, core.PurchasePending):
		showWaiting() // its transaction comes through OnPurchaseUpdate
	case err != nil:
		showError(err)
	default:
		verifyAndDeliver(t.Signed, func() { cx.FinishTransaction(t.ID, nil) })
	}
})
```

- Show the store's `DisplayPrice`, never your own.
- Send each transaction's `Signed` to your server to verify, deliver, then `FinishTransaction`.
- Register `OnPurchaseUpdate` at launch: it gets renewals, approvals, refunds and unfinished transactions.
- `cx.CurrentEntitlements` says what the user owns; a Restore button calls `cx.SyncPurchases`.
- `cx.ManageSubscriptions` and `cx.RequestRefund` open Apple's screens.

Standalone Android APKs do not bundle Google Play Billing ([#3111](https://github.com/nsgo-dev/nsgo/issues/3111)) and answer `PurchasesUnavailable`, as do Windows, Linux and the web; embedded Android host billing support is tracked in [#4011](https://github.com/nsgo-dev/nsgo/issues/4011). Tests stand in for the store with `nsgotest.Products` and `PurchaseAnswer`.

## Store reviews

`cx.RequestReview()` asks the App Store or Google Play for a rating prompt. The store decides whether to show it. On Android, standalone `nsgo build` APKs do not bundle Google Play SDK bytecode; an Android host app built with `nsgo build -embed` adds `com.google.android.play:review` in Gradle and keeps its classes:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

## Device attestation

Package `attest` proves to your server that requests come from your genuine binary on a genuine device: Apple App Attest (`DCAppAttestService`) and DeviceCheck (`DCDevice`) on iOS 14+, macOS 11+ and tvOS 15+, and Google Play Integrity's Standard Integrity API on Android. Check `attest.Supported(cx)` first; other targets answer `attest.ErrUnsupported`, and apps that do not import `attest` link neither framework nor bridge code.

Configure the Apple entitlement and Android Cloud project number in `nsgo.yaml`:

```yaml
apple:
  app_attest: production              # "development" or "production" (com.apple.developer.devicecheck.appattest-environment)
android:
  play_integrity_project: 123456789012 # Google Cloud project number for Play Integrity Standard API
```

On Apple platforms, generate and attest a hardware-backed key against a one-time server challenge hash, then sign each request with `attest.Assert` (or request a DeviceCheck token with `attest.DeviceToken`):

```go
attest.GenerateKey(cx, func(keyID string, err error) {
	if err != nil {
		return
	}
	challengeHash := sha256.Sum256(serverChallenge)
	attest.AttestKey(cx, keyID, challengeHash[:], func(obj []byte, err error) {
		if err == nil {
			registerKeyOnServer(keyID, obj)
		}
	})
})

reqHash := sha256.Sum256(requestBody)
attest.Assert(cx, savedKeyID, reqHash[:], func(assertion []byte, err error) {
	if err == nil {
		sendSignedRequest(savedKeyID, assertion, requestBody)
	}
})
```

On your server, import `github.com/nsgo-dev/nsgo/attest/appattest` (standard library only, no UI engine) to verify attestations and assertions against Apple's embedded App Attestation Root CA and enforce strictly increasing counters:

```go
att, err := appattest.VerifyAttestation(obj, keyID, challengeHash[:], "TEAMID.com.example.app", nil)
// Persist att.PublicKey and att.Counter (0) for keyID.

res, err := appattest.VerifyAssertion(assertion, reqHash[:], savedPubKey, "TEAMID.com.example.app", savedCounter)
// Reused counters return appattest.ErrCounterReused; persist res.Counter on success.
```

On Android, request a Play Integrity token bound to your request hash and decode it on your server with Google's Play Integrity API:

```go
attest.IntegrityToken(cx, requestHash, func(token string, err error) {
	if err == nil {
		sendRequestWithIntegrityToken(token, requestBody)
	}
})
```

Android apps using Play Integrity include `com.google.android.play:integrity` in their Gradle dependencies and keep the reflected classes when shrinking:

```proguard
-keep class com.google.android.play.core.integrity.** { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

In headless tests, configure `nsgotest.App.SetAttestSupported`, `SetAttestResponses`, `SetAttestError` or `SetAttester`.
