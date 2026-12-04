---
title: サインインと購入
description: 生体認証、OAuth と Sign in with Apple、アプリ内課金、ストアレビュー。
group: プラットフォーム機能
order: 71
---

## 生体認証

`cx.BiometricAvailability` は、Face ID、Touch ID、デバイスの指紋のいずれかが登録されているかを報告します。Android はどの種類が登録されているかを示さないため、指紋が登録されていれば指紋を報告し、そうでなければデバイスに顔認証のハードウェアがある場合は顔を報告します。`cx.AuthenticateBiometric` は、空であってはならない理由を添えてシステムにユーザーの確認を求め、成功、失敗、キャンセル、利用不可を報告します。アプリのためにパスコードのフォールバックを選ぶことはありません。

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

Face ID を使うアプリは `apple.info` に `NSFaceIDUsageDescription` を宣言し、Android アプリは `android.permissions` に `USE_BIOMETRIC` を記述します。

## サインイン

`cx.AuthSession` は、Web ビューではなくシステムの認証セッションで、OAuth プロバイダーを使ってユーザーをサインインさせます。macOS、iOS、watchOS では `ASWebAuthenticationSession`、Android では Custom Tab またはブラウザー、Windows、Linux、スキームのない Mac ではデフォルトのブラウザー、Web ではポップアップを使います。Web では、リダイレクトページが同一オリジンの `BroadcastChannel` 経由でもコールバックを送るので、プロバイダーの `Cross-Origin-Opener-Policy` がポップアップをページから切り離した場合でもサインインが完了します。そのようなポップアップはページからは閉じているように見えるため、プロバイダーのページを表示した後にポップアップを閉じても、セッションがキャンセルとして終了するのは 5 分後になります。セッションにはキャンセルボタンを用意してください。プロトコルはアプリが担います。アプリは PKCE の verifier と state を作り、渡されたリダイレクト用の認可 URL を組み立て、コードを交換する前にコールバックを検証します。キャンセルは失敗ではありません。`errors.Is(err, core.AuthCancelled)` で、ユーザーがセッションを閉じたことや、返された `cancel` がセッションを終了させたことを判別できます。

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

リダイレクトは、スキームが設定されている場合は `com.example.app:/oauth2redirect`（Windows、Linux、Android では、OS がコールバックを実行中のアプリに渡せるよう `nsgo.yaml` の `url_schemes` に記述する必要があります。macOS、iOS、watchOS のシステムセッションはその宣言なしでも受け取ります）、デスクトップのループバックでは `http://127.0.0.1:<port>/oauth2redirect` になるので、両方をプロバイダーに登録します。多くの場合、それぞれ別のクライアントとして登録します。ループバックだけを使う場合は `Scheme` を空にし、アプリの関連ドメインを使う場合は `Host` とともに `https` を設定します。これは iOS 17.4、macOS 14.4、watchOS 10.4 が受け取ります。watchOS ではスキームまたは関連する HTTPS ドメインが必要で、ループバックのフォールバックはありません。また、NSGo の既存の watchOS 26 という最小要件も引き続き適用されます。ブラウザーのタブが閉じられてもループバックのセッションには何も伝わらないので、`Timeout` かキャンセルボタンを用意してください。`Ephemeral` は、macOS、iOS、watchOS ではブラウザーの Cookie を共有しないよう求め、Android ではブラウザーが対応している場合にプライベートな Custom Tab を要求します。Android で Cookie が分離されると想定しないでください。tvOS とミニプログラムは現在 `core.AuthUnavailable` を返します。

Android は、一致するコールバックを通常の `OnOpenLinks` より先に処理し、コールバックなしで戻るとセッションはキャンセルとして終了します。コールバックにはアプリが所有するプライベートスキームを使う必要があります。空のスキーム、HTTPS のコールバック、宣言されていないスキームの場合は `core.AuthUnavailable` が返り、サインインセッション導入前にビルドされた Android ランタイムでも同様です。

ブラウザーセッションは一致するコールバックのリンクだけを処理します。関係のないリンクや遅れて届いたリンクは引き続き `OnOpenLinks` に届きます。同じコールバック URI で別のブラウザーセッションを開始すると、前のセッションはキャンセルされます。異なる URI であれば、別々のウィンドウで待機できます。

認可 URL を組み立てる関数に渡されたリダイレクトをそのまま使ってください。Web とデスクトップのループバックのリダイレクトは、関数が受け取る前に Unicode のパスをエンコードし、ドットセグメントを解決します。ループバックの `Path` はデコード済みのテキストなので、リテラルの `%` もエスケープされます。

ミニプログラムでは、代わりに `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)` を使います。コールバックは、`Platform`（`MiniProgramWeChat`、`MiniProgramQQ`、`MiniProgramDouyin`、`MiniProgramAlipay`）と、空でない短命の `Code` を持つ `core.MiniProgramCredential` を受け取ります。これをサーバーに送り、ホストのコード交換を行います。アプリのシークレットはサーバー側に保持してください。これは `wx.login`／`qq.login`／`tt.login`、または Alipay の基本的な `auth_base` 認可で、プロフィール情報は要求しません。URL を開いたり OAuth の URL ビルダーを実行したりはしません。

`cx.Env().CanSignInMiniProgram()` はホスト API が利用可能かどうかを報告します。その他のターゲットは `core.MiniProgramSignInUnavailable` を返し、`core.AccessMiniProgramSignIn` を持たないコードは `AccessDenied` を受け取ります。Douyin はデフォルトでサイレントに要求します。ホストにサインインしていない場合は `MiniProgramSignInNotSignedIn` を返し、`MiniProgramSignInOptions{Prompt: true}` を指定するとホストアカウントのログインウィンドウを許可します。そのウィンドウを閉じると `MiniProgramSignInCancelled` が返ります。匿名のデバイスコードがサインイン済みユーザーとみなされることはありません。テストでは `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` と `app.MiniProgramSignIn` を設定し、`app.MiniProgramSignIns` が要求を記録します。

ユーザーが自分のブラウザーなど別の場所ですでにサインインしているのと同じ状態で Web ビューをサインインさせたいアプリは、`cx.SetWebCookies` でそのサインインの Cookie を書き込んでから（ページのスクリプトでは設定できない HttpOnly のものも含む）、ページを読み込みます。done はストアに Cookie が保持されると一度だけ実行されます。このストアはアプリのすべての Web ビューが共有する永続的なストアなので、`Expires` を持つ Cookie はアプリより長く残ります。シークレットモードのビューからは見えませんが、アプリごとに 1 つのストアを持つ Android は例外です。HarmonyOS、Web、tvOS、watchOS は `Unavailable` を返します。

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Cookie を 1 つ削除するには、同じ名前、ドメイン、パスで、`Expires` を過去にして書き込み直します。有効期限が 0 の場合はセッション Cookie になります。削除を反映すべきページを読み込む前に、コールバックを待ってください。

逆方向には、`cx.WebCookies` がストアの Cookie を一覧します。`document.cookie` では読めない HttpOnly の Cookie と、そのドメイン、パス、有効期限、フラグも含み、そのサイトのページが表示されているかどうかは問いません。`core.WebCookieFilter` は、ある `URL` へのリクエストが送る Cookie、またはある `Domain` とその下のすべてのホストの Cookie を選び、ゼロ値のフィルターはすべてを選びます。ユーザーのサインイン状態で Go からサイトを呼び出すアプリや、ユーザーがどこにサインインしているかを表示するアプリは、この方法で読み取ります。`cx.ClearWebsiteData` はユーザーをすべてのサイトからサインアウトさせます。ストアの Cookie、ローカルストレージとセッションストレージ、IndexedDB、Service Worker、キャッシュを削除し、それらがなくなると done が一度実行されます。Android の `CookieManager` は URL が送る名前と値しか返さないため、そこでは `URL` フィルターだけが一覧を返し、`Domain` にそのホストを入れて他のフィールドは空のままにします。`Domain` フィルターやゼロ値のフィルターは `Unavailable` を返します。そこでのクリアでは HTTP キャッシュは残ります。HarmonyOS、Web、tvOS、watchOS はどちらにも `Unavailable` を返します。

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Sign in with Apple

`cx.SignInWithApple` は、`cx.Env().CanSignInWithApple()` が true になる macOS、iOS、tvOS で、アプリ自身のボタンからシステムの Sign in with Apple シートを表示します。資格情報またはエラーで一度だけ応答します。ユーザーがシートを閉じた場合は `core.AppleSignInCancelled` で、これは失敗ではありません。それ以外は `AppleSignInFailed`、その他のプラットフォームでは `AppleSignInUnavailable` です。Apple がメールアドレスと名前を渡すのは、ユーザーがそのアプリに初めてサインインしたときだけなので、そのときに保存してください。`Nonce` は SHA-256 の小文字 16 進数としてリクエストに入り、ID トークンの `nonce` クレームがそれを保持します。サーバーはアプリに渡したノンスをハッシュして比較します。`cx.AppleCredentialState` は、ユーザーがその後に資格情報を取り消したかどうかを示します。ヘッドレステストでは、`app.AppleSignIn` が `nsgotest.AppleSignInRequest` を受け取り、資格情報またはエラーを返します。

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

アプリは Sign in with Apple のエンタイトルメントで署名されている必要があります。`nsgo.yaml` で要求すると `build` が追加します。これがないとシートは失敗します。

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

`nsgo dev` からのデバイス向けビルドでは Xcode がケイパビリティを登録します。`sign.profile` または `sign.macos_profile` のプロビジョニングプロファイルは、Sign in with Apple を有効にした App ID から作成されたものでなければなりません。macOS はプロファイルがある場合にのみこれを許可するため、ディスクイメージや Mac 上の `nsgo dev` の実行ではサインインできません。シミュレーターも同様で、そのビルドは開発者向けのエンタイトルメントを一切要求しません。

## アプリ内課金

`cx.Products`、`cx.Purchase` とその関連の呼び出しは、`nsgo.yaml` で StoreKit を要求したビルドにおいて、`cx.Env().CanPurchase()` が true になる macOS、iOS、tvOS で App Store を通じて販売します。

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

ストアが返す価格 `DisplayPrice` を表示し、アプリ独自の価格は決して表示しないでください。ストアは各ストアフロントの価格を自ら設定します。購入は、トランザクションまたはエラーで一度だけ応答します。ユーザーがシートを閉じた場合は `core.PurchaseCancelled`、「承認と購入のリクエスト」のように承認を待っている間は `core.PurchasePending`、それ以外はストアのメッセージ付きの `core.PurchaseFailed`、その他の環境では `PurchasesUnavailable` です。トランザクションの `Signed`（ストアの JWS）をアプリのサーバーに送って検証し、購入されたものを提供してから、トランザクションを完了させます。ストアは完了していないトランザクションを起動のたびに再びアプリに渡します。

`cx.ManageSubscriptions` は Apple のサブスクリプション管理 UI（iOS ではシステムのシート、macOS と tvOS では App Store のサブスクリプションページ）を開きます。`cx.RequestRefund` はトランザクションの返金リクエストを開始し、`core.RefundSuccess` または `core.RefundCancelled` で応答します。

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

`FinishTransaction` は、`CurrentEntitlements` が返したものを含め、すでに完了したトランザクションに対しては `PurchaseNotFound` を返します。完了した非消耗型アイテムは引き続き所有されたままです。

アプリの起動時に `OnPurchaseUpdate` を登録してください。ハンドラーより前に届いた更新は、最初のハンドラーを待ちます。`cx.CurrentEntitlements` はユーザーが現在所有しているものを返すので、起動時にそれをアンロックします。「購入を復元」ボタンは `cx.SyncPurchases` を呼び出し、これはユーザーにサインインを求めることがあります。`AccountToken` はアプリ独自の UUID で、トランザクションと App Store のサーバー通知に含まれます。macOS では Mac App Store ビルドでのみ販売でき、App Clip では何も販売できません。Android、watchOS、Windows、Linux、Web、ミニプログラムは現在 `PurchasesUnavailable` を返します。購入のテストには `nsgotest` を使い、その `Products`、`PurchaseAnswer`、`UpdatePurchase`、`UnfinishedTransactions` がストアの代わりになります。`app.PurchaseRequests` はストアの操作を `nsgotest.PurchaseRequest` の値として記録します。`purchase` は `{ status: "purchased", transaction }`、`"pending"`、`"cancelled"` のいずれかで解決され、`on("update", listener)` は更新を受け取ります。

## ストアのレビュー

`cx.RequestReview()` は、macOS と iOS では App Store に、Android では Google Play に、アプリ内評価のプロンプトを要求します。`cx.Env().CanRequestReview()` はサービスが利用可能かどうかを報告します。プロンプトを表示するかどうかとそのタイミングはストアが決め、結果は報告されません。Apple のプロンプトをテストするには開発ビルドを使います。TestFlight のビルドでは表示されません。

スタンドアロンの Android パッケージには、Play Review SDK、そのダイアログのアクティビティ、Play ストアの可視性クエリが含まれます。ビルドに Android SDK や JDK は必要ありません。有効な Play ストアのないデバイスでは、サービスは利用不可と報告されます。リリース済みのパッケージは [内部アプリ共有](https://developer.android.com/guide/playcore/in-app-review/test) を使ってテストします。

NSGo を埋め込む場合は、Gradle のホストに `com.google.android.play:review:2.0.2` を追加します。アプリが Play ストアを参照できるよう、ホストのマニフェストの `<queries>` の下に `<package android:name="com.android.vending" />` を追加します。ホストがコードを圧縮する場合、NSGo は Play Review と Tasks の API を名前で読み込むため、以下のルールでそれらを保持してください。

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

テストでは、`nsgotest.Environment` で `CanRequestReview` を設定し、`nsgotest.App.ReviewRequests` を確認します。
