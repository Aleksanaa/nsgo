---
title: 登入與購買
description: 生物識別、OAuth、透過 Apple 登入、應用程式內購買和商店評分。
group: 平台功能
order: 69
---

## 生物識別

`cx.BiometricAvailability` 說明是否設定了面容 ID、觸控 ID、指紋或 Windows Hello；`cx.AuthenticateBiometric` 請使用者驗證：

```go
cx.BiometricAvailability(func(kind core.BiometricKind) {
	if kind != core.BiometricNone {
		cx.AuthenticateBiometric("確認刪除這個賬戶", func(result core.BiometricResult) {
			if result == core.BiometricSuccess {
				deleteAccount()
			}
		})
	}
})
```

面容 ID 需要 `apple.info` 中的 `NSFaceIDUsageDescription`；Android 需要 `USE_BIOMETRIC`。

## 登入

`cx.AuthSession` 透過系統的登入會話或瀏覽器（而不是網頁檢視）用 OAuth 服務商登入。協議由應用程式負責：它生成 PKCE verifier 和 state，並檢查回呼。

```go
verifier, challenge, state := newPKCE() // 應用自己的實現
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

- 在服務商那裡註冊兩個回呼地址：有 scheme 時是 `com.example.app:/oauth2redirect`，桌面上是 `http://127.0.0.1:<port>/oauth2redirect`。Android、Windows 和 Linux 需要在 `url_schemes` 中宣告 scheme。
- `errors.Is(err, core.AuthCancelled)` 表示使用者關閉了會話，不是失敗。
- 請給會話設定 `Timeout` 或取消按鈕：關掉的瀏覽器分頁不會通知應用程式。
- 小程式改用 `cx.SignInMiniProgram`，它給出一個交給伺服器換取登入態的 code。

### 網頁檢視的 Cookie

`cx.SetWebCookies` 用已有的 Cookie（包括 HttpOnly 的）讓網頁檢視處於登入狀態：

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` 讀回它們，`cx.ClearWebsiteData` 退出所有網站：

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## 透過 Apple 登入

`cx.SignInWithApple` 在 macOS、iOS 和 tvOS 上顯示 Apple 的登入面板。Apple 只在第一次給出郵箱和姓名，請儲存好。伺服器負責校驗令牌中的 nonce。

```go
nonce := rand.Text() // 也交給伺服器，伺服器用它的 SHA-256 核對令牌的宣告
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

在 `nsgo.yaml` 中開啟權限；描述檔案必須允許它：

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin，用於 iOS 和 tvOS 包以及 Mac App Store 構建
```

## 應用程式內購買

在 macOS、iOS 和 tvOS 上透過 App Store 銷售。在 `nsgo.yaml` 中啟用 StoreKit：

```yaml
apple:
  purchases: true  # StoreKit 的庫，放進 macOS、iOS 和 tvOS 包；不需要任何授權
```

```go
cx.OnPurchaseUpdate(func(t core.Transaction) { // 續訂、獲批的購買、其他裝置上的購買、退款，以及啟動時未完成的交易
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
		showWaiting() // 它的交易稍後經 OnPurchaseUpdate 到達
	case err != nil:
		showError(err)
	default:
		verifyAndDeliver(t.Signed, func() { cx.FinishTransaction(t.ID, nil) })
	}
})
```

- 顯示商店給出的 `DisplayPrice`，不要用自己的價格。
- 把每筆交易的 `Signed` 發給伺服器校驗，發貨後再 `FinishTransaction`。
- 啟動時註冊 `OnPurchaseUpdate`：它會收到續訂、審批、退款和未完成的交易。
- `cx.CurrentEntitlements` 說明使用者擁有什麼；"恢復購買"按鈕呼叫 `cx.SyncPurchases`。
- `cx.ManageSubscriptions` 和 `cx.RequestRefund` 開啟 Apple 的介面。

Android、Windows、Linux 和 Web 目前返回 `PurchasesUnavailable`。測試用 `nsgotest.Products` 和 `PurchaseAnswer` 代替商店。

## 商店評分

`cx.RequestReview()` 請 App Store 或 Google Play 顯示評分提示，是否顯示由商店決定。嵌入 NSGo 的 Android 宿主應用程式需要新增 Play Review 程式庫並保留它的類：

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
