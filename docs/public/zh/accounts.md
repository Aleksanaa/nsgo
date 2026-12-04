---
title: 登录与购买
description: 生物识别、OAuth 与通过 Apple 登录、App 内购买和应用内评分。
group: 平台功能
order: 71
---

## 生物识别

`cx.BiometricAvailability` 在不弹出提示的情况下回答设备是否录入了面容 ID、触控 ID、指纹或 Windows Hello（`core.BiometricWindowsHello`）。Android 不说明录入的是哪一种，所以在 Android 上录入了指纹时回答指纹，否则在设备有面部识别硬件时回答面部；Windows 不区分用户配置的具体方式，Windows Hello 可用时回答 `core.BiometricWindowsHello`。`cx.AuthenticateBiometric` 带着一个不能为空的原因请系统确认用户身份，回答成功、失败、取消或不可用。在 macOS、iOS、Android 和 HarmonyOS 上不会回退到设备密码；在 Windows 上会弹出归属于当前窗口的 Windows Hello 提示，并接受用户配置的任意 Windows Hello 验证方式（面部、指纹或 Windows Hello PIN）。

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

使用面容 ID 的应用要在 `apple.info` 下声明 `NSFaceIDUsageDescription`；Android 应用要在 `android.permissions` 中列出 `USE_BIOMETRIC`。

## 登录

`cx.AuthSession` 在系统的认证会话里用 OAuth 服务登录，而不是在网页视图里：macOS、iOS 和 watchOS 用 `ASWebAuthenticationSession`，Windows、Linux 以及没有设置 scheme 的 Mac 用默认浏览器，Web 用弹出窗口。在 Web 上，重定向页面还会通过同源 `BroadcastChannel` 交回回调地址，因此即使服务方的 `Cross-Origin-Opener-Policy` 切断了弹窗与页面的联系，登录也能完成。这样的弹窗在页面看来已经关闭，所以弹窗显示过服务方页面后再被关闭时，会话要等 5 分钟才以取消结束；请为会话提供取消按钮。协议由应用负责：它生成 PKCE 校验码和 state，为传给它的重定向地址拼出授权 URL，并在用 code 换令牌前检查回调。取消不算失败：`errors.Is(err, core.AuthCancelled)` 表示用户关闭了会话，或返回的 `cancel` 结束了它。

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

系统会话能捕获 scheme 的平台上，重定向地址是 `com.example.app:/oauth2redirect`，macOS、iOS 和 watchOS 的系统会话不需要声明这个 scheme，Windows 和 Linux 需要在 `nsgo.yaml` 的 `url_schemes` 中声明，由系统把回调交给运行中的应用；桌面的回环地址上是 `http://127.0.0.1:<端口>/oauth2redirect`，所以两者都要在服务方登记，通常各是一个客户端。`Scheme` 留空则只用回环地址；设为 `https` 并给出 `Host` 则用应用的关联域名，iOS 17.4、macOS 14.4 和 watchOS 10.4 起能捕获。watchOS 必须设置 scheme 或关联 HTTPS 域名，不提供回环回退；NSGo 原有的 watchOS 26 最低要求不变。浏览器标签页被关闭时回环会话无从得知，所以要给它 `Timeout` 或一个取消按钮。`Ephemeral` 让 macOS、iOS 和 watchOS 不共享浏览器的 Cookie。Android、tvOS 和小程序目前回答 `core.AuthUnavailable`。

浏览器会话只消费与自己匹配的回调链接，其他链接和迟到的回调仍交给 `OnOpenLinks`。使用相同回调 URI 启动新会话会取消之前的会话，不同 URI 可以在不同窗口中同时等待。

授权 URL 函数应原样使用收到的重定向地址。Web 和桌面回环重定向会先编码 Unicode 路径并解析点路径段，再把地址交给该函数；回环 `Path` 是未编码文本，所以字面上的 `%` 也会被转义。

应用的 web view 要以用户在别处（例如自己的浏览器里）已有的登录状态打开页面时，用 `cx.SetWebCookies` 写入这次登录的 Cookie，包括页面脚本写不了的 HttpOnly Cookie，再加载页面：存储收下它们后 done 才会运行。写入的是应用所有 web view 共用的持久存储，带 `Expires` 的 Cookie 在应用退出后仍然保留；无痕（Incognito）web view 看不到它们，但 Android 每个应用只有一个存储，那里也看得到。在 Linux 上，libsoup 会拒绝属于公共后缀列表（包括其私有部分）的域名，并在写入任何 Cookie 前使本次调用失败。Web、tvOS 和 watchOS 回答 `Unavailable`。

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

要删除单个 Cookie，请使用相同的名称、域名和路径，将 `Expires` 设为过去的时间；零值过期时间表示会话 Cookie。等待回调后再加载页面，页面才能看到删除后的状态。

反过来，`cx.WebCookies` 列出存储里的 Cookie，包括 `document.cookie` 读不到的 HttpOnly Cookie 及其域名、路径、过期时间和各项标志，不管这个站点的页面是否正在显示：`core.WebCookieFilter` 选出向某个 `URL` 发请求时会带上的 Cookie，或某个 `Domain` 及其下所有主机的 Cookie，零值过滤器选出全部。应用要用用户的登录状态从 Go 调用这个站点，或显示用户登录了哪些站点时，就这样读取。`cx.ClearWebsiteData` 让用户退出所有站点：它删除存储里的 Cookie、本地存储和会话存储、IndexedDB、Service Worker 和缓存，全部删除后 done 才会运行。Android 的 `CookieManager`（以及 API 23 之前的 HarmonyOS）只回答某个 URL 会带上的名称和值，所以那里只有 `URL` 过滤器能列出，`Domain` 填为它的主机，其他字段留空，`Domain` 过滤器和零值过滤器回答 `Unavailable`；Android 上清除不包括 HTTP 缓存。Web、tvOS 和 watchOS 对两者都回答 `Unavailable`。

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## 通过 Apple 登录

`cx.SignInWithApple` 在 macOS、iOS 和 tvOS 上从应用自己的按钮弹出系统的「通过 Apple 登录」面板，这些平台上 `cx.Env().CanSignInWithApple()` 为 true。它只回答一次：给出凭据，或给出错误。用户关闭面板时是 `core.AppleSignInCancelled`，这不算失败；其余是 `AppleSignInFailed`，其他平台上是 `AppleSignInUnavailable`。Apple 只在用户第一次登录这个应用时给出邮箱和姓名，要在那时保存。`Nonce` 以其 SHA-256 的小写十六进制放进请求，身份令牌的 `nonce` 声明里就是这个值：服务器对它交给应用的 nonce 做哈希后比较。`cx.AppleCredentialState` 告诉你用户之后是否撤销了授权。

在无头测试中，`app.AppleSignIn` 接收 `nsgotest.AppleSignInRequest`，并提供凭据或错误。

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

应用必须带着「通过 Apple 登录」的授权签名，`nsgo.yaml` 要求时 `build` 会加上；没有它面板会失败：

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin，用于 iOS 和 tvOS 包以及 Mac App Store 构建
```

`nsgo dev` 的设备构建由 Xcode 注册这项能力；`sign.profile` 或 `sign.macos_profile` 中的描述文件必须来自开启了「通过 Apple 登录」的 App ID。macOS 只在有描述文件时授予它，所以磁盘映像和 Mac 上的 `nsgo dev` 都无法登录，模拟器也不行，它的构建不声明任何开发者授权。

## App 内购买

`cx.Products`、`cx.Purchase` 及其旁边的调用在 macOS、iOS 和 tvOS 上通过 App Store 销售，这些平台上 `cx.Env().CanPurchase()` 为 true，前提是构建的 `nsgo.yaml` 要求了 StoreKit：

```yaml
apple:
  purchases: true  # StoreKit 的库，放进 macOS、iOS 和 tvOS 包；不需要任何授权
```

显示商店给出的价格 `DisplayPrice`，不要显示应用自己定的价格：商店按各地区自行定价。一次购买只回答一次，给出交易或错误：用户关闭面板时是 `core.PurchaseCancelled`，等待批准（如「询问购买」）时是 `core.PurchasePending`，其余是附带商店原话的 `core.PurchaseFailed`，其他平台上是 `PurchasesUnavailable`。把交易的 `Signed`（商店签名的 JWS）交给应用的服务器验证，交付所购内容，再完成这笔交易；未完成的交易每次启动时商店都会再次交给应用。

`cx.ManageSubscriptions` 打开 Apple 的订阅管理界面（iOS 为系统面板，macOS 和 tvOS 为 App Store 订阅页面）。`cx.RequestRefund` 在 iOS 和 macOS 上为交易发起退款请求，并回答 `core.RefundSuccess` 或 `core.RefundCancelled`（tvOS 回答 `core.PurchaseFailed`）。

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

`FinishTransaction` 对已完成的交易返回 `PurchaseNotFound`，即使它仍由 `CurrentEntitlements` 返回；已完成的非消耗型商品仍归用户所有。

在应用启动时注册 `OnPurchaseUpdate`：在任何处理函数之前到达的更新会留给第一个注册的。`cx.CurrentEntitlements` 回答用户当前拥有的内容，供启动时解锁；「恢复购买」按钮调用 `cx.SyncPurchases`，它可能要求用户登录。`AccountToken` 是应用自己的 UUID，交易和 App Store 发给服务器的通知都会带上它。macOS 只有 Mac App Store 构建能销售，App Clip 不销售任何东西；Android、watchOS、Windows、Linux、Web 和小程序目前回答 `PurchasesUnavailable`。用 `nsgotest` 测试购买，它的 `Products`、`PurchaseAnswer`、`ManageSubscriptionsError`、`RefundStatus`、`RefundError`、`UpdatePurchase` 和 `UnfinishedTransactions` 代替商店。`app.PurchaseRequests` 以 `nsgotest.PurchaseRequest` 记录商店操作。

## 应用内评分

在 macOS 和 iOS 上，`cx.RequestReview()` 向 App Store 请求显示应用内评分弹窗。在 Android 上，它向 Google Play 发起请求。`cx.Env().CanRequestReview()` 表示此服务是否可用。商店自行决定是否显示以及何时显示，且不返回结果。请用开发构建验证 Apple 的评分弹窗，TestFlight 构建会隐藏它。

独立 Android 安装包包含 Play Review SDK、弹窗 Activity 和 Play 商店可见性查询，构建时无需 Android SDK 或 JDK。设备没有启用的 Play 商店时，此服务不可用。通过[内部应用分享](https://developer.android.com/guide/playcore/in-app-review/test)验证发行构建。

嵌入 NSGo 时，将 `com.google.android.play:review:2.0.2` 加入 Gradle 宿主，并在宿主清单的 `<queries>` 下添加 `<package android:name="com.android.vending" />`，使应用能够查询 Play 商店。如果宿主会压缩代码，请加入以下规则保留 NSGo 按名称加载的 Play Review 和 Tasks API。

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

测试时，在 `nsgotest.Environment` 中设置 `CanRequestReview`，并检查 `nsgotest.App.ReviewRequests`。
