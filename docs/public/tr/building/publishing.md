---
title: Yayınlama ve güncellemeler
description: GitHub ve itch.io’da yayınlayın, uygulamaların sürüm kanalları ve aşamalı dağıtımlarla kendini güncellemesini sağlayın.
group: Derleme ve yayınlama
order: 36
---

## GitHub'da yayınlama

Derlemede bir macOS, Windows veya Linux hedefi bulunduğunda `dist/releases` ayrıca `install.sh` ve `install.ps1` betiklerini de içerir; bunlar uygulamayı `release.github`'ın adlandırdığı GitHub deposunun (yoksa uygulamanın Git `origin` uzak deposunun) sürümlerinden yükler; ikisi de yoksa `build` hiçbirini yazmaz ve bunu bildirir. `miniprogram/` olmadan en üst düzeydeki dosyalarını `v<version>` etiketli sürüme yükleyin (`release.tag_prefix`, `v`'nin yerini alır; betikler o önekteki ayrılmış URL karakterlerini kodlar):

```sh
gh release create v1.2.0 dist/releases/*.*
```

Kullanıcılar ardından uygulamayı derlemenin yazdırdığı tek bir satırla kurar veya günceller:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

macOS'ta betik uygulamayı disk görüntüsünden `/Applications` içine (oraya yazamıyorsa `~/Applications` içine) kopyalar; Linux'ta `sudo` aracılığıyla Arch paketini `pacman` ile, değilse Debian paketini `apt-get` veya `dpkg` ile kurar; Windows'ta yükleyiciyi sessizce çalıştırır ve bu da uygulamanın zaten bulunduğu yere kurulum yapar. Her biri önce dosyayı sağlama toplamına göre denetler. Büyük harflerle uygulamanın adı olan `<NAME>_VERSION` (örneğin `HELLO_VERSION=1.1.0`) başka bir sürümü kurar ve `<NAME>_DOWNLOAD_URL` bir yansıdan (mirror) indirir.

## itch.io'da yayınlama

`nsgo.yaml` içinde `itch.project` alanını itch.io oyununuzun `owner/game` kısa adına (slug) ayarlayın. Kanal adlarını geçersiz kılmak için `itch.channels` alanını derleme hedefine göre ayarlayın. Varsayılanlar web için `html5`, macOS için `osx-<arch>`, Windows için `windows-<arch>` ve Linux için `linux-<arch>` şeklindedir.

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

CI'da `BUTLER_API_KEY` gizli değişken olarak ayarlanmışken hedefleri derleyin ve yükleyin.

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

Geçersiz kılarsanız her iki komutta da aynı `-output` ve `-version` değerlerini kullanın. Yükleme her hedefin paket dizinini alır ve itch.io sürümünü derlemenin sürümüne ayarlar. NSGo `PATH` üzerindeki `butler`'ı kullanır veya itch.io'dan sabitlenmiş bir kopyasını indirir. İlk web yüklemesinden sonra itch.io oyun türünü HTML olarak ayarlayın ve yüklemeyi tarayıcıda oynanabilir olarak işaretleyin. [Butler belgeleri](https://itch.io/docs/butler/pushing.html)

## Güncellemeler

`updates` uygulamanın kendisini platformunun ve kullanıcıların onu aldığı kanalın yaptığı şekilde güncel tutmasını sağlar:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` bir anahtar çifti yazdırır ve hiçbir dosya yazmaz: açık anahtarı `updates.key` içine koyup işleyin (commit), gizli olanı ise deponun dışında, bir parola yöneticisinde ve sürümlerin derlendiği yerde (örneğin bir GitHub Actions gizli değişkeninde) `NSGO_UPDATES_KEY` içinde tutun. Her doğrudan derleme yükleyicileri gizli anahtarla imzalar ve yanlarına uygulamanın `feed` altında okuduğu [Sparkle](https://sparkle-project.org) biçiminde bir akış olan `appcast-<target>.xml` yazar: appcast'leri yükleyicilerle birlikte yükleyin. Gizli anahtar olmadan `build` macOS veya Windows appcast'i yazmaz (çünkü bunlar yalnızca imzalı yükleyicileri kurar) ve imzasız bir appcast okuyan Linux ve Android uygulamaları paketini kurmak yerine sürümün sayfasını açar.

`-release-notes notes.md` sürümün notlarından (örneğin değişiklik günlüğü bölümünden) oluşan bir Markdown dosyasını, dosyanın kendi ham HTML'i olmadan HTML olarak işlenmiş biçimde her appcast'in içine koyar. Sparkle ve WinSparkle bunu güncelleme iletişim kutularında gösterir; Linux ve Android'deki istem ise bunu 1.500 karaktere kadar sürümün altında metin olarak gösterir; uygulamalar bunu `core.UpdateCheck.Notes` olarak okur.

| Hedef | Doğrudan bir derlemenin güncellenme biçimi |
| --- | --- |
| macOS | `build`'in uygulamaya koyduğu Sparkle günlük olarak denetler, yeni sürümü sunar, disk görüntüsünü indirir, imzasını denetler, kurar ve uygulamayı yeniden başlatır; varsayılan uygulama menüsünde *Check for Updates…* bulunur ve kendi menüsünü ayarlayan bir uygulama bunu `updater.Check` ile ekler |
| Windows | Yürütülebilir dosyanın yanındaki WinSparkle, WinSparkle'da mevcut olduğunda uygulamanın başlarken gösterdiği dilde aynı şeyi yapar ve yeni sürümü başlatan yükleyiciyi sessizce çalıştırır |
| Linux, Android | Uygulama appcast'ini okur ve kullanıcı Güncelle'yi seçtiğinde imzalı paketi doğrudan diske aktarır ve bildirilen ilerleme (`updater.Status` ve platform görev ilerleme göstergesi) ile doğrular, ardından `pkexec dpkg`, `pkexec pacman` (`.pkg.tar.gz`/`.pkg.tar.zst`), atomik AppImage değiştirme (Linux'ta yeniden başlatarak) veya Android'in paket yükleyicisi aracılığıyla kurar; bu biçimler dışındaki kurulumlar veya imzasız bir appcast bunun yerine sürümün sayfasını sunar |
| iOS | Uygulama güncellemeyi yapan App Store'a sorar ve oradaki sayfasını sunar |

Yayınlanmış bağımsız bir web uygulaması için `updater.Check(cx)` çalışan sürümü taze bir `nsgo.json` ile karşılaştırır ve onaydan sonra yeniden yüklemeyi önerir. Aynı sürüm etiketi altındaki değişmiş derleme dosyalarını da fark eder. Appcast anahtarı gerektirmez; açık `none`/`steam` kanalları yine de denetimleri devre dışı bırakır ve gömülü konaklar kendi yeniden yüklemelerini yönetir. Mini programlar platformlarının güncelleme yöneticisini kullanır ve yalnızca indirilen güncelleme hazır olduğunda yeniden başlar. Bu hedefler uygulama güncelleyiciyi çağırdığında denetim yapar; mini program indirme/denetleme zamanlaması konağa aittir. Otomatik denetim tercihi ayarlayıcıları sunmazlar. Özel bir `cx.CheckForUpdates` işleyicisi, sürüm etiketi bulunmayabilecek hazırlanmış bir güncelleme için `UpdateCheck.Restart` kullanır.

### Kanallar

Kanal uygulamayı kimin güncelleyeceğine karar verir. `-channel` tek bir derleme için `updates.channel`'ın yerini alır; böylece tek bir proje her biri için derlenir:

| Kanal | Ne için | Paketler |
| --- | --- | --- |
| `direct` | Sürümün kendi dosyalarını kuran GitHub, bir web sitesi, Homebrew cask'leri ve winget | Yukarıdaki gibi kendilerini günceller |
| `store` | App Store, Mac App Store, Microsoft Store, Google Play, Flathub ve diğer mağazalar | [Mağaza paketleridir](stores.md) ve kendi kendine güncelleyici taşımazlar; iOS ve macOS bir anahtar olmadan kendi App Store'larına sorar ve bir Google Play kurulumu Play'in yerel güncelleme akışını kullanabilir |
| `steam` | Steam | Steam'in güncellediği [depo dizinleri](stores.md#steam-depoları) üretir |
| `none` | Linux dağıtımları ve uygulamayı yeniden paketleyen herkes | Hiçbir şey denetlemez |

Mağazalar kendisini güncelleyen uygulamaları reddeder; bu nedenle hiçbir zaman doğrudan bir derleme değil, her zaman bir `store` derlemesi yükleyin. macOS veya Windows yükleyicileri içeren her doğrudan sürüm ayrıca bir Homebrew cask (`dist/releases/homebrew/<name>.rb`; `auto_updates true`, derlenen disk görüntüleri için sağlama toplamları ve indirme URL'leri ile uygulamanın her [komutuna](installers.md#komutlar) bir `binary` bağlantısı bildirir) ve bir winget çoklu dosya bildirimi (`dist/releases/winget/<id>.yaml`, derlenen NSIS yükleyicileri için `<id>.installer.yaml` ve `<id>.locale.en-US.yaml`) yazar. Sistemin uygulamayı kimin kurduğunu söylediği her yerde uygulama bunu da denetler: başka bir mağazadan gelen bir Android uygulaması, bir Flatpak veya Snap ve bir TestFlight derlemesi güncellemeleri o mağazaya bırakır. Bir Google Play kurulumundaki el ile `updater.Check` çağrısı, izin verildiğinde Play In-App Updates'ten anlık akışını sunmasını ister; onayı, indirmeyi, kurulumu ve yeniden başlatmayı Play yönetir. Geliştirme derlemeleri asla bu akışa girmez. Bağımsız Android paketleri SDK'yı paketler; [gömülü konaklar](../embedding.md#android) bunu Gradle aracılığıyla sağlar.

### Uygulamadan denetleme

`updater.Check(cx)` bir *Güncellemeleri Denetle…* menü öğesi gibi denetler ve bulduğunu gösterir; `updater.CheckInBackground(cx)` yalnızca daha yeni bir sürümü gösterir ve `updater.CheckDaily(cx)` bunu günde en fazla bir kez yapar. `updater.Status(cx)` Linux ve Android'de canlı indirme ve kurulum ilerlemesini okur. `automatic` açıkken uygulama Linux'ta, doğrudan Android derlemelerinde ve Apple App Store derlemelerinde başlarken ve kullanıcı uygulamaya her döndüğünde bu şekilde denetler; çevrimdışı durumdaki gibi başarısız olan bir denetim bir saat sonra yeniden denenir. Geliştirme derlemeleri asla güncellenmez. Steam derlemelerinde bu üç işlev hiçbir şey yapmaz.

`updater.CapabilityOf(cx)` bir ağ isteği yapmadan bu kopyanın nasıl güncellendiğini bildirir: `ManagedSelf`, `ManagedPage`, `ManagedDevelopment`, `ManagedChannel`, `ManagedStore` (`Store` adıyla birlikte) veya `ManagedUnavailable`. Bir geliştirme derlemesi, devre dışı bırakılmış kanal veya mağaza kurulumu denetlendiğinde nedene özgü bir açıklama üretir; `core.UpdateCheck.Err` hatalı bir akış veya yüklenemeyen paketlenmiş bir güncelleyici gibi arızalar için ayrılmıştır.

`Capability`, `AutomaticChecks`, `AutomaticDownloads`, `Available`, `Notes` ve `LastCheck` değerlerini ve Linux ile Android'de bir güncellemenin `Phase`, `Loaded` ve `Total` (bir ilerleme çubuğu için `Fraction()`) değerlerini izlemek için bir bağlama içinde `updater.Status(cx)` okuyun. `updater.SetAutomaticChecks(cx, on)` kullanıcının seçimini kalıcı hale getirir ve çalışma zamanında günlük zamanlayıcıyı değiştirir. Sparkle ve WinSparkle kendi tercihlerine sahiptir; Linux, Android ve iOS seçimi özel bir depolama bölümünde tutar. `updater.SetAutomaticDownloads(cx, on)` yalnızca macOS'ta desteklenir ve varsayılan olarak `updates.automatic_downloads` değerini alır; diğer platformlar false bildirir ve ayarlayıcıyı yoksayar. Desteklenmeyen ve harici olarak yönetilen derlemeler her iki ayarı da false bildirir. WinSparkle bulunan güncelleme meta verilerini bulunan geri çağrısından sonra appcast'i okuyarak bildirir; kurulumu hala kendisi denetler. Linux başlatmada Debian veya Arch paket sahipliğini ve AppImage kimliğini çözümler; bu kopyalar `ManagedSelf` bildirirken, paketlenmemiş diğer kopyalar herhangi bir denetimden önce `ManagedPage` bildirir.
