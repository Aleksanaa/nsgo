---
title: Inicio de sesión y compras
description: Biometría, OAuth, iniciar sesión con Apple, compras integradas y reseñas de la tienda.
group: Funciones de plataforma
order: 69
---

## Biometría

`cx.BiometricAvailability` dice si Face ID, Touch ID, una huella o Windows Hello están configurados; `cx.AuthenticateBiometric` pide al usuario que confirme:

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

Face ID necesita `NSFaceIDUsageDescription` en `apple.info`; Android necesita `USE_BIOMETRIC`.

## Iniciar sesión

`cx.AuthSession` inicia sesión con un proveedor OAuth mediante la sesión de inicio de sesión del sistema o el navegador, no una vista web. La app mantiene el protocolo: crea el verificador PKCE y el state, y comprueba el callback.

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

- Registra ambas redirecciones en el proveedor: `com.example.app:/oauth2redirect` con un esquema, y `http://127.0.0.1:<port>/oauth2redirect` en escritorio. Android, Windows y Linux necesitan el esquema en `url_schemes`.
- `errors.Is(err, core.AuthCancelled)` significa que el usuario lo cerró, no un fallo.
- Da a la sesión un `Timeout` o un botón de cancelar: una pestaña del navegador cerrada no avisa de nada.
- Los miniprogramas usan `cx.SignInMiniProgram` en su lugar, que da un código para que tu servidor lo intercambie.

### Cookies de la vista web

`cx.SetWebCookies` inicia sesión en las vistas web con cookies que ya tienes, incluidas las HttpOnly:

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` las vuelve a leer, y `cx.ClearWebsiteData` cierra sesión en todos los sitios:

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Iniciar sesión con Apple

`cx.SignInWithApple` muestra la hoja de inicio de sesión de Apple en macOS, iOS y tvOS. Apple solo da el correo y el nombre la primera vez, así que guárdalos. El servidor comprueba el nonce del token.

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

Activa el entitlement en `nsgo.yaml`; el perfil de aprovisionamiento debe permitirlo:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## Compras integradas

Vende a través de la App Store en macOS, iOS y tvOS. Activa StoreKit en `nsgo.yaml`:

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

- Muestra el `DisplayPrice` de la tienda, nunca el tuyo.
- Envía el `Signed` de cada transacción a tu servidor para verificarla, entrega y luego llama a `FinishTransaction`.
- Registra `OnPurchaseUpdate` al arrancar: recibe renovaciones, aprobaciones, reembolsos y transacciones sin terminar.
- `cx.CurrentEntitlements` dice qué tiene el usuario; un botón de Restaurar llama a `cx.SyncPurchases`.
- `cx.ManageSubscriptions` y `cx.RequestRefund` abren las pantallas de Apple.

Android, Windows, Linux y la web responden `PurchasesUnavailable` por ahora. Las pruebas sustituyen a la tienda con `nsgotest.Products` y `PurchaseAnswer`.

## Reseñas de la tienda

`cx.RequestReview()` pide a la App Store o a Google Play una invitación a valorar. La tienda decide si la muestra. Una app anfitriona de Android que integra NSGo añade la biblioteca Play Review y conserva sus clases:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
