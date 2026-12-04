---
title: Đăng nhập và mua hàng
description: Sinh trắc học, OAuth và Đăng nhập bằng Apple, mua hàng trong ứng dụng và đánh giá trên cửa hàng.
group: Tính năng nền tảng
order: 71
---

## Sinh trắc học

`cx.BiometricAvailability` báo cáo Face ID, Touch ID hoặc vân tay của thiết bị đã được đăng ký hay chưa; Android không cho biết loại nào đã được đăng ký, nên ở đó nó báo vân tay khi có vân tay được đăng ký và nếu không thì báo khuôn mặt khi thiết bị có phần cứng nhận diện khuôn mặt. `cx.AuthenticateBiometric` yêu cầu hệ thống xác nhận người dùng kèm một lý do, lý do này không được để trống, và báo cáo thành công, thất bại, bị hủy hoặc không khả dụng. Nó không chọn phương án dự phòng bằng mật mã cho ứng dụng.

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

Ứng dụng dùng Face ID khai báo `NSFaceIDUsageDescription` trong `apple.info`; ứng dụng Android liệt kê `USE_BIOMETRIC` trong `android.permissions`.

## Đăng nhập

`cx.AuthSession` đăng nhập người dùng với một nhà cung cấp OAuth trong phiên xác thực của hệ thống thay vì một web view: `ASWebAuthenticationSession` trên macOS, iOS và watchOS, một Custom Tab hoặc trình duyệt trên Android, trình duyệt mặc định trên Windows, Linux và một máy Mac không có scheme, và một cửa sổ bật lên trên web. Trên web, trang chuyển hướng cũng gửi callback của nó qua một `BroadcastChannel` cùng origin, nên việc đăng nhập hoàn tất khi `Cross-Origin-Opener-Policy` của nhà cung cấp cắt cửa sổ bật lên khỏi trang. Một cửa sổ bật lên như vậy được trang coi là đã đóng, nên việc đóng một cửa sổ bật lên sau khi nó đã hiển thị trang của nhà cung cấp chỉ kết thúc phiên ở trạng thái bị hủy sau 5 phút; hãy cung cấp cho phiên một nút hủy. Ứng dụng giữ giao thức: nó tạo PKCE verifier và state, dựng URL ủy quyền cho redirect mà nó được cung cấp, và kiểm tra callback trước khi đổi code của nó. Hủy không phải là thất bại: `errors.Is(err, core.AuthCancelled)` cho biết người dùng đã đóng phiên, hoặc hàm `cancel` được trả về đã kết thúc nó.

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

Redirect là `com.example.app:/oauth2redirect` khi một scheme được đặt (Windows, Linux và Android cần nó trong `url_schemes` của `nsgo.yaml` để hệ điều hành chuyển callback cho ứng dụng đang chạy; phiên hệ thống của macOS, iOS và watchOS bắt được nó mà không cần khai báo đó), và `http://127.0.0.1:<port>/oauth2redirect` trên loopback của máy tính, vì vậy hãy đăng ký cả hai với nhà cung cấp, thường dưới dạng các client riêng biệt. Để trống `Scheme` để chỉ dùng loopback, hoặc đặt nó thành `https` cùng `Host` cho tên miền liên kết của ứng dụng, mà iOS 17.4, macOS 14.4 và watchOS 10.4 bắt được. watchOS yêu cầu một scheme hoặc tên miền HTTPS liên kết; nó không có phương án dự phòng loopback, và mức tối thiểu watchOS 26 hiện có của NSGo vẫn áp dụng. Một tab trình duyệt bị đóng không báo gì cho một phiên loopback, nên hãy cho nó một `Timeout` hoặc một nút hủy. `Ephemeral` yêu cầu macOS, iOS và watchOS không chia sẻ cookie của trình duyệt, và yêu cầu một Custom Tab riêng tư trên Android ở nơi trình duyệt hỗ trợ; đừng giả định cookie được cô lập trên Android. tvOS và mini program hiện trả lời `core.AuthUnavailable`.

Android tiêu thụ một callback khớp trước `OnOpenLinks` thông thường, và việc quay lại mà không có callback sẽ kết thúc phiên ở trạng thái bị hủy. Callback của nó phải dùng một scheme riêng do ứng dụng sở hữu; một scheme rỗng, callback HTTPS hoặc scheme chưa khai báo trả về `core.AuthUnavailable`, cũng như một runtime Android được dựng trước khi có phiên đăng nhập.

Một phiên trình duyệt chỉ tiêu thụ liên kết callback khớp với nó; các liên kết không liên quan và đến muộn vẫn tới được `OnOpenLinks`. Bắt đầu một phiên trình duyệt khác cho cùng URI callback sẽ hủy phiên trước đó; các URI khác nhau có thể chờ trong các cửa sổ khác nhau.

Hãy dùng chính xác redirect được truyền vào hàm URL ủy quyền. Các redirect web và loopback trên máy tính mã hóa các đường dẫn Unicode và phân giải các đoạn dấu chấm trước khi hàm nhận chúng; một `Path` loopback là văn bản đã giải mã, nên một ký tự `%` nguyên văn cũng được thoát.

Mini program dùng `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)` thay vào đó. Hàm gọi lại nhận một `core.MiniProgramCredential` với `Platform` của nó (`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin` hoặc `MiniProgramAlipay`) và một `Code` không rỗng, tồn tại ngắn. Gửi nó tới máy chủ của bạn để đổi code với host; giữ app secret ở đó. Đây là `wx.login`/`qq.login`/`tt.login`, hoặc ủy quyền cơ bản `auth_base` của Alipay, mà không yêu cầu thông tin hồ sơ. Nó không mở URL hay chạy hàm dựng URL OAuth.

`cx.Env().CanSignInMiniProgram()` báo cáo API của host có khả dụng không. Các target khác trả lời `core.MiniProgramSignInUnavailable`; mã không có `core.AccessMiniProgramSignIn` nhận `AccessDenied`. Douyin mặc định hỏi một cách im lặng: một host chưa đăng nhập trả về `MiniProgramSignInNotSignedIn`, và `MiniProgramSignInOptions{Prompt: true}` cho phép cửa sổ đăng nhập tài khoản host của nó. Đóng cửa sổ đó trả về `MiniProgramSignInCancelled`. Một mã thiết bị ẩn danh không bao giờ được tính là người dùng đã đăng nhập. Các bài kiểm thử đặt `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` và `app.MiniProgramSignIn`; `app.MiniProgramSignIns` ghi lại các yêu cầu.

Một ứng dụng mà các web view của nó cần được đăng nhập như người dùng đã đăng nhập ở nơi khác, chẳng hạn trong trình duyệt của chính họ, sẽ ghi cookie của lần đăng nhập đó bằng `cx.SetWebCookies`, kể cả cookie HttpOnly mà script của trang không đặt được, rồi tải các trang: done chạy khi kho đã giữ chúng. Kho này là kho bền vững mà mọi web view của ứng dụng dùng chung, nên cookie có `Expires` tồn tại lâu hơn ứng dụng; các view Incognito không thấy chúng, trừ trên Android, nơi giữ một kho cho mỗi ứng dụng. HarmonyOS, web, tvOS và watchOS trả lời `Unavailable`.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Để xóa một cookie, hãy ghi lại nó với cùng tên, tên miền và đường dẫn và `Expires` ở quá khứ; thời hạn bằng 0 tạo ra một cookie phiên. Hãy chờ hàm gọi lại trước khi tải một trang cần thấy việc xóa đó.

Theo chiều ngược lại, `cx.WebCookies` liệt kê các cookie của kho, kể cả cookie HttpOnly cùng tên miền, đường dẫn, thời hạn và các cờ của chúng, những thứ mà `document.cookie` không đọc được, dù có hay không có trang nào của trang web đang hiển thị: một `core.WebCookieFilter` chọn những cookie mà một yêu cầu tới một `URL` sẽ gửi, hoặc những cookie của một `Domain` và mọi host bên dưới nó, còn bộ lọc rỗng thì chọn tất cả. Một ứng dụng gọi trang web từ Go bằng thông tin đăng nhập của người dùng, hoặc hiển thị nơi người dùng đã đăng nhập, sẽ đọc chúng theo cách này. `cx.ClearWebsiteData` đăng xuất người dùng khỏi mọi trang web: nó xóa cookie của kho, local storage và session storage, IndexedDB, service worker và bộ nhớ đệm, và done chạy khi chúng đã bị xóa. `CookieManager` của Android chỉ trả lời tên và giá trị mà một URL sẽ gửi, nên ở đó chỉ bộ lọc `URL` liệt kê được, điền `Domain` bằng host của nó và để trống các trường khác, còn bộ lọc `Domain` hoặc bộ lọc rỗng trả lời `Unavailable`; việc xóa ở đó để lại bộ nhớ đệm HTTP. HarmonyOS, web, tvOS và watchOS trả lời `Unavailable` cho cả hai.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Sign in with Apple

`cx.SignInWithApple` hiển thị sheet Sign in with Apple của hệ thống từ nút riêng của ứng dụng trên macOS, iOS và tvOS, ở nơi `cx.Env().CanSignInWithApple()` là true. Nó trả lời một lần bằng thông tin xác thực, hoặc bằng một lỗi: `core.AppleSignInCancelled` khi người dùng đóng sheet, vốn không phải là thất bại, nếu không thì `AppleSignInFailed` hoặc, trên các nền tảng khác, `AppleSignInUnavailable`. Apple chỉ cung cấp email và tên trong lần đăng nhập đầu tiên của người dùng vào ứng dụng, vì vậy hãy giữ chúng lúc đó. `Nonce` được đưa vào yêu cầu dưới dạng SHA-256 của nó ở hệ hex chữ thường, mà claim `nonce` của identity token chứa: máy chủ băm nonce mà nó đã cấp cho ứng dụng và so sánh. `cx.AppleCredentialState` cho biết người dùng đã thu hồi nó kể từ đó chưa. Trong kiểm thử headless, `app.AppleSignIn` nhận một `nsgotest.AppleSignInRequest` và cung cấp thông tin xác thực hoặc lỗi.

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

Ứng dụng phải được ký với entitlement Sign in with Apple, mà `build` thêm vào khi `nsgo.yaml` yêu cầu; nếu thiếu, sheet sẽ thất bại:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode đăng ký khả năng này cho các bản dựng thiết bị từ `nsgo dev`; một provisioning profile trong `sign.profile` hoặc `sign.macos_profile` phải đến từ một App ID đã bật Sign in with Apple. macOS chỉ cấp nó kèm một profile, nên một disk image hoặc một lần chạy `nsgo dev` trên máy Mac không thể đăng nhập, và trình giả lập cũng vậy, vì các bản dựng của nó không yêu cầu entitlement nhà phát triển nào.

## Mua hàng trong ứng dụng

`cx.Products`, `cx.Purchase` và các lời gọi bên cạnh chúng bán hàng thông qua App Store trên macOS, iOS và tvOS, ở nơi `cx.Env().CanPurchase()` là true, trong một bản dựng có `nsgo.yaml` yêu cầu StoreKit:

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

Hãy hiển thị giá mà cửa hàng cung cấp, `DisplayPrice`, không bao giờ dùng giá riêng của ứng dụng: cửa hàng tự định giá cho từng storefront. Một giao dịch mua trả lời một lần, bằng giao dịch hoặc một lỗi: `core.PurchaseCancelled` khi người dùng đóng sheet, `core.PurchasePending` trong khi chờ phê duyệt, như với Ask to Buy, và nếu không thì `core.PurchaseFailed`, kèm lời của cửa hàng, hoặc `PurchasesUnavailable` ở nơi khác. Gửi `Signed` của giao dịch, tức JWS của cửa hàng, tới máy chủ của ứng dụng để xác minh, giao những gì đã mua, rồi hoàn tất nó; cửa hàng sẽ trao lại một giao dịch chưa hoàn tất cho ứng dụng ở mỗi lần khởi chạy.

`cx.ManageSubscriptions` mở giao diện quản lý gói đăng ký của Apple (sheet hệ thống trên iOS, trang gói đăng ký của App Store trên macOS và tvOS). `cx.RequestRefund` bắt đầu một yêu cầu hoàn tiền cho một giao dịch và trả lời `core.RefundSuccess` hoặc `core.RefundCancelled`.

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

`FinishTransaction` trả về `PurchaseNotFound` cho một giao dịch đã hoàn tất, kể cả một giao dịch được trả về bởi `CurrentEntitlements`; một mặt hàng không tiêu hao đã hoàn tất vẫn thuộc quyền sở hữu.

Đăng ký `OnPurchaseUpdate` khi ứng dụng khởi động: các cập nhật đến trước bất kỳ trình xử lý nào sẽ chờ trình xử lý đầu tiên. `cx.CurrentEntitlements` trả lời những gì người dùng hiện sở hữu, để mở khóa chúng khi khởi chạy, và một nút Restore Purchases gọi `cx.SyncPurchases`, có thể yêu cầu người dùng đăng nhập. `AccountToken` là một UUID riêng của ứng dụng mà giao dịch và các thông báo máy chủ của App Store mang theo. macOS chỉ bán trong một bản dựng Mac App Store, và một App Clip không bán gì; Android, watchOS, Windows, Linux, web và mini program hiện trả lời `PurchasesUnavailable`. Kiểm thử mua hàng bằng `nsgotest`, với `Products`, `PurchaseAnswer`, `UpdatePurchase` và `UnfinishedTransactions` đóng vai cửa hàng. `app.PurchaseRequests` ghi lại các thao tác của cửa hàng dưới dạng các giá trị `nsgotest.PurchaseRequest`.

## Đánh giá trên cửa hàng

`cx.RequestReview()` yêu cầu một lời nhắc đánh giá trong ứng dụng từ App Store trên macOS và iOS, hoặc Google Play trên Android. `cx.Env().CanRequestReview()` báo cáo dịch vụ có khả dụng không. Cửa hàng quyết định có hiển thị lời nhắc hay không và khi nào, và không báo cáo kết quả. Dùng một bản dựng phát triển để kiểm thử lời nhắc của Apple. Các bản dựng TestFlight chặn nó.

Các gói Android độc lập bao gồm Play Review SDK, activity hộp thoại của nó và truy vấn hiển thị Play Store; việc dựng chúng không cần Android SDK hay JDK. Một thiết bị không có Play Store được bật báo cáo dịch vụ là không khả dụng. Kiểm thử một gói đã phát hành bằng [Internal App Sharing](https://developer.android.com/guide/playcore/in-app-review/test).

Khi nhúng NSGo, thêm `com.google.android.play:review:2.0.2` vào host Gradle. Trong manifest của host, thêm `<package android:name="com.android.vending" />` dưới `<queries>` để ứng dụng có thể thấy Play Store. Nếu host thu gọn mã, hãy giữ lại các API Play Review và Tasks bằng các quy tắc dưới đây, vì NSGo tải chúng theo tên.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

Trong kiểm thử, đặt `CanRequestReview` trong `nsgotest.Environment` và kiểm tra `nsgotest.App.ReviewRequests`.
