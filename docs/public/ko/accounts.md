---
title: 로그인과 구매
description: 생체 인증, OAuth, Apple로 로그인, 앱 내 구매, 스토어 리뷰.
group: 플랫폼 기능
order: 69
---

## 생체 인증

`cx.BiometricAvailability`는 Face ID, Touch ID, 지문, Windows Hello가 설정되어 있는지 알려 주고, `cx.AuthenticateBiometric`은 사용자에게 확인을 요청합니다.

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

Face ID에는 `apple.info`의 `NSFaceIDUsageDescription`이, Android에는 `USE_BIOMETRIC`이 필요합니다.

## 로그인

`cx.AuthSession`은 웹 뷰가 아니라 시스템 로그인 세션이나 브라우저로 OAuth 제공자에 로그인합니다. 프로토콜은 앱이 맡습니다. PKCE verifier와 state를 만들고 콜백을 확인합니다.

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

- 제공자에 두 리디렉션을 등록하세요. 스킴이 있는 `com.example.app:/oauth2redirect`와 데스크톱의 `http://127.0.0.1:<port>/oauth2redirect`입니다. Android, Windows, Linux는 `url_schemes`에 스킴이 필요합니다.
- `errors.Is(err, core.AuthCancelled)`는 사용자가 닫았다는 뜻이며 실패가 아닙니다.
- 세션에 `Timeout`이나 취소 버튼을 두세요. 닫힌 브라우저 탭은 아무것도 알리지 않습니다.
- 미니 프로그램은 대신 `cx.SignInMiniProgram`을 써서 서버에서 교환할 코드를 받습니다.

### 웹 뷰의 쿠키

`cx.SetWebCookies`는 이미 가진 쿠키(HttpOnly 포함)로 웹 뷰를 로그인 상태로 만듭니다.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

`cx.WebCookies`로 다시 읽고, `cx.ClearWebsiteData`로 모든 사이트에서 로그아웃합니다.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Apple로 로그인

`cx.SignInWithApple`은 macOS, iOS, tvOS에서 Apple의 로그인 시트를 보여 줍니다. Apple은 이메일과 이름을 처음 한 번만 주므로 저장하세요. 서버가 토큰의 nonce를 확인합니다.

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

`nsgo.yaml`에서 권한(entitlement)을 켭니다. 프로비저닝 프로필이 허용해야 합니다.

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

## 앱 내 구매

macOS, iOS, tvOS에서는 App Store로 판매합니다. `nsgo.yaml`에서 StoreKit을 켭니다.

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

- 자기 가격이 아니라 스토어의 `DisplayPrice`를 보여 주세요.
- 각 거래의 `Signed`를 서버로 보내 확인하고, 제공한 뒤 `FinishTransaction`합니다.
- 시작할 때 `OnPurchaseUpdate`를 등록하세요. 갱신, 승인, 환불, 끝나지 않은 거래를 받습니다.
- `cx.CurrentEntitlements`는 사용자가 가진 것을 알려 주고, "구매 복원" 버튼은 `cx.SyncPurchases`를 호출합니다.
- `cx.ManageSubscriptions`와 `cx.RequestRefund`는 Apple의 화면을 엽니다.

Android, Windows, Linux, 웹은 아직 `PurchasesUnavailable`을 반환합니다. 테스트에서는 `nsgotest.Products`와 `PurchaseAnswer`가 스토어를 대신합니다.

## 스토어 리뷰

`cx.RequestReview()`는 App Store나 Google Play에 평점 요청을 띄워 달라고 합니다. 보여 줄지는 스토어가 정합니다. NSGo를 임베드한 Android 호스트 앱은 Play Review 라이브러리를 추가하고 그 클래스를 유지합니다.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```
