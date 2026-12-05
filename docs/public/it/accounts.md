---
title: Accesso e acquisti
description: Biometria, OAuth, Accedi con Apple, acquisti in-app e recensioni negli store.
group: Funzionalità di piattaforma
order: 69
---

## Biometria

`cx.BiometricAvailability` dice se Face ID, Touch ID, un'impronta o Windows Hello è configurato; `cx.AuthenticateBiometric` chiede all'utente di confermare:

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

Face ID richiede `NSFaceIDUsageDescription` in `apple.info`; Android richiede `USE_BIOMETRIC`.

## Accedere

`cx.AuthSession` accede con un provider OAuth tramite la sessione di accesso del sistema o il browser, non una vista web. Il protocollo resta all'app: crea il verifier PKCE e lo state, e verifica il callback.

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

- Registra entrambi i reindirizzamenti presso il provider: `com.example.app:/oauth2redirect` con uno schema, e `http://127.0.0.1:<port>/oauth2redirect` su desktop. Android, Windows e Linux richiedono lo schema in `url_schemes`.
- `errors.Is(err, core.AuthCancelled)` significa che l'utente l'ha chiusa, non un errore.
- Dai alla sessione un `Timeout` o un pulsante di annullamento: una scheda del browser chiusa non dice nulla.
- I miniprogrammi usano invece `cx.SignInMiniProgram`, che dà un codice da scambiare sul tuo server.

### Cookie delle viste web

`cx.SetWebCookies` fa accedere le viste web con cookie che hai già, HttpOnly compresi:

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` li rilegge, e `cx.ClearWebsiteData` esce da tutti i siti:

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Accedi con Apple

`cx.SignInWithApple` mostra il foglio di accesso di Apple su macOS, iOS e tvOS. Apple dà email e nome solo la prima volta, quindi conservali. Il server verifica il nonce del token.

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

Attiva l'entitlement in `nsgo.yaml`; il profilo di provisioning deve permetterlo:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## Acquisti in-app

Vendi tramite l'App Store su macOS, iOS e tvOS. Abilita StoreKit in `nsgo.yaml`:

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

- Mostra il `DisplayPrice` dello store, mai il tuo.
- Invia il `Signed` di ogni transazione al tuo server per verificarlo, consegna, poi chiama `FinishTransaction`.
- Registra `OnPurchaseUpdate` all'avvio: riceve rinnovi, approvazioni, rimborsi e transazioni non concluse.
- `cx.CurrentEntitlements` dice cosa possiede l'utente; un pulsante Ripristina chiama `cx.SyncPurchases`.
- `cx.ManageSubscriptions` e `cx.RequestRefund` aprono le schermate di Apple.

Android, Windows, Linux e il web rispondono `PurchasesUnavailable` per ora. I test sostituiscono lo store con `nsgotest.Products` e `PurchaseAnswer`.

## Recensioni negli store

`cx.RequestReview()` chiede all'App Store o a Google Play un invito a valutare. È lo store a decidere se mostrarlo. Un'app host Android che incorpora NSGo aggiunge la libreria Play Review e ne conserva le classi:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
