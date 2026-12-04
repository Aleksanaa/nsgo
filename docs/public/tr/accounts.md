---
title: Oturum açma ve satın almalar
description: Biyometri, OAuth ve Apple ile Giriş Yap, uygulama içi satın almalar ve mağaza değerlendirmeleri.
group: Platform özellikleri
order: 71
---

## Biyometri

`cx.BiometricAvailability`, Face ID, Touch ID veya bir cihaz parmak izinin kayıtlı olup olmadığını bildirir; Android hangi türün kayıtlı olduğunu söylemez, bu nedenle orada kayıtlı bir parmak izi varsa parmak izi, yoksa cihazda yüz donanımı varsa yüz bildirir. `cx.AuthenticateBiometric` sistemden kullanıcıyı boş olmaması gereken bir gerekçeyle doğrulamasını ister ve başarı, başarısızlık, iptal veya kullanılamazlık bildirir. Uygulama için bir parola yedeği seçmez.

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

Face ID uygulamaları `apple.info` altında `NSFaceIDUsageDescription` bildirir; Android uygulamaları `android.permissions` altında `USE_BIOMETRIC` listeler.

## Oturum açma

`cx.AuthSession`, kullanıcının oturumunu bir web görünümü yerine sistemin kimlik doğrulama oturumunda bir OAuth sağlayıcısıyla açar: macOS, iOS ve watchOS'ta `ASWebAuthenticationSession`, Android'de bir Custom Tab veya tarayıcı, Windows'ta, Linux'ta ve şeması olmayan bir Mac'te varsayılan tarayıcı ve web'de bir açılır pencere. Web'de yönlendirme sayfası geri çağırmasını aynı kaynaklı bir `BroadcastChannel` üzerinden de gönderir; böylece sağlayıcının `Cross-Origin-Opener-Policy`'si açılır pencereyi sayfadan kopardığında da oturum açma tamamlanır. Böyle bir açılır pencere sayfaya kapalı görünür; bu nedenle sağlayıcının sayfasını gösterdikten sonra bir açılır pencereyi kapatmak oturumu ancak 5 dakika sonra iptal edilmiş olarak sonlandırır; oturuma bir iptal düğmesi verin. Protokol uygulamada kalır: uygulama PKCE doğrulayıcısını ve state değerini oluşturur, kendisine verilen yönlendirme için yetkilendirme URL'sini kurar ve kodunu takas etmeden önce geri çağırmayı denetler. İptal etmek başarısız olmak değildir: `errors.Is(err, core.AuthCancelled)` kullanıcının oturumu kapattığını veya döndürülen `cancel`'ın onu sonlandırdığını söyler.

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

Yönlendirme, bir şema ayarlandığında `com.example.app:/oauth2redirect`'tir (Windows, Linux ve Android, işletim sisteminin geri çağırmayı çalışan uygulamaya vermesi için şemayı `nsgo.yaml`'ın `url_schemes` alanında gerektirir; macOS'un, iOS'un ve watchOS'un sistem oturumu bu bildirim olmadan onu yakalar), masaüstlerinin geri döngüsünde (loopback) ise `http://127.0.0.1:<port>/oauth2redirect`'tir; bu nedenle her ikisini de sağlayıcıya, çoğu zaman kendilerine ait istemciler olarak kaydedin. Yalnızca geri döngü için `Scheme`'i boş bırakın ya da iOS 17.4, macOS 14.4 ve watchOS 10.4'ün yakaladığı uygulamanın ilişkili alan adı için onu `Host` ile birlikte `https` olarak ayarlayın. watchOS bir şema veya ilişkili HTTPS alan adı gerektirir; geri döngü yedeği yoktur ve NSGo'nun mevcut watchOS 26 alt sınırı yine geçerlidir. Kapatılmış bir tarayıcı sekmesi bir geri döngü oturumuna hiçbir şey söylemez; bu nedenle ona bir `Timeout` veya bir iptal düğmesi verin. `Ephemeral`, macOS, iOS ve watchOS'tan tarayıcının çerezlerini paylaşmamalarını ister ve Android'de tarayıcının desteklediği yerde özel bir Custom Tab ister; Android'de çerez yalıtımı olduğunu varsaymayın. tvOS ve mini programlar şimdilik `core.AuthUnavailable` yanıtını verir.

Android, eşleşen bir geri çağırmayı olağan `OnOpenLinks`'ten önce tüketir ve geri çağırma olmadan dönmek oturumu iptal edilmiş olarak sonlandırır. Geri çağırması uygulamaya ait özel bir şema kullanmalıdır; boş bir şema, HTTPS geri çağırması veya bildirilmemiş bir şema, oturum açma oturumlarından önce derlenmiş bir Android çalışma zamanında olduğu gibi `core.AuthUnavailable` döndürür.

Bir tarayıcı oturumu yalnızca eşleşen geri çağırma bağlantısını tüketir; ilgisiz ve geç gelen bağlantılar yine `OnOpenLinks`'e ulaşır. Aynı geri çağırma URI'si için başka bir tarayıcı oturumu başlatmak öncekini iptal eder; farklı URI'ler farklı pencerelerde bekleyebilir.

Yetkilendirme URL'si işlevine verilen yönlendirmeyi aynen kullanın. Web ve masaüstü geri döngü yönlendirmeleri, işlev onları almadan önce Unicode yolları kodlar ve nokta bölümlerini çözümler; bir geri döngü `Path`'i kodu çözülmüş metindir, bu nedenle düz bir `%` da kaçışlanır.

Mini programlar bunun yerine `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)` kullanır. Geri çağırma, `Platform`'u (`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin` veya `MiniProgramAlipay`) ve boş olmayan, kısa ömürlü bir `Code` içeren bir `core.MiniProgramCredential` alır. Ana platformun kod takası için onu sunucunuza gönderin; uygulama gizli anahtarını orada tutun. Bu, profil bilgisi istemeden `wx.login`/`qq.login`/`tt.login` ya da Alipay'in temel `auth_base` yetkilendirmesidir. Bir URL açmaz veya bir OAuth URL oluşturucusu çalıştırmaz.

`cx.Env().CanSignInMiniProgram()` ana platform API'sinin kullanılabilirliğini bildirir. Diğer hedefler `core.MiniProgramSignInUnavailable` yanıtını verir; `core.AccessMiniProgramSignIn` olmayan kod `AccessDenied` alır. Douyin varsayılan olarak sessizce sorar: oturum açılmamış bir ana platform `MiniProgramSignInNotSignedIn` döndürür ve `MiniProgramSignInOptions{Prompt: true}` ana platform hesabının oturum açma penceresine izin verir. Bu pencereyi kapatmak `MiniProgramSignInCancelled` döndürür. Anonim bir cihaz kodu hiçbir zaman oturum açmış bir kullanıcı sayılmaz. Testler `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` ve `app.MiniProgramSignIn` ayarlar; `app.MiniProgramSignIns` istekleri kaydeder.

Web görünümlerinin, kullanıcının başka bir yerde (örneğin kendi tarayıcısında) zaten açık olduğu oturumla açılması gereken bir uygulama, o oturumun çerezlerini, sayfa betiklerinin ayarlayamadığı HttpOnly çerezler de dahil olmak üzere `cx.SetWebCookies` ile yazar, ardından sayfaları yükler: done, depo onları tuttuğunda çalışır. Depo, uygulamanın her web görünümünün paylaştığı kalıcı depodur; bu nedenle `Expires` değeri olan çerezler uygulamadan daha uzun yaşar; Gizli (Incognito) görünümler onları görmez, uygulama başına tek bir depo tutan Android hariç. HarmonyOS, web, tvOS ve watchOS `Unavailable` yanıtını verir.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Bir çerezi kaldırmak için onu aynı ad, alan adı ve yolla ve geçmişte kalan bir `Expires` ile yeniden yazın; sıfır bir son kullanma bir oturum çerezi oluşturur. Kaldırmayı gözlemlemesi gereken bir sayfayı yüklemeden önce geri çağırmayı bekleyin.

Tersi yönde, `cx.WebCookies` deponun çerezlerini, `document.cookie`'nin okuyamadığı HttpOnly çerezler ve onların alan adı, yolu, son kullanma tarihi ve bayrakları dahil, sitenin bir sayfası gösteriliyor olsun ya da olmasın listeler: bir `core.WebCookieFilter`, bir `URL`'ye yapılan isteğin göndereceklerini veya bir `Domain`'in ve altındaki her ana makinenin çerezlerini seçer; sıfır filtre ise hepsini seçer. Siteyi Go'dan kullanıcının oturumuyla çağıran veya kullanıcının nerede oturum açtığını gösteren bir uygulama onları bu şekilde okur. `cx.ClearWebsiteData` kullanıcının her siteden oturumunu kapatır: deponun çerezlerini, yerel ve oturum depolamasını, IndexedDB'yi, service worker'ları ve önbellekleri kaldırır; done, bunlar gittiğinde çalışır. Android'in `CookieManager`'ı yalnızca bir URL'nin göndereceği adları ve değerleri yanıtlar; bu nedenle orada yalnızca bir `URL` filtresi listeler, `Domain`'i ana makinesiyle doldurur ve diğer alanları boş bırakır; bir `Domain` filtresi veya sıfır filtre `Unavailable` yanıtını verir; orada temizleme HTTP önbelleğini bırakır. HarmonyOS, web, tvOS ve watchOS her ikisine de `Unavailable` yanıtını verir.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Apple ile Giriş Yap

`cx.SignInWithApple`, `cx.Env().CanSignInWithApple()`'ın true olduğu macOS, iOS ve tvOS'ta uygulamanın kendi düğmesinden sistemin Apple ile Giriş Yap sayfasını gösterir. Kimlik bilgisiyle ya da bir hatayla bir kez yanıt verir: kullanıcı sayfayı kapattığında `core.AppleSignInCancelled` (bu bir başarısızlık değildir), aksi halde `AppleSignInFailed` veya diğer platformlarda `AppleSignInUnavailable`. Apple e-postayı ve adı yalnızca kullanıcının uygulamaya ilk oturum açışında verir; bu nedenle onları o anda saklayın. `Nonce`, isteğe kimlik belirtecinin `nonce` talebinin tuttuğu küçük harfli onaltılık SHA-256 değeri olarak girer: sunucu uygulamaya verdiği nonce'u özetler ve karşılaştırır. `cx.AppleCredentialState` kullanıcının o zamandan beri onu iptal edip etmediğini söyler. Başsız testlerde `app.AppleSignIn` bir `nsgotest.AppleSignInRequest` alır ve kimlik bilgisini veya hatayı sağlar.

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

Uygulama, `nsgo.yaml` istediğinde `build`'in eklediği Apple ile Giriş Yap yetkisiyle imzalanmalıdır; o olmadan sayfa başarısız olur:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode, `nsgo dev`'den gelen cihaz derlemeleri için yeteneği kaydeder; `sign.profile` veya `sign.macos_profile` içindeki bir provisioning profili, Apple ile Giriş Yap'ın açık olduğu bir App ID'den gelmelidir. macOS bunu yalnızca bir profille verir; bu nedenle bir disk görüntüsü veya bir Mac'te `nsgo dev` çalıştırması oturum açamaz, derlemeleri hiçbir geliştirici yetkisi talep etmeyen simülatör de açamaz.

## Uygulama içi satın alımlar

`cx.Products`, `cx.Purchase` ve yanlarındaki çağrılar, `nsgo.yaml`'ı StoreKit isteyen bir derlemede, `cx.Env().CanPurchase()`'ın true olduğu macOS, iOS ve tvOS'ta App Store üzerinden satış yapar:

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

Uygulamanın kendi fiyatlarını değil, her zaman mağazanın verdiği fiyatları (`DisplayPrice`) gösterin: mağaza her vitrini (storefront) kendisi fiyatlandırır. Bir satın alma, işlemle ya da bir hatayla bir kez yanıt verir: kullanıcı sayfayı kapattığında `core.PurchaseCancelled`, Satın Almak İçin Sor'da olduğu gibi onay beklerken `core.PurchasePending`, aksi halde mağazanın ifadeleriyle `core.PurchaseFailed` veya başka yerlerde `PurchasesUnavailable`. Doğrulamak için işlemin `Signed` değerini (mağazanın JWS'si) uygulamanın sunucusuna gönderin, satın alınanı teslim edin, ardından işlemi bitirin; mağaza bitmemiş bir işlemi her açılışta uygulamaya yeniden verir.

`cx.ManageSubscriptions` Apple'ın abonelik yönetimi arayüzünü açar (iOS'ta sistem sayfası, macOS ve tvOS'ta App Store abonelikler sayfası). `cx.RequestRefund` bir işlem için bir iade isteği başlatır ve `core.RefundSuccess` veya `core.RefundCancelled` yanıtını verir.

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

`FinishTransaction`, `CurrentEntitlements`'ın döndürdüğü biri de dahil olmak üzere zaten bitmiş bir işlem için `PurchaseNotFound` döndürür; bitmiş bir tüketilemez ürün sahiplikte kalır.

`OnPurchaseUpdate`'i uygulama başlarken kaydedin: herhangi bir işleyiciden önce gelen güncellemeler ilkini bekler. `cx.CurrentEntitlements` açılışta kilidini açmak için kullanıcının şu anda neye sahip olduğunu yanıtlar ve bir Satın Alımları Geri Yükle düğmesi, kullanıcıdan oturum açmasını isteyebilecek olan `cx.SyncPurchases`'ı çağırır. `AccountToken`, işlemin ve App Store'un sunucu bildirimlerinin taşıdığı, uygulamaya ait bir UUID'dir. macOS yalnızca bir Mac App Store derlemesinde satış yapar ve bir App Clip hiçbir şey satmaz; Android, watchOS, Windows, Linux, web ve mini programlar şimdilik `PurchasesUnavailable` yanıtını verir. Satın alımları, `Products`, `PurchaseAnswer`, `UpdatePurchase` ve `UnfinishedTransactions` değerleri mağazanın yerini tutan `nsgotest` ile test edin. `app.PurchaseRequests` mağaza işlemlerini `nsgotest.PurchaseRequest` değerleri olarak kaydeder.

## Mağaza değerlendirmeleri

`cx.RequestReview()`, macOS'ta ve iOS'ta App Store'dan, Android'de Google Play'den uygulama içi bir puanlama istemi ister. `cx.Env().CanRequestReview()` hizmetin kullanılabilir olup olmadığını bildirir. İstemin gösterilip gösterilmeyeceğine ve ne zaman gösterileceğine mağaza karar verir ve hiçbir sonuç bildirmez. Apple istemini test etmek için bir geliştirme derlemesi kullanın. TestFlight derlemeleri onu bastırır.

Bağımsız Android paketleri Play Review SDK'sını, onun iletişim kutusu etkinliğini ve Play Store görünürlük sorgusunu içerir; bunları derlemek Android SDK'sı veya JDK gerektirmez. Etkin bir Play Store'u olmayan bir cihaz hizmeti kullanılamaz olarak bildirir. Yayımlanmış bir paketi [Internal App Sharing](https://developer.android.com/guide/playcore/in-app-review/test) kullanarak test edin.

NSGo'yu gömerken Gradle ana uygulamasına `com.google.android.play:review:2.0.2` ekleyin. Uygulamanın Play Store'u görebilmesi için ana uygulamanın manifestinde `<queries>` altına `<package android:name="com.android.vending" />` ekleyin. Ana uygulama kodunu küçültüyorsa, NSGo onları adıyla yüklediğinden Play Review ve Tasks API'lerini aşağıdaki kurallarla koruyun.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

Testlerde `nsgotest.Environment` içinde `CanRequestReview`'ı ayarlayın ve `nsgotest.App.ReviewRequests`'i denetleyin.
