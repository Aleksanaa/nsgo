---
title: Masuk dan pembelian
description: Biometrik, OAuth, Masuk dengan Apple, pembelian dalam aplikasi, dan ulasan toko.
group: Fitur platform
order: 69
---

## Biometrik

`cx.BiometricAvailability` memberi tahu apakah Face ID, Touch ID, sidik jari, atau Windows Hello sudah diatur; `cx.AuthenticateBiometric` meminta pengguna mengonfirmasi:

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

Face ID butuh `NSFaceIDUsageDescription` di `apple.info`; Android butuh `USE_BIOMETRIC`.

## Masuk

`cx.AuthSession` masuk dengan penyedia OAuth lewat sesi masuk sistem atau browser, bukan tampilan web. Aplikasi memegang protokolnya: ia membuat PKCE verifier dan state, serta memeriksa callback.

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

- Daftarkan kedua redirect ke penyedia: `com.example.app:/oauth2redirect` dengan skema, dan `http://127.0.0.1:<port>/oauth2redirect` di desktop. Android, Windows, dan Linux butuh skema di `url_schemes`.
- `errors.Is(err, core.AuthCancelled)` berarti pengguna menutupnya, bukan kegagalan.
- Beri sesi `Timeout` atau tombol batal: tab browser yang ditutup tidak memberi kabar apa pun.
- Mini program memakai `cx.SignInMiniProgram`, yang memberi kode untuk ditukar server Anda.

### Cookie tampilan web

`cx.SetWebCookies` memasukkan tampilan web dengan cookie yang sudah Anda miliki, termasuk HttpOnly:

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` membacanya kembali, dan `cx.ClearWebsiteData` keluar dari setiap situs:

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Masuk dengan Apple

`cx.SignInWithApple` menampilkan lembar masuk Apple di macOS, iOS, dan tvOS. Apple hanya memberi email dan nama pertama kali, jadi simpan keduanya. Server memeriksa nonce token.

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

Aktifkan entitlement di `nsgo.yaml`; profil provisioning harus mengizinkannya:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## Pembelian dalam aplikasi

Jual lewat App Store di macOS, iOS, dan tvOS. Aktifkan StoreKit di `nsgo.yaml`:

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

- Tampilkan `DisplayPrice` milik toko, jangan harga Anda sendiri.
- Kirim `Signed` setiap transaksi ke server Anda untuk diverifikasi, serahkan, lalu `FinishTransaction`.
- Daftarkan `OnPurchaseUpdate` saat peluncuran: ia menerima perpanjangan, persetujuan, pengembalian dana, dan transaksi yang belum selesai.
- `cx.CurrentEntitlements` memberi tahu apa yang dimiliki pengguna; tombol Pulihkan memanggil `cx.SyncPurchases`.
- `cx.ManageSubscriptions` dan `cx.RequestRefund` membuka layar Apple.

Android, Windows, Linux, dan web saat ini menjawab `PurchasesUnavailable`. Tes menggantikan toko dengan `nsgotest.Products` dan `PurchaseAnswer`.

## Ulasan toko

`cx.RequestReview()` meminta App Store atau Google Play menampilkan permintaan rating. Toko yang memutuskan apakah menampilkannya. Aplikasi host Android yang menyematkan NSGo menambahkan pustaka Play Review dan mempertahankan kelasnya:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
