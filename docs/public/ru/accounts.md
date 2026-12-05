---
title: Вход и покупки
description: Биометрия, OAuth, вход с Apple, встроенные покупки и отзывы в магазинах.
group: Возможности платформ
order: 69
---

## Биометрия

`cx.BiometricAvailability` сообщает, настроены ли Face ID, Touch ID, отпечаток или Windows Hello; `cx.AuthenticateBiometric` просит пользователя подтвердить:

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

Face ID нужен `NSFaceIDUsageDescription` в `apple.info`; Android нужен `USE_BIOMETRIC`.

## Вход

`cx.AuthSession` выполняет вход через OAuth-провайдера с помощью системной сессии входа или браузера, а не веб-представления. Протокол остаётся за приложением: оно создаёт PKCE verifier и state и проверяет callback.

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

- Зарегистрируйте у провайдера оба перенаправления: `com.example.app:/oauth2redirect` со схемой и `http://127.0.0.1:<port>/oauth2redirect` на компьютерах. Android, Windows и Linux нужна схема в `url_schemes`.
- `errors.Is(err, core.AuthCancelled)` означает, что пользователь закрыл окно, а не сбой.
- Дайте сессии `Timeout` или кнопку отмены: закрытая вкладка браузера ничего не сообщает.
- Мини-программы используют вместо этого `cx.SignInMiniProgram`, который даёт код для обмена на вашем сервере.

### Cookie веб-представлений

`cx.SetWebCookies` выполняет вход в веб-представлениях с уже имеющимися cookie, включая HttpOnly:

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` читает их обратно, а `cx.ClearWebsiteData` выходит со всех сайтов:

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Вход с Apple

`cx.SignInWithApple` показывает лист входа Apple на macOS, iOS и tvOS. Apple отдаёт e-mail и имя только в первый раз, так что сохраните их. Сервер проверяет nonce токена.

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

Включите entitlement в `nsgo.yaml`; профиль подготовки должен его разрешать:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## Встроенные покупки

Продавайте через App Store на macOS, iOS и tvOS. Включите StoreKit в `nsgo.yaml`:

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

- Показывайте `DisplayPrice` магазина, никогда не свою цену.
- Отправляйте `Signed` каждой транзакции на свой сервер для проверки, выдавайте покупку, затем вызывайте `FinishTransaction`.
- Регистрируйте `OnPurchaseUpdate` при запуске: он получает продления, одобрения, возвраты и незавершённые транзакции.
- `cx.CurrentEntitlements` сообщает, чем владеет пользователь; кнопка «Восстановить» вызывает `cx.SyncPurchases`.
- `cx.ManageSubscriptions` и `cx.RequestRefund` открывают экраны Apple.

Android, Windows, Linux и веб пока отвечают `PurchasesUnavailable`. Тесты подменяют магазин через `nsgotest.Products` и `PurchaseAnswer`.

## Отзывы в магазинах

`cx.RequestReview()` просит App Store или Google Play показать запрос оценки. Показывать ли его, решает магазин. Хост-приложение Android, встраивающее NSGo, добавляет библиотеку Play Review и сохраняет её классы:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
