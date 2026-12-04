---
title: Dosyalar ve depolama
description: Fotoğraf ve dosya seçip kaydedin, paketlenmiş varlıkları okuyun, ayarları ve verileri saklayın, bulut üzerinden eşitleyin ve gizli bilgileri tutun.
group: Platform özellikleri
order: 67
---

## Fotoğraflar ve dosyalar

`cx.PickImages` sistemin fotoğraf seçicisini gösterir ve uygulamanın baytlarını, adını, türünü ve piksel boyutunu okuduğu `core.PickedFile` değerleriyle yanıt verir. `cx.TakePhoto` platformda kamera olan yerde kamerayı gösterir; `cx.Env().CanTakePhoto` olup olmadığını söyler. macOS, Windows ve Linux'ta tarayıcının kamera önizlemesini bir Fotoğraf Çek düğmesiyle gösterir. `cx.ScanCode` bir kamera önizlemesi açar ve okuduğu ilk kodla yanıt verir: `ScanOptions.Kinds` başkalarını istemedikçe bir QR kodu, kullanıcı kapatırsa nil. `cx.Env().CanScanCode` platformun bir tarayıcısı olup olmadığını söyler: kameralı macOS, iOS ve Android cihazlarda, kamerası olan Windows makinelerinde, Camera portalı ve GStreamer `pipewiresrc` bulunan Linux masaüstlerinde ve `getUserMedia` ile `BarcodeDetector` destekleyen tarayıcılarda. İsteği yapan pencere görünürken macOS bir sayfa, Windows ve Linux pencerenin üzerinde bir modal, web ise sayfanın üzerinde bir katman gösterir. macOS ve iOS için `apple.info` içine `NSCameraUsageDescription`, Android için `android.permissions` içine `CAMERA` koyun. Android, Windows ve Linux PDF417 dışındaki her türü okur. Kodun metnini güvenilmeyen girdi olarak ele alın.

tvOS'ta `PickImages` hiç görüntü olmadan yanıt verir ve `TakePhoto` `core.ErrNoCamera` döndürür; NSGo, Continuity Camera seçicisini sağlamaz.

Testlerde `nsgotest.App.PickImages`, `nsgotest.App.TakePhoto` ve `nsgotest.App.ScanCode`, seçimler ve çekimler için `nsgotest.ImagePick` kayıtlarını, taramalar için `nsgotest.CodeScan` kayıtlarını alır ve sistem arayüzünün yerine yanıt verir. Bu kancalar başsız (headless) olarak ve desteklenen `nsgo test -target` ana makinelerinde çalışır. `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` kamerası olmayan bir hedefe kamera verir.

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` her türden dosya seçer, `cx.PickDirectories` klasörleri bir `fs.FS` olarak seçer ve `cx.SaveFile` bir dosyayı veya baytları sistemin kaydetme iletişim kutusuyla kaydeder. Her iki seçici de bir `Title`, bir `Button` etiketi ve bir `Start` klasörü alır; `PickFilesOptions.TypesName` ise tür menüsünü adlandırır, böylece bir uygulama bunları kendi dilinde gösterebilir. Bunlar ipuçlarıdır: macOS, Windows ve Linux bunlara uyar, iOS yalnızca `Start`'a uyar, Android ve web ise hiç uymaz. `cx.PickScreenColor`, `cx.Env().CanPickScreenColor()` true olduğu yerde ekranın herhangi bir yerinden bir renk seçer: macOS, Windows, masaüstü Screenshot portalı olan Linux ve `EyeDropper` destekleyen tarayıcılar.

Kaydetme iletişim kutusunu macOS, Windows, Linux ve iOS'ta orada açmak için `core.SaveOptions.Start`'ı var olan mutlak bir klasöre ayarlayın. Boş veya kullanılamaz bir ipucuyla ya da diğer hedeflerde klasörü sistem seçer.

Yazmadan önce seçilen hedefi doğrulamak için `core.SaveOptions.Accept`'i ayarlayın. Motorun goroutine'inde çalışır. Bir hata döndürmek hedefe dokunmadan bırakır. macOS'ta, Windows'ta ve Linux'taki süreç içi GTK seçicisinde iletişim kutusu nedeni gösterir ve kullanıcının başka bir yol seçmesine izin verir. Bir retten sonra iptal etmek `saved == false` değerini, reddedilen yolu ve hatayı bildirir. Android'de ve Linux masaüstü portalında bir ret, kaydetmeyi bu sonuçla tamamlar. Android kullanıcının bir klasör seçmesine izin verir ve istenen dosya adını `name` sorgu parametresi olarak içeren bir ağaç URI'si sağlar. Belgeyi onaydan sonra oluşturur ve başarı durumunda yeni belgenin URI'sini bildirir. Denetim beş saniye içinde yanıt vermezse platform yazmayı bırakır. iOS ve HarmonyOS denetim gerektiren kaydetmeler için bir hata bildirir. Web'in hedef yolu yoktur ve olağan kaydetme akışını kullanır.

Başsız testlerde `App.PickFiles`, `App.PickDirectories` ve `App.SaveFile`; `nsgotest.FilePick`, `nsgotest.DirectoryPick` ve `nsgotest.FileSave` kayıtlarını alır. Aynı kayıtlar `app.FilePicks`, `app.DirectoryPicks` ve `app.Saves` içindedir.

### Paketlenmiş varlıklar

Dosyaları uygulamanın `resources/` dizinine koyun ve Go'dan okumak için `cx.ReadAsset("asset:maps/level.bin", done)` kullanın. Geri çağırma, okumadan sonra motorun goroutine'inde `([]byte, error)` alır ve sahibi ortadan kalkarsa veya yeniden çalışırsa atılır. Eksik dosyaları tanımlamak için `errors.Is(err, core.ErrAssetNotFound)` kullanın. Okuma dosyanın tamamını belleğe yükler.

## Depolama

`cx.Storage()` uygulamanın cihazda tutulan ve uygulamanın her grafiği tarafından paylaşılan anahtar-değer depolamasıdır. Okumalar eşzamanlıdır ve bir hesaplama içinde yapılan okumalar onu değişikliklere abone eder; `SetItem` kota aşıldığında (`core.StorageQuota`, varsayılan olarak 5 MiB) bir `core.StorageFullError` döndürür. Bu, kullanıcının herhangi bir programının okuyabileceği düz bir dosyadır; bu nedenle belirteçleri ve parolaları bunun yerine [gizli bilgiler](#gizli-bilgiler) içinde tutun.

`cx.Store()`, `core.RootOptions.Storage` ile başka bir kök oluşturan bir ana makine için (örneğin kendi goroutine'inde bir eklenti çalıştıran bir ana makine) temeldeki depoyu döndürür: o zaman her iki kök de uygulamanın girdilerini ve cihazda tutulanları paylaşır. Bu, `cx.ProvideStorage`'ın uygulamanın yazmadığı koda verdiği bölüm değil, deponun tamamıdır.

Kendi kalıcılığını sağlayan bir ana makine `core.NewStore(backend)`'i bir `core.StorageBackend` ile çağırır: `Load() (map[string]string, error)` bir kez yükler ve `Write(core.StorageChange)` değişiklikleri sırayla alır. `change.Op` üzerinde dallanın (`core.StorageSet`, `core.StorageRemove`, `core.StorageClear`) ve `change.Key` ile `change.Value`'yu kullanın. Yalnızca bellekte tutulan depolama için `nil` verin.

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` anahtarları listeler, `RemoveItem` birini siler ve `Clear` depolamayı boşaltır. `cx.DataDir()` ve `cx.CacheDir()`, anahtar-değer depolamasının yetmediği dosyalar için uygulamanın klasörlerini verir; `cx.LogsDir()` platformun günlük dosyaları dizinini verir ve bir `Scope.ProvideStorage` bir alt ağaca kendine ait bir bölüm verir.

Bir iOS App Clip ve tam uygulaması, `app_clip` ve açık bir `apple.app_group` yapılandırıldığında bu veri ve depolama konumlarını paylaşır; önbellekleri ayrı kalır. Grubu etkinleştirmek mevcut sandbox verilerini taşımaz. Yapılandırma ve imzalama [App Clip depolaması](building/integration.md#app-clips) bölümünde anlatılır.

HarmonyOS'ta `os.ReadFile`, `os.WriteFile` ve `os.Rename` gibi Go dosya işlemleri bu dizinler ve `os.TempDir()` altında çalışır. Göreli yollar files dizininde başlar. Tavsiye niteliğindeki dosya kilitleri ve sembolik bağlantılar kullanılamaz.

### Kullanıcının klasörleri

`desktop.UserDir(cx, desktop.DownloadsDir)` kullanıcının klasörlerinden birinin yolunu döndürür: `DocumentsDir`, `DownloadsDir`, `DesktopDir`, `PicturesDir`, `MusicDir` veya `VideosDir`. Her seferinde sisteme sorar, böylece kullanıcının taşıdığı bir klasör izlenir: macOS'ta ev dizinindeki klasörler (videolar için `Movies`), Windows'ta OneDrive'ınkiler dahil bilinen klasörler ve Linux'ta XDG kullanıcı dizinleri. Klasör henüz var olmayabilir. Telefonlarda, web'de ve HarmonyOS'ta bir uygulamanın yol üzerinden ulaştığı böyle klasörler yoktur; `user-dirs.dirs` dosyasının dışarıda bıraktığı bir klasör için Linux'ta da yoktur: `UserDir` `core.ErrUserDirUnavailable` döndürür ve uygulama bunun yerine kullanıcıya `cx.PickDirectories` veya `cx.SaveFile` ile sorar.

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

Testler kullanıcının klasörlerini asla almaz: her biri testin geçici dizini içinde boş bir dizindir ve `nsgotest.UserDirs(map[core.StandardDir]string{…})` bunları sabitler; dışarıda bırakılan bir klasör kullanılamaz.

### Çökme raporları

Yerel sürüm derlemeleri Go çökme izlerini `cx.LogsDir()/crashes` altında tutar. Apple yakalanmamış Objective-C istisnalarını, Android yakalanmamış Java istisnalarını, Windows ise en üst düzey filtresine ulaşan SEH istisnalarını kaydeder. Bekleyen raporları bir sonraki açılışta `cx.CrashReports()` ile listeleyin. Her rapor, onu üreten sürümü, derlemeyi ve platformu tanımlar. Tanılama metnini okumak için `Open()`'ı çağırın, okuyucuyu kapatın, ardından uygulama raporu işlediğinde silmek için `Acknowledge()`'ı çağırın. Bu dosya işlemlerini bir goroutine'de çalıştırın.

## Disk alanı

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })`, `cx.DataDir()`'i içeren birimi eşzamansız olarak sorgular ve motor goroutine'inde geri çağırır. `Total` sistemin bildirdiği kapasitedir, `Available` uygulamanın kullanıcının istediği bir işlem için kullanabileceği alandır ve `Opportunistic` önbellekler ve önceden getirme için kullanabileceği alandır. Üçü de bayt cinsindendir. `Available`, sistemin bu rakamı bildirdiği yerde talep üzerine geri kazandığı alanı içerir. Tek bir boş alan rakamı olan platformlar onu her iki alanda döndürür. Web'de `Total` tarayıcının kaynak (origin) için tahmini depolama kotası, `Available` ise kullanılmayan kısmıdır. Hizmet kullanılamadığında `core.ErrDiskSpaceUnavailable` döndürür.

Apple derlemeleri, `nsgo.yaml` içindeki `apple.privacy.accessed_apis`'in `NSPrivacyAccessedAPICategoryDiskSpace`'i bildirmesini gerektirir. Yazmadan önce alanı denetlemek veya alan azaldığında kullanıcının gözlemleyebileceği bir değişiklikle dosyaları boşaltmak için `E174.1` bildirin. Kullanıcıya kullanılabilir alanı göstermek için `85F4.1` bildirin. Uygulama, okumaları kullanma ve paylaşma konusunda Apple'ın kısıtlamalarına uymalıdır. Kategori olmadan yapılan bir derleme `core.ErrNotDeclared` döndürür. [Apple'ın onaylı nedenleri](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

Bir testin yanıtını `nsgotest.DiskSpace(space, err)` ile ayarlayın.

## Bulut depolama

`cloud` paketi küçük anahtar-değer girdilerini (`cloud.Get`, `cloud.Set`, `cloud.Delete`, `cloud.Keys`) ve daha büyük dosyaları veya kayıt anlık görüntülerini (`cloud.ReadFile`, `cloud.WriteFile`, `cloud.DeleteFile`, `cloud.ListFiles`) cihazlar arasında eşitler: macOS ve iOS'ta iCloud Key-Value Store ve ubiquity belge kapsayıcıları, Android'de Google Play Games Saved Games.

Her işlem geri çağırmasını motor goroutine'inde iletir ve `cx` atılmışsa onu atlar. `cx.Env().CanUseCloudStorage()` bulut depolamanın kullanılabilir olup olmadığını bildirir; kullanıcı oturumu kapattığında, yetkiler (entitlements) bulunmadığında veya platformun yerel bir bulut arka ucu olmadığında (Windows, Linux ve web) her çağrı `cloud.ErrUnavailable` döndürür ve yazmaları hiçbir zaman sessizce düşürmez.

```go
if cx.Env().CanUseCloudStorage() {
	cloud.WriteFile(cx, "saves/slot1.sav", saveBytes, func(err error) {
		if err != nil {
			status.Set(err.Error())
		}
	})
}

cloud.WatchChanges(cx, func(ev cloud.ChangeEvent) {
	reload(ev.Keys, ev.Files)
})

cloud.OnConflict(cx, func(c cloud.Conflict) {
	_ = c.Resolve(mergeSaves(c.Local, c.Remote))
})
```

`cloud.WatchChanges` ve `cloud.OnConflict` dışarıdan gelen çok cihazlı değişiklikleri ve sürüm çakışmalarını motor goroutine'inde iletir ve `cx` atıldığında kendilerini otomatik olarak temizler. Çakışan bir dosyayı okumak bir `*cloud.ConflictError` döndürür (`errors.Is(err, cloud.ErrConflict)` ile eşleşir).

`nsgo build` içinde Apple iCloud yetkilerini etkinleştirmek için `nsgo.yaml`'a bir `cloud:` (veya `icloud:`) bölümü ekleyin:

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

İmzalama profili, istediğiniz iCloud yeteneklerini vermelidir. macOS'ta yalnızca Mac App Store derlemeleri (`sign.macos_profile`) iCloud taşır, çünkü macOS bunu yalnızca bir provisioning profiliyle verir; bir Developer ID derlemesi onu bir uyarıyla dışarıda bırakır. Android'de bulut depolama, uygulamada Play Games Services v2 SDK'sını ve oturum açmış bir oyuncuyu gerektirir.

Steam gibi masaüstü mağazalarında Steam Auto-Cloud, hiç ek kod gerektirmeden `cx.DataDir()`'i doğrudan eşitler: yerel kayıt dosyalarını oraya yazmaya devam edin ve dizini Steam'in eşitlemesine izin verin.

Testlerde `nsgotest` her uygulamaya yalıtılmış, bellek içi bir bulut deposu verir: kullanılabilirliği `nsgotest.CloudAvailable` veya `app.SetCloudAvailable` ile açıp kapatın, dışarıdan gelen çok cihazlı güncellemeleri `app.SimulateCloudChange` ile taklit edin ve çakışma çözümünü `app.SimulateCloudConflict` ile test edin.

## Gizli bilgiler

`cx.Secrets()` yenileme belirteçleri, API anahtarları ve parolalar için uygulamanın güvenli deposudur: platformun koruduğu bir dizeyi hesaba göre `Get`, `Set` ve `Delete` ile okuyun, yazın ve silin. Eksik bir hesap `("", false, nil)` olarak okunur; web'de olduğu gibi platformun güvenli bir deposu olmadığı yerde her çağrı `core.ErrSecretsUnavailable` döndürür; NSGo hiçbir zaman düz depolamaya geri dönmez. Sistem, kullanıcıya soran bir anahtar zincirinin yaptığı gibi bir çağrıyı bekletebilir; bu nedenle bunları motorun goroutine'i dışında çağırın ve sonucu `cx.Post` ile geri verin.

```go
secrets := cx.Secrets()
go func() {
	token, ok, err := secrets.Get("refresh-token")
	cx.Post(func() {
		if err == nil && ok {
			login(token)
		}
	})
}()
```

| Platform | Gizli bilginin tutulduğu yer |
| --- | --- |
| macOS | Oturum açma anahtar zincirinin genel bir parolası: `kSecAttrService` hizmet, `kSecAttrAccount` hesaptır |
| iOS, tvOS, watchOS | Anahtar zincirinin genel bir parolası, aynı şekilde |
| Windows | Hedefi `service/account` olan, en fazla 2560 baytlık bir Credential Manager genel kimlik bilgisi |
| Linux | `service` ve `account` özniteliklerine sahip bir Secret Service (GNOME Keyring, KWallet) öğesi; oturumun hiçbirini çalıştırmadığı yerde kullanılamaz |
| Android | Android Keystore'un bir AES anahtarıyla şifrelenmiş olarak, uygulamanın özel dosyalarında, yedeklerin dışında; okumalar ayrıca `expo-secure-store`'un kendi `SecureStore` `SharedPreferences`'ı içine şifrelediği değerlere de geri döner |
| WeChat mini programları | Platform tarafından şifrelenmiş depolama (`encrypt: true` ile `wx.setStorage` / `wx.getStorage`, temel kitaplık 2.21.3+); daha eski temel kitaplıklarda kullanılamaz |
| Web, diğer mini programlar | Kullanılamaz (`core.ErrSecretsUnavailable`): tarayıcıların işletim sistemi tarafından korunan bir istemci gizli bilgi deposu yoktur (web oturumlarını sunucunun ayarladığı `HttpOnly` çerezlerinde tutun) ve QQ, Alipay ile Douyin mini programlarında şifrelenmiş depolama yoktur |

Hizmet varsayılan olarak uygulamanın kimliğidir (`core.App().ID`). Başka bir çatıdan taşınan bir uygulama, o çatının yazdığı öğeleri adlandırarak kullanıcılarının oturumunu açık tutar: `Service` ve Apple platformlarında `AccessGroup` ile `Accessible`. Android'de `expo-secure-store`'un `SharedPreferences` içine şifrelediği değerleri okumak için `Service`'i onun `keychainService` değerine (varsayılan olarak `"key_v1"`) ayarlayın; yazmak veya silmek taşınan girdiyi temizler. iOS'ta `core.SecretAfterFirstUnlock`, telefon kilitliyken arka plan işinin bir öğeyi okumasına izin verir ve bir `ThisDeviceOnly` erişilebilirliği onu yedeklerin dışında tutar. macOS'ta bir `AccessGroup`, öğeleri veri koruma anahtar zincirine taşır; bu, `keychain-access-groups` yetkisi grubu listeleyen bir ekip tarafından imzalanmış bir derleme gerektirir ve hem Mac App Store hem de Developer ID derlemeleri için `nsgo.yaml` içinde `macos.entitlements` altında yapılandırılır.

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` bir uygulamanın gizli bilgilerini bellekte, `App.Secrets` içinde tutar ve `nsgotest.Secrets` bir testi bazı gizli bilgilerle başlatır; böylece bir test hiçbir zaman makinenin anahtar zincirine dokunmaz.
