---
title: 登录与购买
description: 生物识别、OAuth、通过 Apple 登录、应用内购买和商店评分。
group: 平台功能
order: 69
---

## 生物识别

`cx.BiometricAvailability` 说明是否设置了面容 ID、触控 ID、指纹或 Windows Hello；`cx.AuthenticateBiometric` 请用户验证：

```go
cx.BiometricAvailability(func(kind core.BiometricKind) {
	if kind != core.BiometricNone {
		cx.AuthenticateBiometric("确认删除这个账户", func(result core.BiometricResult) {
			if result == core.BiometricSuccess {
				deleteAccount()
			}
		})
	}
})
```

面容 ID 需要 `apple.info` 中的 `NSFaceIDUsageDescription`；Android 需要 `USE_BIOMETRIC`。

## 登录

`cx.AuthSession` 通过系统的登录会话或浏览器（而不是网页视图）用 OAuth 服务商登录。协议由应用负责：它生成 PKCE verifier 和 state，并检查回调。

```go
verifier, challenge, state := newPKCE() // 应用自己的实现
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

- 在服务商那里注册两个回调地址：有 scheme 时是 `com.example.app:/oauth2redirect`，桌面上是 `http://127.0.0.1:<port>/oauth2redirect`。Android、Windows 和 Linux 需要在 `url_schemes` 中声明 scheme。
- `errors.Is(err, core.AuthCancelled)` 表示用户关闭了会话，不是失败。
- 请给会话设置 `Timeout` 或取消按钮：关掉的浏览器标签页不会通知应用。
- 小程序改用 `cx.SignInMiniProgram`，它给出一个交给服务器换取登录态的 code。

### 网页视图的 Cookie

`cx.SetWebCookies` 用已有的 Cookie（包括 HttpOnly 的）让网页视图处于登录状态：

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` 读回它们，`cx.ClearWebsiteData` 退出所有网站：

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## 通过 Apple 登录

`cx.SignInWithApple` 在 macOS、iOS 和 tvOS 上显示 Apple 的登录面板。Apple 只在第一次给出邮箱和姓名，请保存好。服务器负责校验令牌中的 nonce。

```go
nonce := rand.Text() // 也交给服务器，服务器用它的 SHA-256 核对令牌的声明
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

在 `nsgo.yaml` 中开启权限；描述文件必须允许它：

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin，用于 iOS 和 tvOS 包以及 Mac App Store 构建
```

## 应用内购买

在 macOS、iOS 和 tvOS 上通过 App Store 销售。在 `nsgo.yaml` 中启用 StoreKit：

```yaml
apple:
  purchases: true  # StoreKit 的库，放进 macOS、iOS 和 tvOS 包；不需要任何授权
```

```go
cx.OnPurchaseUpdate(func(t core.Transaction) { // 续订、获批的购买、其他设备上的购买、退款，以及启动时未完成的交易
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
		showWaiting() // 它的交易稍后经 OnPurchaseUpdate 到达
	case err != nil:
		showError(err)
	default:
		verifyAndDeliver(t.Signed, func() { cx.FinishTransaction(t.ID, nil) })
	}
})
```

- 显示商店给出的 `DisplayPrice`，不要用自己的价格。
- 把每笔交易的 `Signed` 发给服务器校验，发货后再 `FinishTransaction`。
- 启动时注册 `OnPurchaseUpdate`：它会收到续订、审批、退款和未完成的交易。
- `cx.CurrentEntitlements` 说明用户拥有什么；"恢复购买"按钮调用 `cx.SyncPurchases`。
- `cx.ManageSubscriptions` 和 `cx.RequestRefund` 打开 Apple 的界面。

Android、Windows、Linux 和 Web 目前返回 `PurchasesUnavailable`。测试用 `nsgotest.Products` 和 `PurchaseAnswer` 代替商店。

## 商店评分

`cx.RequestReview()` 请 App Store 或 Google Play 显示评分提示，是否显示由商店决定。嵌入 NSGo 的 Android 宿主应用需要添加 Play Review 库并保留它的类：

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
