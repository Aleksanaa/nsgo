---
title: Đăng nhập và mua hàng
description: Sinh trắc học, OAuth, Đăng nhập bằng Apple, mua hàng trong ứng dụng và đánh giá trên cửa hàng.
group: Tính năng nền tảng
order: 69
---

## Sinh trắc học

`cx.BiometricAvailability` cho biết Face ID, Touch ID, vân tay hay Windows Hello đã được thiết lập chưa; `cx.AuthenticateBiometric` yêu cầu người dùng xác nhận:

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

Face ID cần `NSFaceIDUsageDescription` trong `apple.info`; Android cần `USE_BIOMETRIC`.

## Đăng nhập

`cx.AuthSession` đăng nhập với nhà cung cấp OAuth qua phiên đăng nhập của hệ thống hoặc trình duyệt, không qua web view. Ứng dụng giữ giao thức: nó tạo PKCE verifier và state, và kiểm tra callback.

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

- Đăng ký cả hai redirect với nhà cung cấp: `com.example.app:/oauth2redirect` với scheme, và `http://127.0.0.1:<port>/oauth2redirect` trên máy tính. Android, Windows và Linux cần scheme trong `url_schemes`.
- `errors.Is(err, core.AuthCancelled)` nghĩa là người dùng đã đóng nó, không phải lỗi.
- Cho phiên một `Timeout` hoặc nút hủy: tab trình duyệt bị đóng không báo gì cả.
- Mini program dùng `cx.SignInMiniProgram`, trả về mã để server của bạn trao đổi.

### Cookie của web view

`cx.SetWebCookies` đăng nhập web view bằng cookie bạn đã có, kể cả HttpOnly:

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies` đọc lại chúng, và `cx.ClearWebsiteData` đăng xuất khỏi mọi trang:

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Đăng nhập bằng Apple

`cx.SignInWithApple` hiện bảng đăng nhập của Apple trên macOS, iOS và tvOS. Apple chỉ cho email và tên ở lần đầu, nên hãy lưu lại. Server kiểm tra nonce của token.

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

Bật entitlement trong `nsgo.yaml`; provisioning profile phải cho phép:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## Mua hàng trong ứng dụng

Bán qua App Store trên macOS, iOS và tvOS. Bật StoreKit trong `nsgo.yaml`:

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

- Hiển thị `DisplayPrice` của cửa hàng, không bao giờ dùng giá tự đặt.
- Gửi `Signed` của mỗi giao dịch tới server để xác minh, giao hàng, rồi gọi `FinishTransaction`.
- Đăng ký `OnPurchaseUpdate` khi khởi động: nó nhận gia hạn, phê duyệt, hoàn tiền và giao dịch chưa hoàn tất.
- `cx.CurrentEntitlements` cho biết người dùng sở hữu gì; nút Khôi phục gọi `cx.SyncPurchases`.
- `cx.ManageSubscriptions` và `cx.RequestRefund` mở các màn hình của Apple.

Android, Windows, Linux và web hiện trả về `PurchasesUnavailable`. Kiểm thử thay cửa hàng bằng `nsgotest.Products` và `PurchaseAnswer`.

## Đánh giá trên cửa hàng

`cx.RequestReview()` yêu cầu App Store hoặc Google Play hiện lời mời đánh giá. Cửa hàng quyết định có hiện hay không. Ứng dụng host Android nhúng NSGo cần thêm thư viện Play Review và giữ các lớp của nó:

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
