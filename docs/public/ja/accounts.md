---
title: サインインと購入
description: 生体認証、OAuth、Apple でサインイン、アプリ内課金、ストアのレビュー。
group: プラットフォーム機能
order: 69
---

## 生体認証

`cx.BiometricAvailability` は Face ID、Touch ID、指紋、Windows Hello が設定されているかを返し、`cx.AuthenticateBiometric` はユーザーに確認を求めます。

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

Face ID には `apple.info` の `NSFaceIDUsageDescription`、Android には `USE_BIOMETRIC` が必要です。

## サインイン

`cx.AuthSession` は Web ビューではなく、システムのサインインセッションかブラウザで OAuth プロバイダにサインインします。プロトコルはアプリが担います。PKCE の verifier と state を作り、コールバックを確かめます。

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

- プロバイダには 2 つのリダイレクトを登録します。スキームありの `com.example.app:/oauth2redirect` と、デスクトップの `http://127.0.0.1:<port>/oauth2redirect` です。Android、Windows、Linux では `url_schemes` にスキームが必要です。
- `errors.Is(err, core.AuthCancelled)` はユーザーが閉じたことを意味し、失敗ではありません。
- セッションには `Timeout` かキャンセルボタンを付けてください。閉じたブラウザのタブは何も知らせません。
- ミニプログラムでは代わりに `cx.SignInMiniProgram` を使い、サーバーで交換するコードを受け取ります。

### Web ビューの Cookie

`cx.SetWebCookies` は、すでに持っている Cookie（HttpOnly のものも含む）で Web ビューをサインイン状態にします。

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` で読み戻し、`cx.ClearWebsiteData` ですべてのサイトからサインアウトします。

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Apple でサインイン

`cx.SignInWithApple` は macOS、iOS、tvOS で Apple のサインインシートを表示します。Apple はメールと名前を最初の 1 回しか渡さないので保存してください。サーバーはトークンの nonce を確かめます。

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

`nsgo.yaml` でエンタイトルメントを有効にします。プロビジョニングプロファイルが許可している必要があります。

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## アプリ内課金

macOS、iOS、tvOS では App Store で販売します。`nsgo.yaml` で StoreKit を有効にします。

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

- 自分の価格ではなく、ストアの `DisplayPrice` を表示してください。
- 各取引の `Signed` をサーバーに送って検証し、提供したあと `FinishTransaction` します。
- 起動時に `OnPurchaseUpdate` を登録します。更新、承認、返金、未完了の取引を受け取ります。
- `cx.CurrentEntitlements` はユーザーが持っているものを返し、「購入を復元」ボタンは `cx.SyncPurchases` を呼びます。
- `cx.ManageSubscriptions` と `cx.RequestRefund` は Apple の画面を開きます。

Android、Windows、Linux、Web は今のところ `PurchasesUnavailable` を返します。テストでは `nsgotest.Products` と `PurchaseAnswer` がストアの代わりをします。

## ストアのレビュー

`cx.RequestReview()` は App Store か Google Play に評価の表示を求めます。表示するかどうかはストアが決めます。NSGo を埋め込む Android のホストアプリは Play Review ライブラリを加え、そのクラスを残します。

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
