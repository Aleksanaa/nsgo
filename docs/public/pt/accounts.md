---
title: Login e compras
description: Biometria, OAuth, Iniciar sessão com a Apple, compras no app e avaliações nas lojas.
group: Recursos de plataforma
order: 69
---

## Biometria

`cx.BiometricAvailability` diz se Face ID, Touch ID, uma digital ou o Windows Hello está configurado; `cx.AuthenticateBiometric` pede ao usuário para confirmar:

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

O Face ID precisa de `NSFaceIDUsageDescription` em `apple.info`; o Android precisa de `USE_BIOMETRIC`.

## Login

`cx.AuthSession` faz login com um provedor OAuth pela sessão de login do sistema ou pelo navegador, não por uma visualização web. O app cuida do protocolo: cria o verificador PKCE e o state, e verifica o callback.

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

- Registre os dois redirecionamentos no provedor: `com.example.app:/oauth2redirect` com um esquema, e `http://127.0.0.1:<port>/oauth2redirect` em desktops. Android, Windows e Linux precisam do esquema em `url_schemes`.
- `errors.Is(err, core.AuthCancelled)` significa que o usuário fechou, não uma falha.
- Dê à sessão um `Timeout` ou um botão de cancelar: uma aba do navegador fechada não avisa nada.
- Miniprogramas usam `cx.SignInMiniProgram`, que dá um código para o seu servidor trocar.

### Cookies de visualizações web

`cx.SetWebCookies` faz login nas visualizações web com cookies que você já tem, inclusive HttpOnly:

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` os lê de volta, e `cx.ClearWebsiteData` sai de todos os sites:

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Iniciar sessão com a Apple

`cx.SignInWithApple` mostra a folha de login da Apple no macOS, iOS e tvOS. A Apple só dá o e-mail e o nome na primeira vez, então guarde-os. O servidor verifica o nonce do token.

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

Ative o entitlement no `nsgo.yaml`; o perfil de provisionamento precisa permitir:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## Compras no app

Venda pela App Store no macOS, iOS e tvOS. Ative o StoreKit no `nsgo.yaml`:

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

- Mostre o `DisplayPrice` da loja, nunca o seu.
- Envie o `Signed` de cada transação ao seu servidor para verificar, entregue e então chame `FinishTransaction`.
- Registre `OnPurchaseUpdate` ao iniciar: ele recebe renovações, aprovações, reembolsos e transações não concluídas.
- `cx.CurrentEntitlements` diz o que o usuário possui; um botão Restaurar chama `cx.SyncPurchases`.
- `cx.ManageSubscriptions` e `cx.RequestRefund` abrem as telas da Apple.

Android, Windows, Linux e a web respondem `PurchasesUnavailable` por enquanto. Os testes substituem a loja com `nsgotest.Products` e `PurchaseAnswer`.

## Avaliações nas lojas

`cx.RequestReview()` pede à App Store ou ao Google Play um pedido de avaliação. A loja decide se o mostra. Um app host Android que incorpora o NSGo adiciona a biblioteca Play Review e mantém suas classes:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
