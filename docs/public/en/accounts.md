---
title: Sign-in and purchases
description: Biometrics, OAuth, Sign in with Apple, in-app purchases and store reviews.
group: Platform features
order: 69
---

## Biometrics

`cx.BiometricAvailability` says whether Face ID, Touch ID, a fingerprint or Windows Hello is set up; `cx.AuthenticateBiometric` asks the user to confirm:

```go
cx.BiometricAvailability(func(kind core.BiometricKind) {
	if kind != core.BiometricNone {
		cx.AuthenticateBiometric("Confirm deleting this account", func(result core.BiometricResult) {
			if result == core.BiometricSuccess {
				deleteAccount()
			}
		})
	}
})
```

Face ID needs `NSFaceIDUsageDescription` in `apple.info`; Android needs `USE_BIOMETRIC`.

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

Android, Windows, Linux and the web answer `PurchasesUnavailable` for now. Tests stand in for the store with `nsgotest.Products` and `PurchaseAnswer`.

## Store reviews

`cx.RequestReview()` asks the App Store or Google Play for a rating prompt. The store decides whether to show it. An Android host app that embeds NSGo adds the Play Review library and keeps its classes:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
