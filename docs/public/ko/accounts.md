---
title: 로그인과 구매
description: 생체 인증, OAuth와 Apple로 로그인, 앱 내 구입, 스토어 리뷰.
group: 플랫폼 기능
order: 71
---

## 생체 인증

`cx.BiometricAvailability`는 Face ID, Touch ID 또는 기기 지문이 등록되어 있는지 보고합니다. Android는 어떤 종류가 등록되어 있는지 알려 주지 않으므로, 그곳에서는 지문이 등록되어 있으면 지문을, 그렇지 않고 기기에 얼굴 인식 하드웨어가 있으면 얼굴을 보고합니다. `cx.AuthenticateBiometric`은 비어 있으면 안 되는 사유와 함께 시스템에 사용자 확인을 요청하고, 성공, 실패, 취소 또는 사용 불가를 보고합니다. 앱을 위해 암호 대체 수단을 선택하지는 않습니다.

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

Face ID 앱은 `apple.info` 아래에 `NSFaceIDUsageDescription`을 선언하고, Android 앱은 `android.permissions` 아래에 `USE_BIOMETRIC`을 나열합니다.

## 로그인

`cx.AuthSession`은 웹 뷰가 아닌 시스템의 인증 세션에서 OAuth 제공자로 사용자를 로그인시킵니다. macOS, iOS, watchOS에서는 `ASWebAuthenticationSession`, Android에서는 Custom Tab 또는 브라우저, Windows, Linux, 그리고 스킴이 없는 Mac에서는 기본 브라우저, 웹에서는 팝업을 사용합니다. 웹에서는 리디렉션 페이지가 같은 오리진의 `BroadcastChannel`로도 콜백을 보내므로, 제공자의 `Cross-Origin-Opener-Policy`가 팝업과 페이지의 연결을 끊어도 로그인이 완료됩니다. 그런 팝업은 페이지에서 닫힌 것으로 보이기 때문에, 제공자의 페이지를 표시한 뒤 팝업을 닫으면 5분이 지나야 세션이 취소로 끝납니다. 세션에 취소 버튼을 제공하세요. 프로토콜은 앱이 담당합니다. 앱은 PKCE 검증자(verifier)와 state를 만들고, 전달받은 리디렉션에 맞는 인증 URL을 구성하며, 코드를 교환하기 전에 콜백을 확인합니다. 취소는 실패가 아닙니다. `errors.Is(err, core.AuthCancelled)`는 사용자가 세션을 닫았거나 반환된 `cancel`이 세션을 끝냈음을 알려 줍니다.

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

리디렉션은 스킴이 설정된 경우 `com.example.app:/oauth2redirect`이고(Windows, Linux, Android에서는 OS가 콜백을 실행 중인 앱에 전달하도록 `nsgo.yaml`의 `url_schemes`에 스킴이 있어야 합니다. macOS, iOS, watchOS의 시스템 세션은 그 선언 없이도 콜백을 받습니다), 데스크톱의 루프백에서는 `http://127.0.0.1:<port>/oauth2redirect`이므로, 둘 다 제공자에 등록하세요. 종종 각각 별도의 클라이언트로 등록합니다. 루프백만 사용하려면 `Scheme`을 비워 두고, 앱의 연결된 도메인(associated domain)을 사용하려면 `Host`와 함께 `https`로 설정하세요. 이는 iOS 17.4, macOS 14.4, watchOS 10.4가 받습니다. watchOS는 스킴이나 연결된 HTTPS 도메인이 필요합니다. 루프백 대체 수단이 없으며, NSGo의 기존 watchOS 26 최소 버전이 여전히 적용됩니다. 닫힌 브라우저 탭은 루프백 세션에 아무것도 알려 주지 않으므로 `Timeout`이나 취소 버튼을 제공하세요. `Ephemeral`은 macOS, iOS, watchOS에 브라우저의 쿠키를 공유하지 말도록 요청하고, Android에서는 브라우저가 지원하는 경우 비공개 Custom Tab을 요청합니다. Android에서 쿠키 격리를 가정하지 마세요. tvOS와 미니 프로그램은 현재 `core.AuthUnavailable`로 응답합니다.

Android는 일치하는 콜백을 일반 `OnOpenLinks`보다 먼저 소비하며, 콜백 없이 돌아오면 세션이 취소로 끝납니다. 콜백은 앱이 소유한 비공개 스킴을 사용해야 합니다. 빈 스킴, HTTPS 콜백 또는 선언되지 않은 스킴은 `core.AuthUnavailable`을 반환하며, 로그인 세션 이전에 빌드된 Android 런타임도 마찬가지입니다.

브라우저 세션은 일치하는 콜백 링크만 소비하며, 관련 없는 링크나 늦게 도착한 링크는 여전히 `OnOpenLinks`에 도달합니다. 같은 콜백 URI로 다른 브라우저 세션을 시작하면 이전 세션이 취소됩니다. 서로 다른 URI는 다른 창에서 대기할 수 있습니다.

인증 URL 함수에 전달된 리디렉션을 그대로 사용하세요. 웹과 데스크톱 루프백 리디렉션은 함수가 받기 전에 유니코드 경로를 인코딩하고 점(dot) 세그먼트를 정리합니다. 루프백 `Path`는 디코딩된 텍스트이므로 리터럴 `%`도 이스케이프됩니다.

미니 프로그램은 대신 `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)`을 사용합니다. 콜백은 `Platform`(`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin` 또는 `MiniProgramAlipay`)과 비어 있지 않고 수명이 짧은 `Code`를 가진 `core.MiniProgramCredential`을 받습니다. 호스트의 코드 교환을 위해 이를 서버로 보내고, 앱 시크릿은 서버에 보관하세요. 이는 프로필 정보를 요청하지 않는 `wx.login`/`qq.login`/`tt.login`, 또는 Alipay의 기본 `auth_base` 인증입니다. URL을 열거나 OAuth URL 빌더를 실행하지 않습니다.

`cx.Env().CanSignInMiniProgram()`은 호스트 API의 사용 가능 여부를 보고합니다. 다른 타깃은 `core.MiniProgramSignInUnavailable`로 응답하고, `core.AccessMiniProgramSignIn`이 없는 코드는 `AccessDenied`를 받습니다. Douyin은 기본적으로 조용히 요청합니다. 로그인하지 않은 호스트는 `MiniProgramSignInNotSignedIn`을 반환하며, `MiniProgramSignInOptions{Prompt: true}`는 호스트 계정 로그인 창을 허용합니다. 그 창을 닫으면 `MiniProgramSignInCancelled`가 반환됩니다. 익명 기기 코드는 절대 로그인한 사용자로 간주되지 않습니다. 테스트는 `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})`와 `app.MiniProgramSignIn`을 설정하며, `app.MiniProgramSignIns`가 요청을 기록합니다.

사용자가 이미 다른 곳(예: 자신의 브라우저)에서 로그인한 상태로 웹 뷰를 로그인시켜야 하는 앱은 `cx.SetWebCookies`로 그 로그인의 쿠키를 쓴 다음 페이지를 로드합니다. 여기에는 페이지 스크립트가 설정할 수 없는 HttpOnly 쿠키도 포함되며, done은 저장소가 쿠키를 보유하게 되면 실행됩니다. 저장소는 앱의 모든 웹 뷰가 공유하는 영구 저장소이므로 `Expires`가 있는 쿠키는 앱보다 오래 남습니다. 시크릿(Incognito) 뷰는 이 쿠키를 보지 못하지만, 앱마다 저장소를 하나만 유지하는 Android는 예외입니다. HarmonyOS, 웹, tvOS, watchOS는 `Unavailable`로 응답합니다.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

쿠키 하나를 제거하려면 같은 이름, 도메인, 경로와 과거의 `Expires`로 다시 쓰세요. 만료 시간이 0이면 세션 쿠키가 됩니다. 제거를 반영해야 하는 페이지를 로드하기 전에 콜백을 기다리세요.

반대로 `cx.WebCookies`는 사이트의 페이지가 표시되어 있는지와 관계없이 저장소의 쿠키를 나열하며, `document.cookie`가 읽을 수 없는 HttpOnly 쿠키와 그 도메인, 경로, 만료 시간, 플래그도 포함합니다. `core.WebCookieFilter`는 `URL`로의 요청이 보낼 쿠키, 또는 `Domain`과 그 아래 모든 호스트의 쿠키를 고르며, 빈 필터는 모든 쿠키를 고릅니다. 사용자의 로그인으로 Go에서 사이트를 호출하거나 사용자가 어디에 로그인되어 있는지 보여 주는 앱은 이렇게 쿠키를 읽습니다. `cx.ClearWebsiteData`는 모든 사이트에서 사용자를 로그아웃시킵니다. 저장소의 쿠키, 로컬 및 세션 저장소, IndexedDB, 서비스 워커, 캐시를 제거하며, done은 이들이 모두 사라지면 실행됩니다. Android의 `CookieManager`는 URL이 보낼 이름과 값만 응답하므로, 그곳에서는 `URL` 필터만 목록을 반환하며 `Domain`에 호스트를 채우고 다른 필드는 비워 둡니다. `Domain` 필터나 빈 필터는 `Unavailable`로 응답하며, 그곳에서의 지우기는 HTTP 캐시를 남겨 둡니다. HarmonyOS, 웹, tvOS, watchOS는 둘 다 `Unavailable`로 응답합니다.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Apple로 로그인

`cx.SignInWithApple`은 `cx.Env().CanSignInWithApple()`이 true인 macOS, iOS, tvOS에서 앱 자체 버튼으로부터 시스템의 Apple로 로그인 시트를 표시합니다. 자격 증명으로 한 번 응답하거나 오류로 응답합니다. 사용자가 시트를 닫으면 실패가 아닌 `core.AppleSignInCancelled`이고, 그렇지 않으면 `AppleSignInFailed`, 다른 플랫폼에서는 `AppleSignInUnavailable`입니다. Apple은 사용자가 앱에 처음 로그인할 때만 이메일과 이름을 제공하므로 그때 보관하세요. `Nonce`는 소문자 16진수로 된 SHA-256 값으로 요청에 들어가며, 이 값은 아이덴티티 토큰의 `nonce` 클레임에 담깁니다. 서버는 앱에 준 nonce를 해시해 비교합니다. `cx.AppleCredentialState`는 사용자가 그 이후에 자격 증명을 취소했는지 알려 줍니다. 헤드리스 테스트에서는 `app.AppleSignIn`이 `nsgotest.AppleSignInRequest`를 받고 자격 증명이나 오류를 제공합니다.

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

앱은 Apple로 로그인 인타이틀먼트로 서명되어야 하며, `nsgo.yaml`이 요청하면 `build`가 이를 추가합니다. 인타이틀먼트가 없으면 시트가 실패합니다.

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode는 `nsgo dev`의 기기 빌드에 대해 이 기능을 등록합니다. `sign.profile` 또는 `sign.macos_profile`의 프로비저닝 프로필은 Apple로 로그인이 켜진 App ID에서 나온 것이어야 합니다. macOS는 프로필이 있어야만 이를 허용하므로, 디스크 이미지나 Mac에서의 `nsgo dev` 실행은 로그인할 수 없으며, 빌드가 개발자 인타이틀먼트를 요청하지 않는 시뮬레이터도 마찬가지입니다.

## 인앱 구매

`cx.Products`, `cx.Purchase` 및 관련 호출은 `cx.Env().CanPurchase()`가 true인 macOS, iOS, tvOS에서, `nsgo.yaml`이 StoreKit을 요청하는 빌드로 App Store를 통해 판매합니다.

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

앱 자체의 가격이 아니라 스토어가 제공하는 가격 `DisplayPrice`를 표시하세요. 스토어는 각 스토어프론트의 가격을 직접 정합니다. 구매는 트랜잭션 또는 오류로 한 번 응답합니다. 사용자가 시트를 닫으면 `core.PurchaseCancelled`, 구매 요청(Ask to Buy)처럼 승인을 기다리는 동안에는 `core.PurchasePending`, 그 밖에는 스토어의 메시지와 함께 `core.PurchaseFailed`, 다른 플랫폼에서는 `PurchasesUnavailable`입니다. 트랜잭션의 `Signed`, 즉 스토어의 JWS를 앱의 서버로 보내 검증하고, 구매한 것을 제공한 다음 트랜잭션을 완료하세요. 스토어는 완료되지 않은 트랜잭션을 실행할 때마다 앱에 다시 전달합니다.

`cx.ManageSubscriptions`는 Apple의 구독 관리 UI(iOS에서는 시스템 시트, macOS와 tvOS에서는 App Store 구독 페이지)를 엽니다. `cx.RequestRefund`는 트랜잭션에 대한 환불 요청을 시작하고 `core.RefundSuccess` 또는 `core.RefundCancelled`로 응답합니다.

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

`FinishTransaction`은 이미 완료된 트랜잭션에 대해 `PurchaseNotFound`를 반환하며, `CurrentEntitlements`가 반환한 트랜잭션도 마찬가지입니다. 완료된 비소모성 항목은 계속 소유한 상태로 남습니다.

앱이 시작될 때 `OnPurchaseUpdate`를 등록하세요. 핸들러가 등록되기 전에 온 업데이트는 첫 번째 핸들러를 기다립니다. `cx.CurrentEntitlements`는 실행 시 잠금을 해제할 수 있도록 사용자가 현재 소유한 것을 응답하며, 구매 복원 버튼은 `cx.SyncPurchases`를 호출하고, 이 호출은 사용자에게 로그인을 요청할 수 있습니다. `AccountToken`은 트랜잭션과 App Store의 서버 알림이 전달하는 앱 자체의 UUID입니다. macOS는 Mac App Store 빌드에서만 판매하며, App Clip은 아무것도 판매하지 않습니다. Android, watchOS, Windows, Linux, 웹, 미니 프로그램은 현재 `PurchasesUnavailable`로 응답합니다. 구매는 `nsgotest`로 테스트하세요. `Products`, `PurchaseAnswer`, `UpdatePurchase`, `UnfinishedTransactions`가 스토어를 대신합니다. `app.PurchaseRequests`는 스토어 작업을 `nsgotest.PurchaseRequest` 값으로 기록합니다. `purchase`는 `{ status: "purchased", transaction }`, `"pending"` 또는 `"cancelled"`로 resolve되며, `on("update", listener)`가 업데이트를 받습니다.

## 스토어 리뷰

`cx.RequestReview()`는 macOS와 iOS에서는 App Store에, Android에서는 Google Play에 앱 내 평가 요청 창을 요청합니다. `cx.Env().CanRequestReview()`는 서비스를 사용할 수 있는지 보고합니다. 요청 창을 표시할지와 언제 표시할지는 스토어가 결정하며, 결과는 보고되지 않습니다. Apple의 요청 창은 개발 빌드로 테스트하세요. TestFlight 빌드에서는 표시되지 않습니다.

독립 실행형 Android 패키지에는 Play Review SDK, 그 대화상자 액티비티, Play 스토어 가시성 쿼리가 포함되며, 빌드에 Android SDK나 JDK가 필요하지 않습니다. 활성화된 Play 스토어가 없는 기기는 서비스를 사용할 수 없다고 보고합니다. 출시된 패키지는 [내부 앱 공유](https://developer.android.com/guide/playcore/in-app-review/test)로 테스트하세요.

NSGo를 임베드할 때는 Gradle 호스트에 `com.google.android.play:review:2.0.2`를 추가하세요. 앱이 Play 스토어를 볼 수 있도록 호스트의 매니페스트에서 `<queries>` 아래에 `<package android:name="com.android.vending" />`를 추가하세요. 호스트가 코드를 축소한다면, NSGo가 이름으로 로드하므로 아래 규칙으로 Play Review와 Tasks API를 보존하세요.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

테스트에서는 `nsgotest.Environment`에 `CanRequestReview`를 설정하고 `nsgotest.App.ReviewRequests`를 확인하세요.
