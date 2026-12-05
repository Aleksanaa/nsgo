---
title: Connexion et achats
description: Biométrie, OAuth, Se connecter avec Apple, achats intégrés et avis sur les stores.
group: Fonctionnalités plateforme
order: 69
---

## Biométrie

`cx.BiometricAvailability` dit si Face ID, Touch ID, une empreinte ou Windows Hello est configuré ; `cx.AuthenticateBiometric` demande à l'utilisateur de confirmer :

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

Face ID demande `NSFaceIDUsageDescription` dans `apple.info` ; Android demande `USE_BIOMETRIC`.

## Se connecter

`cx.AuthSession` connecte avec un fournisseur OAuth via la session de connexion du système ou le navigateur, pas une vue web. L'application garde le protocole : elle crée le vérificateur PKCE et l'état, et vérifie le callback.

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

- Enregistrez les deux redirections auprès du fournisseur : `com.example.app:/oauth2redirect` avec un schéma, et `http://127.0.0.1:<port>/oauth2redirect` sur ordinateur. Android, Windows et Linux demandent le schéma dans `url_schemes`.
- `errors.Is(err, core.AuthCancelled)` signifie que l'utilisateur l'a fermée, pas un échec.
- Donnez à la session un `Timeout` ou un bouton d'annulation : un onglet de navigateur fermé ne dit rien.
- Les mini-programmes utilisent plutôt `cx.SignInMiniProgram`, qui donne un code que votre serveur échange.

### Cookies des vues web

`cx.SetWebCookies` connecte les vues web avec des cookies que vous avez déjà, HttpOnly compris :

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` les relit, et `cx.ClearWebsiteData` déconnecte de tous les sites :

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Se connecter avec Apple

`cx.SignInWithApple` affiche la feuille de connexion d'Apple sur macOS, iOS et tvOS. Apple ne donne l'e-mail et le nom que la première fois, gardez-les donc. Le serveur vérifie le nonce du jeton.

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

Activez l'entitlement dans `nsgo.yaml` ; le profil de provisionnement doit l'autoriser :

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## Achats intégrés

Vendez via l'App Store sur macOS, iOS et tvOS. Activez StoreKit dans `nsgo.yaml` :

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

- Affichez le `DisplayPrice` du store, jamais le vôtre.
- Envoyez le `Signed` de chaque transaction à votre serveur pour vérifier, livrer, puis `FinishTransaction`.
- Enregistrez `OnPurchaseUpdate` au lancement : il reçoit renouvellements, approbations, remboursements et transactions inachevées.
- `cx.CurrentEntitlements` dit ce que possède l'utilisateur ; un bouton Restaurer appelle `cx.SyncPurchases`.
- `cx.ManageSubscriptions` et `cx.RequestRefund` ouvrent les écrans d'Apple.

Android, Windows, Linux et le web répondent `PurchasesUnavailable` pour l'instant. Les tests remplacent le store avec `nsgotest.Products` et `PurchaseAnswer`.

## Avis sur les stores

`cx.RequestReview()` demande à l'App Store ou à Google Play une invite de notation. Le store décide de l'afficher ou non. Une application hôte Android qui intègre NSGo ajoute la bibliothèque Play Review et garde ses classes :

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
