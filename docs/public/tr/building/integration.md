---
title: Sistem entegrasyonu
description: Oturum açılışında başlatma, belge ve bağlantı açma, paylaşım alma, QuickLook önizlemeleri ve App Clip’ler.
group: Derleme ve yayınlama
order: 32
---

## Oturum açılışında başlatma

`desktop.SetLaunchAtLogin(cx, on)` uygulamayı platformun oturum açma mekanizmasına kaydeder ve `desktop.LaunchAtLogin(cx, done)` bunu okur. Geçerli araç tarafından derlenen bir MSIX otomatik olarak devre dışı bir başlangıç görevi içerir; etkinleştirmek kullanıcının Başlangıç uygulamaları anahtarına ve yönetici ilkesine uyar. Sıradan Windows ve Linux kurulumları Run değerini ve XDG otomatik başlatma girdisini korur. macOS paketlenmiş uygulamanın yerel oturum açma hizmetini kullanır.

Flatpak, konak yapılandırma dosyalarına erişim vermeden onay isteyebilen Arka Plan portalını ister. Sonraki bir okuma yerel yanıtı bekler. Portalın salt okunur başlangıç sorgusu yoktur: Flatpak okumaları yalnızca bu çalıştırmadaki son onaylı yanıtı (öncesinde false) döndürür ve uygulama dışındaki bir değişikliği algılayamaz veya bir sonraki çalıştırmada ayarı kurtaramaz.

Harici olarak paketlenmiş bir Snap, uygulaması üzerinde otomatik başlatma dosya adını bildirir:

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo bu dosya adını `$SNAP_USER_DATA/.config/autostart` altına yazar ve snapd bunu uygulamanın sarmalayıcısı aracılığıyla başlatır. `desktop.LaunchedAtLogin(cx)` uygulama derlenmeden önce (bir MSIX StartupTask etkinleştirmesi dahil) bir oturum açma başlatmasını ayırt eder.

## Dosya türleri

`file_types` uygulamanın açtığı belgeleri kaydeder: macOS'ta Finder, Dock ve Birlikte Aç'tan; Windows'ta Windows yükleyicisi veya MSIX aracılığıyla Gezgin'in Birlikte Aç menüsünden; Linux'ta Debian, Arch, AppImage ve Flatpak paketlerinin masaüstü girdisi üzerinden ve iOS'ta Şununla Aç üzerinden:

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

Windows yükleyicisi, kullanıcının varsayılanını değiştirmeden uygulamayı Birlikte Aç'a ekler ve yükseltme ile kaldırma sırasında kayıtlarını siler. Linux yaygın uzantıların MIME türlerini sabit bir tablodan adlandırır ve uygulamanın kendi türünün bilinmeyen bir uzantısına paylaşılan bir MIME-info tanımıyla `application/x-<type id>` verir. `mime` bunun yerine mevcut türleri adlandırır; uzantısı tabloda bulunmayan içe aktarılmış bir tür buna ihtiyaç duyar. Bir AppImage çalıştırmak hiçbir şey kaydetmez: girdisini ve tanımlarını bir masaüstü bütünleştirme aracı kurar.

Uygulama, çalışırken daha sonraki bir Windows veya Linux başlatması ve iOS sahne belge açılışları dahil olmak üzere dosyaları `desktop.OnOpenFiles` ile dinler. Uygulamayı başlatan dosyalar ilk işleyiciyi bekler:

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

iOS'ta normal belgeler özgün adlarıyla uygulamanın sahip olduğu geçici dosyalara aktarılır. Dosya sağlayıcı okumaları UI iş parçacığı dışında koordine edilir ve güvenlik kapsamları işleyici çalışmadan önce sona erer. Saklamak için içe aktarılan dosyayı `cx.DataDir()` içine taşıyın; düzenlemeler kopyayı etkiler. iOS uygulamanın belge simgesini kullanır; `icon` macOS'ta uygulanır. App Clips ve tvOS paketleri hiçbir belge türü kaydetmez. Dosya açılışları `OnOpenLinks`'ten ayrı kalır.

`desktop.AddRecentFile(cx, path)` kullanıcının açtığı bir belgeyi kaydeder: macOS'ta Dock menüsünde ve File › Open Recent içinde, Windows'ta Atlama Listesi'nin (Jump List) Son Kullanılanlar kategorisinde ve Linux'ta masaüstünün son kullanılan dosyalarında. Bir seçim aynı işleyiciye ulaşır. `desktop.ClearRecentFiles`, Linux'ta paylaşılan dosyaların diğer uygulamalardaki geçmişini koruyarak uygulamanın kayıtlarını unutur; Linux ayrıca GTK'nın geçmiş ayarına da uyar.

`desktop.SetDockMenu(cx, items)` uygulamanın simgesine eylemler ekler: macOS'un Dock menüsü, Windows'un Atlama Listesi görevleri ve hızlı listelerin desteklendiği Linux Ubuntu dock, Plasma ve Dash to Dock üzerindeki hızlı liste. Linux, uygulamanın `id` değeriyle eşleşen kurulu bir masaüstü girdisi gerektirir ve alt menüleri, ayırıcıları, işaretli ve devre dışı öğeleri korur. Menü onu ayarlayan kapsama aittir ve uygulamanın pencereleri genelindeki son ayarlayıcı onun yerini alır.

## Bağlantılar

`url_schemes` uygulamaya bir tarayıcıdan, başka bir uygulamadan, `open`, `start` veya `xdg-open`'dan açan `myapp://settings` gibi kendi bağlantılarını verir. macOS, iOS ve Android uygulamaları bunları kaydeder; aynı şekilde Windows yükleyicisi ve MSIX paketi ile Debian, Arch, AppImage ve Flatpak paketlerinin taşıdığı Linux masaüstü girdisi de kaydeder. Kaldırmak bunları siler.

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

Uygulama bunları çalışırken de dahil olmak üzere `desktop.OnOpenLinks` ile dinler: Windows ve Linux'ta ikinci bir başlatma bağlantısını çalışan uygulamaya teslim eder ve çıkar. Uygulamayı başlatan bir bağlantı ilk işleyiciyi bekler. Böyle bir bağlantıyı herkes yazabilir ve Windows ile Linux'ta işleyici uygulamanın başlatıldığı her URL'yi duyar; bu nedenle bir bağlantı herhangi bir şeyi değiştirmeden önce şemayı denetleyin ve kullanıcıya sorun:

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

iOS ve Android'de `mobile.OnOpenLinks` başlatma sırasında ve uygulama çalışırken bağlantıları dinler. iOS simülatöründe `xcrun simctl openurl booted myapp://settings` veya Android'de `adb shell am start -a android.intent.action.VIEW -d myapp://settings` ile bir bağlantı açın. `app.OpenLinks("myapp://settings")` bir testte bir bağlantı iletir.

iOS evrensel bağlantıları için `app_links: [links.example.com]` ile açık HTTPS ana bilgisayarlarını bildirin. Her ana bilgisayar şema, yol, bağlantı noktası, IP adresi veya joker karakter içermeyen bir DNS adıdır; adlar küçük harfe çevrilir ve yinelemeler reddedilir. Araç, Xcode tarafından yönetilen imzalama dahil olmak üzere tam uygulamanın Associated Domains yetkisine `applinks:<host>` yazar; bir IPA profili buna yetki vermelidir. App Clips, `app_clip.domains` içindeki ayrı `appclips:` taleplerini korur.

Her ana bilgisayar `https://<host>/.well-known/apple-app-site-association` adresinde tam uygulamayı adlandıran bir `apple-app-site-association` dosyası sunmalıdır; paket meta verileri tek başına evrensel bir bağlantıya yetki veremez. [Apple'ın ilişkilendirme gereksinimleri](https://developer.apple.com/documentation/xcode/supporting-associated-domains) sunucu kurulumunu açıklar. Geçici (ad hoc) simülatör imzaları kısıtlı geliştirici yetkilerini dışarıda bırakır; bu nedenle bir temsilci testi sunucu ilişkilendirmesini kanıtlamaz.

iOS'ta `mobile.OpenedURL(cx)`, kök bağlanmadan önceki ilk değer dahil olmak üzere en son App Clip çağrısını, evrensel bağlantıyı veya özel şema URL'sini izler. Özel şema teslimatı yine `mobile.OnOpenLinks`'e ulaşır; bu işleyici çalıştığında çağrı değeri günceldir. Dosya açılışları `OnOpenFiles` içinde kalır ve çağrı URL'sinin yerini almaz. Android/Web çağrı desteği ayrı olarak #1475 numaralı konuda izlenmektedir.

## Android App Links

`app_links` bağlantıları tam Android uygulamasını açan açık HTTPS ana bilgisayarlarını adlandırır:

```yaml
app_links: [example.com, shop.example.com]
```

APK ve App Bundle her ana bilgisayar için `autoVerify` ile göz atılabilir bir `ACTION_VIEW` filtresi bildirir. Şema, yol, bağlantı noktası, joker karakter veya IP adresi olmadan DNS ana bilgisayarları kullanın. Uygulamanın paket kimliği ve imzalama sertifikası parmak izi ile `https://<host>/.well-known/assetlinks.json` sunun; Android bağlantıları uygulamaya yönlendirmeden önce bu ilişkilendirmeyi doğrular. Araç ilişkilendirme dosyalarını yayınlamaz; [Android'in doğrulama kılavuzu](https://developer.android.com/training/app-links/verify-applinks) bunların kurulumunu açıklar. Gömülü bir Android konağı kendi intent filtrelerini bildirir ve kabul edilen bağlantıları `NsgoView`'ına iletir.

`mobile.OpenedURL(cx)` ilk kök işlemeden önce kabul edilen çağrıyı okur ve başka bir bağlantı çalışan uygulamayı açtığında değişir. `mobile.OnOpenLinks` kabul edilen her bağlantıyı dinlemeyi sürdürür. Tam sayfa bir web uygulaması tarayıcı geçmişi ve hash değişiklikleri dahil olmak üzere geçerli sayfa adresini `mobile.OpenedURL` üzerinden okur; başka bir sayfanın içine bağlanan bir uygulama kapsayan sayfa adresini okumaz. Uygulama kendi adresini de yazdığında [`cx.AppURL`](../addresses.md) kullanın.

## Android'de gelen paylaşımlar

Uygulamanın Android paylaşım sayfasından işleyeceği MIME türlerini seçin:

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

APK ve App Bundle derlemeleri bu türleri hem tekli hem de çoklu öğeler için kaydeder. Her paylaşımı almak için [`mobile.OnShared`](../services.md#bağlantıları-ve-dosyaları-açma) kaydedin.

Yol tabanlı adreslere sahip bir web uygulaması için `web.base` ayarını dağıtım dizinine (`/` veya `/my-app/`) yapın ve üretim sunucunuzu uygulama rotaları için `index.html` sunacak şekilde yapılandırın. Geliştirme sunucusu HTML gezinme istekleri için bu geri dönüşü zaten sağlar. Derin bir bağlantı yeniden yüklendiğinde varlıklar bu sabit HTML tabanına göreli kalır. Bkz. [Uygulama adresleri](../addresses.md).

## iOS'ta gelen paylaşımlar

Paylaşım uzantısının kabul ettiği Tekdüzen Tür Tanımlayıcılarını (UTI), URL ve metin türleri daha geniş dosya türlerinden önce gelecek şekilde bildirin:

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` ve `dev` uygulamayla birlikte bir Go paylaşım uzantısı (`<id>.share`) paketler. Xcode bunu imzalar ve cihaz çalıştırmaları için Uygulama Grubunu kaydeder. Bir IPA için `<id>` ve `<id>.share` için aynı Uygulama Grubunu etkinleştirin; `sign.profile` ve `sign.share_profile` bunu vermelidir. App Clips, tvOS ve watchOS'ta paylaşım uzantısı yoktur.

Uzantı 128 öğeye ve 512 MiB dosyaya kadar Uygulama Grubuna kopyalar, ardından paylaşım sayfasını tamamlar. `mobile.OnShared` bu toplu işleri uygulama etkinken veya kullanıcı uygulamayı bir sonraki açışında alır; bunlar teslimattan önce uzantının ve uygulamanın çıkması durumunda bile korunur. iOS bir Paylaşım uzantısının kapsayan uygulamasını ön plana getirmesi veya başlatması için desteklenen hiçbir API sağlamaz. Bu aktarım bu nedenle uygulamayı otomatik olarak açmaz.

## App Clips

Bir App Clip, bir iOS uygulamasının uygulamayı yüklemeden bir bağlantıdan, bir koddan veya bir NFC etiketinden çalışan küçük bir parçasıdır. `app_clip`, yalnızca gösterdiğini bağlaması için kendi main paketinden iOS paketinin içine bir App Clip derler:

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

Klip kendisini açan bağlantıyı başka bir bağlantı onu yeniden açtıkça değişen `mobile.OpenedURL` ile okur ve `mobile.IsAppClip` kodun bir klip olarak çalışıp çalışmadığını söyler. Sistem yalnızca bağlantılar açtığında iOS 17'den itibaren 100 MB veya diğer durumlarda 15 MB'a kadar bir klip indirir ve `build` daha büyüğünü reddeder; `ui` bağlayan bir klip yaklaşık 11 MB tutar. `dev -target ios_simulator -clip https://example.com/order?table=12` klibi o bağlantıdan açılmış olarak simülatörde tek başına çalıştırır; `-target ios` bunu bir iPhone üzerinde çalıştırır ve bağlantının QR kodunu yazdırır: bağlantıyı Settings > Developer > Local Experiences altına ekleyin, ardından kamerayla tarayın. Geliştirme sembolleri klibi QR boyut sınırının üzerine çıkarırsa `-release` kullanın. Apple App Clip'leri kişisel ekipler için değil, yalnızca Apple Developer Program ekipleri için imzalar.

`dev -target ios` ve `build -run -target ios` ayrıca klibi tam uygulamanın içinde tutar: Xcode bunu ayrı bir hedef olarak imzalar ve uygulamayı imzalamadan önce içine gömer. Otomatik imzalama, Xcode'da hem uygulama hem de klip için sağlama içeren kimliği doğrulanmış ücretli ekip hesabı gerektirir. App Store için `<id>` adına App Clips'i etkinleştirin, klibi `sign.clip_profile` ile imzalayın ve alanların `apple-app-site-association` dosyasını sunun. Deponun `examples/appclip` örneği klibi masada sipariş veren bir kafedir.

Tam uygulamaya bir sipariş veya başka bir yerel veri aktarmak için `app_clip` yanında açık bir grup ayarlayın:

```yaml
apple:
  app_group: group.dev.example.hello
```

Klip ve tam uygulama bu durumda grubun kapsayıcısında `cx.DataDir()` ve `cx.Storage()` verilerini paylaşır. Tam uygulama başladığında veri dizini altındaki dosyalar ve klibin yazdığı anahtar-değer girdileri kullanılabilir olur; `cx.LogsDir()` bu dizini izlerken her paket kendi önbelleğini korur. Xcode imzalaması her iki hedef için de grubu talep eder; profil kullanırken aynı grubu her iki App ID için de etkinleştirin ve `sign.profile` ile `sign.clip_profile` içinde verin. Eksik bir izin imzalamayı reddeder ve erişilemeyen bir grup başlatmayı durdurur. Bir konağın açık veri dizini yine de öncelik kazanır.

`apple.app_group` olmadan her paket kendi korumalı alan depolamasını korur. Ayarı etkinleştirmek daha önce bu korumalı alanlarda depolanmış verileri taşımaz ve yalnızca araç takımı içeren uygulamalar mevcut depolama konumlarını korur. Paylaşılan gizli bilgileri düz depolama yerine anahtar zincirinde (keychain) tutun. Kafe örneği klibinin siparişini kalıcı hale getirir ve bunu tam uygulamada görüntüler.

Klip içinde açık bir kullanıcı eyleminden, StoreKit'ten karşılık gelen tam uygulamasını önermesini istemek için `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` çağırın. `AppClipOverlayBottomRaised` bir alt çubuk için yer bırakır. Döndürülen işlev bu isteği kapatır; kapsam temizliği de bunu kapatır ve daha eski bir istek daha yeni bir isteği kapatamaz. Yerel bir iOS App Clip dışındaki çağrılar hiçbir şey yapmaz. App Store öneriyi yükleyip görüntüleyebileceğine kendisi karar verir; bu nedenle çağrı ne görüntülenen bir teklif ne de bir kurulum bildirir. Tam uygulamayı kurmadan klibin görevini kullanılabilir tutun. [Apple'ın yer paylaşımı kılavuzu](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## Araç takımları ve Canlı Etkinlikler

`build` ve `dev` uygulamanın araç takımlarını ve Canlı Etkinliklerini (Live Activities) çizen uzantıyı ayrı bir adım olmadan Xcode'un Swift derleyicisiyle macOS ve iOS paketlerinin içine derler. iOS'ta uygulama ve araç takımları bir uygulama grubunu paylaşır: bir iPhone üzerinde `-run` Xcode'un her ikisini de imzalamasını ve grubu kaydetmesini sağlar; bir IPA için hem `<id>` hem de `<id>.widgets` için etkinleştirin ve uzantıyı `sign.widgets_profile` ile imzalayın. Android bağımsız APK'ları ve AAB'leri `widgets` içinden App Widget sağlayıcılarını ve kaynaklarını içerir; önceden derlenmiş Java çalışma zamanı, uygulama derlemelerinin hiçbir SDK veya Java derleyicisine ihtiyaç duymadan zaman çizelgelerini çizer. Android 16, Canlı Etkinlikleri hiçbir uzantı gerektirmeyen Live Updates olarak gösterir. [Araç takımları](../widgets.md) ve [Canlı Etkinlikler](../live-activities.md) bunların yapılandırmasını ve API'sini kapsar.
