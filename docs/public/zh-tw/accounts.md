---
title: 登入與購買
description: 生物辨識、OAuth 與「使用 Apple 登入」、App 內購買和應用內評分。
group: 平台功能
order: 71
---

## 生物辨識

`cx.BiometricAvailability` 會回報是否已登錄 Face ID、Touch ID 或裝置指紋；Android 不會說明登錄的是哪一種，因此在那裡當有登錄指紋時會回報指紋，否則當裝置具備臉部辨識硬體時會回報臉部。`cx.AuthenticateBiometric` 會以一個不可為空的理由請系統確認使用者身分，並回報成功、失敗、取消或無法使用。它不會替應用程式選擇密碼後備方案。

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

使用 Face ID 的應用程式需在 `apple.info` 下宣告 `NSFaceIDUsageDescription`；Android 應用程式需在 `android.permissions` 下列出 `USE_BIOMETRIC`。

## 登入

`cx.AuthSession` 會在系統的驗證工作階段中，而非網頁檢視中，讓使用者透過 OAuth 提供者登入：在 macOS、iOS 與 watchOS 上使用 `ASWebAuthenticationSession`，在 Android 上使用 Custom Tab 或瀏覽器，在 Windows、Linux 以及未設定 scheme 的 Mac 上使用預設瀏覽器，在網頁上則使用彈出視窗。在網頁上，重新導向頁面也會透過同源的 `BroadcastChannel` 送出其回呼，因此即使提供者的 `Cross-Origin-Opener-Policy` 切斷了彈出視窗與頁面的關聯，登入仍能完成。這樣的彈出視窗對頁面而言會被視為已關閉，因此在彈出視窗顯示過提供者的頁面後將其關閉，工作階段要到 5 分鐘後才會以取消結束；請為工作階段提供取消按鈕。協定由應用程式自己維護：它產生 PKCE 驗證碼與 state，為所提供的重新導向建立授權 URL，並在交換授權碼前檢查回呼。取消並不是失敗：`errors.Is(err, core.AuthCancelled)` 表示使用者關閉了工作階段，或回傳的 `cancel` 結束了它。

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

設定了 scheme 時，重新導向為 `com.example.app:/oauth2redirect`（Windows、Linux 與 Android 需要在 `nsgo.yaml` 的 `url_schemes` 中加入它，作業系統才會將回呼交給執行中的應用程式；macOS、iOS 與 watchOS 的系統工作階段無需該宣告即可攔截），而在桌面平台的迴路位址上則為 `http://127.0.0.1:<port>/oauth2redirect`，因此請向提供者註冊兩者，通常是各自作為獨立的用戶端。若只使用迴路位址，請將 `Scheme` 留空；或將其設為 `https` 並搭配 `Host` 使用應用程式的關聯網域，iOS 17.4、macOS 14.4 與 watchOS 10.4 可攔截此類回呼。watchOS 需要 scheme 或關聯的 HTTPS 網域；它沒有迴路位址後備方案，且 NSGo 既有的 watchOS 26 最低版本要求仍然適用。關閉的瀏覽器分頁不會通知迴路位址工作階段，因此請為它設定 `Timeout` 或提供取消按鈕。`Ephemeral` 會要求 macOS、iOS 與 watchOS 不共用瀏覽器的 cookie，並在 Android 上於瀏覽器支援時請求私密的 Custom Tab；請勿假設 Android 上的 cookie 是隔離的。tvOS 與小程式目前會回應 `core.AuthUnavailable`。

Android 會在一般的 `OnOpenLinks` 之前取用相符的回呼，而在沒有回呼的情況下返回會讓工作階段以取消結束。其回呼必須使用應用程式擁有的私有 scheme；空的 scheme、HTTPS 回呼或未宣告的 scheme 會回傳 `core.AuthUnavailable`，在登入工作階段功能推出前建置的 Android 執行階段也是如此。

瀏覽器工作階段只會取用與其相符的回呼連結；不相關與較晚抵達的連結仍會送到 `OnOpenLinks`。為同一個回呼 URI 啟動另一個瀏覽器工作階段會取消較早的那個；不同的 URI 可以在不同視窗中等待。

請使用傳給授權 URL 函式的確切重新導向。網頁與桌面迴路位址的重新導向會在函式收到之前，先將 Unicode 路徑編碼並解析點區段；迴路位址的 `Path` 是解碼後的文字，因此字面上的 `%` 也會被跳脫。

小程式則改用 `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)`。回呼函式會收到一個 `core.MiniProgramCredential`，其中包含 `Platform`（`MiniProgramWeChat`、`MiniProgramQQ`、`MiniProgramDouyin` 或 `MiniProgramAlipay`）以及一個非空、短效的 `Code`。請將它傳送到你的伺服器，以進行宿主平台的授權碼交換；應用程式密鑰請保存在伺服器上。這對應 `wx.login`／`qq.login`／`tt.login`，或支付寶的基本 `auth_base` 授權，不會請求個人資料。它不會開啟 URL，也不會執行 OAuth URL 建構函式。

`cx.Env().CanSignInMiniProgram()` 會回報宿主 API 是否可用。其他目標會回應 `core.MiniProgramSignInUnavailable`；沒有 `core.AccessMiniProgramSignIn` 的程式碼會得到 `AccessDenied`。抖音預設會以靜默方式請求：未登入的宿主會回傳 `MiniProgramSignInNotSignedIn`，而 `MiniProgramSignInOptions{Prompt: true}` 允許顯示其宿主帳號登入視窗。關閉該視窗會回傳 `MiniProgramSignInCancelled`。匿名的裝置代碼絕不算作已登入的使用者。測試可設定 `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` 與 `app.MiniProgramSignIn`；`app.MiniProgramSignIns` 會記錄請求。

若應用程式的網頁檢視應以使用者在其他地方（例如在他們自己的瀏覽器中）已登入的身分登入，可以使用 `cx.SetWebCookies` 寫入該登入的 cookie，包括頁面腳本無法設定的 HttpOnly cookie，然後再載入頁面：done 會在存放區保存這些 cookie 後執行一次。該存放區是應用程式所有網頁檢視共用的永久存放區，因此帶有 `Expires` 的 cookie 會比應用程式存續得更久；無痕檢視看不到它們，但 Android 除外，因為它為每個應用程式只保留一個存放區。HarmonyOS、網頁、tvOS 與 watchOS 會回應 `Unavailable`。

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

若要移除一個 cookie，請以相同的名稱、網域與路徑再次寫入它，並將 `Expires` 設為過去的時間；到期時間為零則會產生工作階段 cookie。在載入應觀察到該移除結果的頁面之前，請等待回呼。

反過來，`cx.WebCookies` 會列出存放區中的 cookie，包括 `document.cookie` 無法讀取的 HttpOnly cookie，以及它們的網域、路徑、到期時間與旗標，無論該網站的頁面是否正在顯示：`core.WebCookieFilter` 可挑選對某個 `URL` 發出請求時會送出的 cookie，或某個 `Domain` 及其下所有主機的 cookie，零值篩選器則會挑選全部。以使用者的登入身分從 Go 呼叫網站，或顯示使用者已登入哪些網站的應用程式，就是以這種方式讀取它們。`cx.ClearWebsiteData` 會讓使用者登出所有網站：它會移除存放區的 cookie、本機與工作階段儲存空間、IndexedDB、service worker 與快取，並在它們全部清除後執行一次 done。Android 的 `CookieManager` 只會回應某個 URL 會送出的名稱與值，因此在那裡只有 `URL` 篩選器能列出 cookie，並以其主機填入 `Domain`、其他欄位留空，而 `Domain` 篩選器或零值篩選器會回應 `Unavailable`；在那裡清除時會保留 HTTP 快取。HarmonyOS、網頁、tvOS 與 watchOS 對兩者皆回應 `Unavailable`。

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## 使用 Apple 登入

`cx.SignInWithApple` 會在 macOS、iOS 與 tvOS 上，於 `cx.Env().CanSignInWithApple()` 為 true 時，從應用程式自己的按鈕顯示系統的「使用 Apple 登入」表單。它會回應一次，提供認證資料或錯誤：使用者關閉表單時為 `core.AppleSignInCancelled`，這並不算失敗；否則為 `AppleSignInFailed`，或在其他平台上為 `AppleSignInUnavailable`。Apple 只在使用者第一次登入該應用程式時提供電子郵件與姓名，因此請在那時保存它們。`Nonce` 會以其 SHA-256 的小寫十六進位形式放入請求中，並保存在身分權杖的 `nonce` 宣告裡：伺服器會對它提供給應用程式的 nonce 進行雜湊並比對。`cx.AppleCredentialState` 會告知使用者之後是否已撤銷它。在無頭測試中，`app.AppleSignIn` 會接收一個 `nsgotest.AppleSignInRequest`，並提供認證資料或錯誤。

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

應用程式必須以「使用 Apple 登入」權利簽署，當 `nsgo.yaml` 要求時，`build` 會加入它；沒有它，表單就會失敗：

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode 會為 `nsgo dev` 的裝置建置註冊此功能；`sign.profile` 或 `sign.macos_profile` 中的佈建描述檔必須來自已開啟「使用 Apple 登入」的 App ID。macOS 只在有描述檔時才會授予它，因此磁碟映像檔或在 Mac 上以 `nsgo dev` 執行的應用程式無法登入，模擬器也不行，因為其建置不宣告任何開發者權利。

## App 內購買

`cx.Products`、`cx.Purchase` 以及與之並列的呼叫，會在 macOS、iOS 與 tvOS 上透過 App Store 進行銷售，前提是 `cx.Env().CanPurchase()` 為 true，且建置的 `nsgo.yaml` 要求使用 StoreKit：

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

請顯示商店提供的價格 `DisplayPrice`，絕不要顯示應用程式自訂的價格：商店會自行為每個店面定價。購買會回應一次，提供交易或錯誤：使用者關閉表單時為 `core.PurchaseCancelled`；等待核准期間（例如「購買前詢問」）為 `core.PurchasePending`；否則為附帶商店說明文字的 `core.PurchaseFailed`，或在其他地方為 `PurchasesUnavailable`。請將交易的 `Signed`（商店的 JWS）傳送到應用程式的伺服器進行驗證，交付所購買的內容，然後完成該交易；商店會在每次啟動時將未完成的交易再次交給應用程式。

`cx.ManageSubscriptions` 會開啟 Apple 的訂閱管理介面（在 iOS 上為系統表單，在 macOS 與 tvOS 上為 App Store 的訂閱頁面）。`cx.RequestRefund` 會為一筆交易發起退款請求，並回應 `core.RefundSuccess` 或 `core.RefundCancelled`。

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

對於已完成的交易，包括 `CurrentEntitlements` 回傳的交易，`FinishTransaction` 會回傳 `PurchaseNotFound`；已完成的非消耗性項目仍歸使用者所有。

請在應用程式啟動時註冊 `OnPurchaseUpdate`：在任何處理常式出現之前抵達的更新會等待第一個處理常式。`cx.CurrentEntitlements` 會回應使用者目前擁有的項目，以便在啟動時解鎖它們，而「回復購買」按鈕會呼叫 `cx.SyncPurchases`，這可能會要求使用者登入。`AccountToken` 是應用程式自己的 UUID，會由交易與 App Store 的伺服器通知攜帶。macOS 只在 Mac App Store 建置中進行銷售，App Clip 則不銷售任何東西；Android、watchOS、Windows、Linux、網頁與小程式目前會回應 `PurchasesUnavailable`。請以 `nsgotest` 測試購買，其 `Products`、`PurchaseAnswer`、`UpdatePurchase` 與 `UnfinishedTransactions` 會代替商店。`app.PurchaseRequests` 會將商店操作記錄為 `nsgotest.PurchaseRequest` 值。

## 商店評分

`cx.RequestReview()` 會在 macOS 與 iOS 上向 App Store、在 Android 上向 Google Play 請求 App 內評分提示。`cx.Env().CanRequestReview()` 會回報該服務是否可用。是否以及何時顯示提示由商店決定，且不會回報任何結果。請使用開發建置來測試 Apple 的提示。TestFlight 建置會抑制它。

獨立的 Android 套件包含 Play Review SDK、其對話框活動與 Play 商店可見性查詢；建置它們不需要 Android SDK 或 JDK。沒有啟用 Play 商店的裝置會回報該服務無法使用。請使用[內部應用程式分享](https://developer.android.com/guide/playcore/in-app-review/test)測試已發佈的套件。

嵌入 NSGo 時，請將 `com.google.android.play:review:2.0.2` 加入 Gradle 主機。在主機的資訊清單中，於 `<queries>` 下加入 `<package android:name="com.android.vending" />`，讓應用程式能看到 Play 商店。若主機會縮減其程式碼，請以下列規則保留 Play Review 與 Tasks API，因為 NSGo 是依名稱載入它們的。

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

在測試中，請在 `nsgotest.Environment` 中設定 `CanRequestReview`，並檢查 `nsgotest.App.ReviewRequests`。
