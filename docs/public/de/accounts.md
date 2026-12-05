---
title: Anmeldung und Käufe
description: Biometrie, OAuth, Mit Apple anmelden, In-App-Käufe und Store-Bewertungen.
group: Plattformfunktionen
order: 69
---

## Biometrie

`cx.BiometricAvailability` sagt, ob Face ID, Touch ID, ein Fingerabdruck oder Windows Hello eingerichtet ist; `cx.AuthenticateBiometric` bittet den Nutzer zu bestätigen:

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

Face ID braucht `NSFaceIDUsageDescription` in `apple.info`; Android braucht `USE_BIOMETRIC`.

## Anmelden

`cx.AuthSession` meldet über die Anmeldesitzung des Systems oder den Browser bei einem OAuth-Anbieter an, nicht über eine Webansicht. Die App behält das Protokoll: Sie erzeugt PKCE-Verifier und State und prüft den Callback.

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

- Registriere beide Weiterleitungen beim Anbieter: `com.example.app:/oauth2redirect` mit einem Schema und `http://127.0.0.1:<port>/oauth2redirect` auf Desktops. Android, Windows und Linux brauchen das Schema in `url_schemes`.
- `errors.Is(err, core.AuthCancelled)` heißt, dass der Nutzer sie geschlossen hat, kein Fehlschlag.
- Gib der Sitzung ein `Timeout` oder einen Abbrechen-Button: Ein geschlossener Browser-Tab sagt nichts.
- Miniprogramme nutzen stattdessen `cx.SignInMiniProgram`, das einen Code liefert, den dein Server eintauscht.

### Cookies von Webansichten

`cx.SetWebCookies` meldet Webansichten mit Cookies an, die du schon hast, HttpOnly-Cookies eingeschlossen:

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` liest sie zurück, und `cx.ClearWebsiteData` meldet von allen Websites ab:

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Mit Apple anmelden

`cx.SignInWithApple` zeigt das Anmeldeblatt von Apple auf macOS, iOS und tvOS. Apple liefert E-Mail und Namen nur beim ersten Mal, bewahre sie also auf. Der Server prüft die Nonce des Tokens.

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

Schalte das Entitlement in `nsgo.yaml` ein; das Provisioning-Profil muss es erlauben:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## In-App-Käufe

Verkaufe über den App Store auf macOS, iOS und tvOS. Aktiviere StoreKit in `nsgo.yaml`:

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

- Zeige den `DisplayPrice` des Stores, nie deinen eigenen.
- Sende das `Signed` jeder Transaktion an deinen Server, um zu prüfen, liefere aus und rufe dann `FinishTransaction` auf.
- Registriere `OnPurchaseUpdate` beim Start: Es bekommt Verlängerungen, Genehmigungen, Erstattungen und unvollendete Transaktionen.
- `cx.CurrentEntitlements` sagt, was der Nutzer besitzt; ein Wiederherstellen-Button ruft `cx.SyncPurchases` auf.
- `cx.ManageSubscriptions` und `cx.RequestRefund` öffnen die Bildschirme von Apple.

Android, Windows, Linux und das Web antworten vorerst mit `PurchasesUnavailable`. Tests ersetzen den Store mit `nsgotest.Products` und `PurchaseAnswer`.

## Store-Bewertungen

`cx.RequestReview()` bittet den App Store oder Google Play um eine Bewertungsabfrage. Der Store entscheidet, ob er sie zeigt. Eine Android-Host-App, die NSGo einbettet, fügt die Play-Review-Bibliothek hinzu und behält ihre Klassen:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
