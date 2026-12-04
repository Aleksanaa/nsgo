---
title: Masuk dan pembelian
description: Biometrik, OAuth dan Masuk dengan Apple, pembelian dalam aplikasi, dan ulasan toko.
group: Fitur platform
order: 71
---

## Biometrik

`cx.BiometricAvailability` melaporkan apakah Face ID, Touch ID, atau sidik jari perangkat telah didaftarkan; Android tidak menyebutkan jenis mana yang didaftarkan, sehingga di sana fungsi ini melaporkan sidik jari jika ada yang didaftarkan dan selain itu wajah jika perangkat memiliki perangkat keras wajah. `cx.AuthenticateBiometric` meminta sistem untuk mengonfirmasi pengguna dengan sebuah alasan, yang tidak boleh kosong, dan melaporkan keberhasilan, kegagalan, pembatalan, atau ketidaktersediaan. Fungsi ini tidak memilihkan cadangan kode sandi untuk aplikasi.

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

Aplikasi Face ID mendeklarasikan `NSFaceIDUsageDescription` di bawah `apple.info`; aplikasi Android mencantumkan `USE_BIOMETRIC` di bawah `android.permissions`.

## Masuk akun

`cx.AuthSession` memasukkan pengguna dengan penyedia OAuth di sesi autentikasi sistem alih-alih web view: `ASWebAuthenticationSession` di macOS, iOS, dan watchOS, Custom Tab atau peramban di Android, peramban default di Windows, Linux, dan Mac tanpa skema, serta popup di web. Di web, halaman pengalihan juga mengirim callback-nya melalui `BroadcastChannel` dengan origin yang sama, sehingga proses masuk selesai ketika `Cross-Origin-Opener-Policy` milik penyedia memutus popup dari halaman. Popup seperti itu terbaca sebagai tertutup oleh halaman, sehingga menutup popup setelah menampilkan halaman penyedia mengakhiri sesi sebagai dibatalkan hanya setelah 5 menit; berikan tombol batal pada sesi. Aplikasi memegang protokolnya: aplikasi membuat verifier PKCE dan state, membangun URL otorisasi untuk pengalihan yang diberikan kepadanya, dan memeriksa callback sebelum menukarkan kodenya. Membatalkan bukanlah gagal: `errors.Is(err, core.AuthCancelled)` mengenali pengguna yang menutup sesi, atau `cancel` yang dikembalikan yang mengakhirinya.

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

Pengalihannya adalah `com.example.app:/oauth2redirect` jika skema diatur (Windows, Linux, dan Android memerlukannya di `url_schemes` milik `nsgo.yaml` agar OS menyerahkan callback ke aplikasi yang sedang berjalan; sesi sistem macOS, iOS, dan watchOS menangkapnya tanpa deklarasi itu), dan `http://127.0.0.1:<port>/oauth2redirect` pada loopback desktop, jadi daftarkan keduanya pada penyedia, sering kali sebagai klien tersendiri. Biarkan `Scheme` kosong untuk loopback saja, atau atur ke `https` dengan `Host` untuk domain terkait aplikasi, yang ditangkap oleh iOS 17.4, macOS 14.4, dan watchOS 10.4. watchOS memerlukan skema atau domain HTTPS terkait; watchOS tidak memiliki cadangan loopback, dan batas minimum watchOS 26 yang sudah ada di NSGo tetap berlaku. Tab peramban yang ditutup tidak memberi tahu sesi loopback apa pun, jadi berikan `Timeout` atau tombol batal. `Ephemeral` meminta macOS, iOS, dan watchOS untuk tidak berbagi cookie peramban, dan meminta Custom Tab privat di Android jika peramban mendukungnya; jangan mengasumsikan isolasi cookie di Android. tvOS dan mini program untuk saat ini menjawab `core.AuthUnavailable`.

Android mengonsumsi callback yang cocok sebelum `OnOpenLinks` biasa, dan kembali tanpa callback mengakhiri sesi sebagai dibatalkan. Callback-nya harus menggunakan skema privat milik aplikasi; skema kosong, callback HTTPS, atau skema yang tidak dideklarasikan mengembalikan `core.AuthUnavailable`, begitu pula runtime Android yang dibangun sebelum adanya sesi masuk.

Sesi peramban hanya mengonsumsi tautan callback yang cocok; tautan yang tidak terkait dan yang terlambat tetap mencapai `OnOpenLinks`. Memulai sesi peramban lain untuk URI callback yang sama membatalkan sesi sebelumnya; URI yang berbeda dapat menunggu di jendela yang berbeda.

Gunakan pengalihan persis yang diberikan ke fungsi URL otorisasi. Pengalihan loopback web dan desktop mengenkode path Unicode dan me-resolve segmen titik sebelum fungsi menerimanya; `Path` loopback adalah teks terdekode, sehingga `%` literal juga di-escape.

Mini program menggunakan `cx.SignInMiniProgram(core.MiniProgramSignInOptions{}, done)` sebagai gantinya. Callback menerima `core.MiniProgramCredential` dengan `Platform`-nya (`MiniProgramWeChat`, `MiniProgramQQ`, `MiniProgramDouyin`, atau `MiniProgramAlipay`) dan `Code` berumur pendek yang tidak kosong. Kirim ke server Anda untuk penukaran kode milik host; simpan rahasia aplikasi di sana. Ini adalah `wx.login`/`qq.login`/`tt.login`, atau otorisasi dasar `auth_base` milik Alipay, tanpa meminta informasi profil. Fungsi ini tidak membuka URL atau menjalankan pembangun URL OAuth.

`cx.Env().CanSignInMiniProgram()` melaporkan ketersediaan API host. Target lain menjawab `core.MiniProgramSignInUnavailable`; kode tanpa `core.AccessMiniProgramSignIn` mendapat `AccessDenied`. Douyin bertanya secara diam-diam secara default: host yang belum masuk mengembalikan `MiniProgramSignInNotSignedIn`, dan `MiniProgramSignInOptions{Prompt: true}` mengizinkan jendela masuk akun host-nya. Menutup jendela itu mengembalikan `MiniProgramSignInCancelled`. Kode perangkat anonim tidak pernah dihitung sebagai pengguna yang sudah masuk. Pengujian mengatur `nsgotest.Environment(core.Environment{MiniProgramSignIn: true})` dan `app.MiniProgramSignIn`; `app.MiniProgramSignIns` mencatat permintaan.

Aplikasi yang web view-nya harus masuk sebagai pengguna yang sudah masuk di tempat lain, seperti di peramban mereka sendiri, menulis cookie dari sesi masuk itu dengan `cx.SetWebCookies`, termasuk yang HttpOnly, yang tidak dapat diatur oleh skrip halaman, lalu memuat halaman: done berjalan setelah penyimpanan menampungnya. Penyimpanan tersebut adalah penyimpanan persisten yang dibagikan oleh setiap web view aplikasi, sehingga cookie dengan `Expires` bertahan lebih lama daripada aplikasi; tampilan Incognito tidak melihatnya, kecuali di Android, yang menyimpan satu penyimpanan per aplikasi. HarmonyOS, web, tvOS, dan watchOS menjawab `Unavailable`.

```go
cx.SetWebCookies([]core.WebCookie{
	{Name: "SID", Value: sid, Domain: ".example.com", Expires: expires, Secure: true, HTTPOnly: true},
}, func(err error) {
	if err == nil {
		page.Set(core.WebSrc("https://www.example.com/"))
	}
})
```

Untuk menghapus satu cookie, tulis lagi dengan nama, domain, dan path yang sama serta `Expires` di masa lalu; kedaluwarsa nol membuat cookie sesi. Tunggu callback sebelum memuat halaman yang seharusnya melihat penghapusan tersebut.

Sebaliknya, `cx.WebCookies` mencantumkan cookie di penyimpanan, termasuk yang HttpOnly beserta domain, path, kedaluwarsa, dan flag-nya, yang tidak dapat dibaca oleh `document.cookie`, terlepas dari apakah halaman situs tersebut sedang ditampilkan atau tidak: `core.WebCookieFilter` memilih cookie yang akan dikirim oleh permintaan ke sebuah `URL`, atau cookie milik sebuah `Domain` beserta setiap host di bawahnya, dan filter nol memilih semuanya. Aplikasi yang memanggil situs dari Go dengan sesi masuk pengguna, atau yang menampilkan di mana pengguna sudah masuk, membacanya dengan cara ini. `cx.ClearWebsiteData` mengeluarkan pengguna dari setiap situs: fungsi ini menghapus cookie penyimpanan, penyimpanan lokal dan sesi, IndexedDB, service worker, dan cache, lalu done berjalan setelah semuanya hilang. `CookieManager` Android hanya menjawab nama dan nilai yang akan dikirim oleh sebuah URL, sehingga di sana hanya filter `URL` yang mencantumkan, dengan mengisi `Domain` dengan host-nya dan membiarkan kolom lain kosong, sedangkan filter `Domain` atau filter nol menjawab `Unavailable`; pembersihan di sana menyisakan cache HTTP. HarmonyOS, web, tvOS, dan watchOS menjawab `Unavailable` untuk keduanya.

```go
cx.WebCookies(core.WebCookieFilter{Domain: "example.com"}, func(cookies []core.WebCookie, err error) {
	signedIn.Set(err == nil && slices.ContainsFunc(cookies, func(c core.WebCookie) bool { return c.Name == "SID" }))
})
```

## Sign in with Apple

`cx.SignInWithApple` menampilkan sheet Sign in with Apple milik sistem dari tombol milik aplikasi sendiri di macOS, iOS, dan tvOS, di mana `cx.Env().CanSignInWithApple()` bernilai true. Fungsi ini menjawab sekali dengan kredensial, atau dengan galat: `core.AppleSignInCancelled` saat pengguna menutup sheet, yang bukan kegagalan, selain itu `AppleSignInFailed` atau, di platform lain, `AppleSignInUnavailable`. Apple memberikan email dan nama hanya pada saat pengguna pertama kali masuk ke aplikasi, jadi simpanlah saat itu. `Nonce` dimasukkan ke dalam permintaan sebagai SHA-256-nya dalam hex huruf kecil, yang dimuat oleh klaim `nonce` pada token identitas: server melakukan hash pada nonce yang diberikannya kepada aplikasi lalu membandingkannya. `cx.AppleCredentialState` menyatakan apakah pengguna telah mencabutnya sejak itu. Dalam pengujian headless, `app.AppleSignIn` menerima `nsgotest.AppleSignInRequest` dan menyediakan kredensial atau galat.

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

Aplikasi harus ditandatangani dengan entitlement Sign in with Apple, yang ditambahkan oleh `build` saat `nsgo.yaml` memintanya; tanpanya sheet akan gagal:

```yaml
apple:
  sign_in_with_apple: true  # com.apple.developer.applesignin, in iOS and tvOS packages and Mac App Store builds
```

Xcode mendaftarkan kapabilitas ini untuk build perangkat dari `nsgo dev`; profil provisioning di `sign.profile` atau `sign.macos_profile` harus berasal dari App ID dengan Sign in with Apple diaktifkan. macOS hanya memberikannya dengan profil, sehingga disk image atau `nsgo dev` yang dijalankan di Mac tidak dapat melakukan proses masuk, begitu pula simulator, yang build-nya tidak mengklaim entitlement pengembang apa pun.

## Pembelian dalam aplikasi

`cx.Products`, `cx.Purchase`, dan panggilan-panggilan di sampingnya menjual melalui App Store di macOS, iOS, dan tvOS, di mana `cx.Env().CanPurchase()` bernilai true, dalam build yang `nsgo.yaml`-nya meminta StoreKit:

```yaml
apple:
  purchases: true  # StoreKit's library, in macOS, iOS and tvOS packages; no entitlement is needed
```

Tampilkan harga yang diberikan toko, `DisplayPrice`, jangan pernah harga milik aplikasi sendiri: toko menetapkan harga untuk setiap storefront sendiri. Pembelian menjawab sekali, dengan transaksi atau galat: `core.PurchaseCancelled` saat pengguna menutup sheet, `core.PurchasePending` selama menunggu persetujuan, seperti pada Ask to Buy, dan selain itu `core.PurchaseFailed`, dengan pesan dari toko, atau `PurchasesUnavailable` di tempat lain. Kirim `Signed` milik transaksi, yaitu JWS dari toko, ke server aplikasi untuk diverifikasi, serahkan apa yang dibelinya, lalu selesaikan transaksinya; toko menyerahkan kembali transaksi yang belum selesai ke aplikasi pada setiap peluncuran.

`cx.ManageSubscriptions` membuka UI pengelolaan langganan Apple (sheet sistem di iOS, halaman langganan App Store di macOS dan tvOS). `cx.RequestRefund` memulai permintaan pengembalian dana untuk sebuah transaksi dan menjawab `core.RefundSuccess` atau `core.RefundCancelled`.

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

`FinishTransaction` mengembalikan `PurchaseNotFound` untuk transaksi yang sudah selesai, termasuk transaksi yang dikembalikan oleh `CurrentEntitlements`; item non-consumable yang sudah selesai tetap dimiliki.

Daftarkan `OnPurchaseUpdate` saat aplikasi dimulai: pembaruan yang datang sebelum ada handler menunggu handler pertama. `cx.CurrentEntitlements` menjawab apa yang dimiliki pengguna saat ini, untuk membukanya saat peluncuran, dan tombol Restore Purchases memanggil `cx.SyncPurchases`, yang dapat meminta pengguna untuk masuk. `AccountToken` adalah UUID milik aplikasi sendiri yang dibawa oleh transaksi dan notifikasi server App Store. macOS hanya menjual dalam build Mac App Store, dan App Clip tidak menjual apa pun; Android, watchOS, Windows, Linux, web, dan mini program untuk saat ini menjawab `PurchasesUnavailable`. Uji pembelian dengan `nsgotest`, yang `Products`, `PurchaseAnswer`, `UpdatePurchase`, dan `UnfinishedTransactions`-nya menggantikan toko. `app.PurchaseRequests` mencatat operasi toko sebagai nilai `nsgotest.PurchaseRequest`.

## Ulasan toko

`cx.RequestReview()` meminta prompt penilaian dalam aplikasi dari App Store di macOS dan iOS, atau Google Play di Android. `cx.Env().CanRequestReview()` melaporkan apakah layanan tersedia. Toko memutuskan apakah dan kapan prompt ditampilkan dan tidak melaporkan hasil apa pun. Gunakan build pengembangan untuk menguji prompt Apple. Build TestFlight menekannya.

Paket Android mandiri menyertakan SDK Play Review, activity dialognya, dan kueri visibilitas Play Store; membangunnya tidak memerlukan Android SDK atau JDK. Perangkat tanpa Play Store yang aktif melaporkan layanan sebagai tidak tersedia. Uji paket yang dirilis menggunakan [Internal App Sharing](https://developer.android.com/guide/playcore/in-app-review/test).

Saat menyematkan NSGo, tambahkan `com.google.android.play:review:2.0.2` ke host Gradle. Di manifes host, tambahkan `<package android:name="com.android.vending" />` di bawah `<queries>` agar aplikasi dapat melihat Play Store. Jika host menyusutkan kodenya, pertahankan API Play Review dan Tasks dengan aturan di bawah ini, karena NSGo memuatnya berdasarkan nama.

```proguard
-keep class com.google.android.play.core.review.ReviewManagerFactory { *; }
-keep interface com.google.android.play.core.review.ReviewManager { *; }
-keep class com.google.android.play.core.review.ReviewInfo { *; }
-keep class com.google.android.gms.tasks.Task { *; }
-keep interface com.google.android.gms.tasks.OnCompleteListener { *; }
```

Dalam pengujian, atur `CanRequestReview` di `nsgotest.Environment` dan periksa `nsgotest.App.ReviewRequests`.
