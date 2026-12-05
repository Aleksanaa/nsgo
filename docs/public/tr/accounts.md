---
title: Oturum açma ve satın almalar
description: Biyometri, OAuth, Apple ile Giriş Yap, uygulama içi satın almalar ve mağaza değerlendirmeleri.
group: Platform özellikleri
order: 69
---

## Biyometri

`cx.BiometricAvailability`, Face ID, Touch ID, parmak izi veya Windows Hello'nun ayarlı olup olmadığını söyler; `cx.AuthenticateBiometric` kullanıcıdan onay ister:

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

Face ID, `apple.info` içinde `NSFaceIDUsageDescription` gerektirir; Android `USE_BIOMETRIC` gerektirir.

## Oturum açmak

`cx.AuthSession`, bir web görünümü yerine sistemin oturum açma oturumu veya tarayıcı üzerinden bir OAuth sağlayıcısıyla oturum açar. Protokol uygulamada kalır: PKCE doğrulayıcısını ve state'i üretir, geri çağrıyı denetler.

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

- İki yönlendirmeyi de sağlayıcıya kaydedin: şemayla `com.example.app:/oauth2redirect` ve masaüstünde `http://127.0.0.1:<port>/oauth2redirect`. Android, Windows ve Linux, şemanın `url_schemes` içinde olmasını gerektirir.
- `errors.Is(err, core.AuthCancelled)`, kullanıcının onu kapattığı anlamına gelir, hata değildir.
- Oturuma bir `Timeout` veya iptal düğmesi verin: kapatılan bir tarayıcı sekmesi hiçbir şey söylemez.
- Mini programlar bunun yerine, sunucunuzun takas edeceği bir kod veren `cx.SignInMiniProgram`'ı kullanır.

### Web görünümü çerezleri

`cx.SetWebCookies`, web görünümlerinde HttpOnly olanlar dahil zaten sahip olduğunuz çerezlerle oturum açar:

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` onları geri okur, `cx.ClearWebsiteData` her siteden oturumu kapatır:

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Apple ile Giriş Yap

`cx.SignInWithApple`, macOS, iOS ve tvOS'ta Apple'ın oturum açma sayfasını gösterir. Apple e-postayı ve adı yalnızca ilk seferde verir, bu yüzden saklayın. Sunucu belirtecin nonce değerini denetler.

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

Yetkiyi `nsgo.yaml`'da açın; hazırlama profili buna izin vermelidir:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## Uygulama içi satın almalar

macOS, iOS ve tvOS'ta App Store üzerinden satış yapın. StoreKit'i `nsgo.yaml`'da etkinleştirin:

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

- Mağazanın `DisplayPrice`'ını gösterin, asla kendinizinkini değil.
- Her işlemin `Signed` değerini doğrulamak için sunucunuza gönderin, teslim edin, ardından `FinishTransaction` çağırın.
- `OnPurchaseUpdate`'i açılışta kaydedin: yenilemeleri, onayları, iadeleri ve tamamlanmamış işlemleri alır.
- `cx.CurrentEntitlements` kullanıcının neye sahip olduğunu söyler; bir Geri Yükle düğmesi `cx.SyncPurchases` çağırır.
- `cx.ManageSubscriptions` ve `cx.RequestRefund` Apple'ın ekranlarını açar.

Android, Windows, Linux ve web şimdilik `PurchasesUnavailable` yanıtı verir. Testler mağazanın yerine `nsgotest.Products` ve `PurchaseAnswer` kullanır.

## Mağaza değerlendirmeleri

`cx.RequestReview()`, App Store'dan veya Google Play'den bir puanlama istemi ister. Gösterip göstermeyeceğine mağaza karar verir. NSGo'yu gömen bir Android ana uygulaması Play Review kitaplığını ekler ve sınıflarını korur:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
