---
title: Derleme
description: Bir uygulamanın her hedef için sürüm paketlerini derleyin ve dağıtılacak dosyaları bulun.
group: Derleme ve yayınlama
order: 30
---

```sh
go tool nsgo build
```

`build`, `nsgo.yaml` dosyasının listelediği her hedef için soyulmuş (stripped) bir sürüm paketini `dist/<name>-<version>-<target>` içine yazar: bir `.app`, `.ipa`, `.apk`, Windows ve Linux dizinleri ya da bir web sitesi. `-target` listeyi değiştirir ve `all` yalnızca Go ve Xcode gerektiren her hedef anlamına gelir; Android NDK kuruluysa `android_x64`, [mini programlar](../extensions.md) için `miniprogram` (ya da tek başına `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay` veya `miniprogram_douyin`), [mini oyunlar](../extensions.md) için `minigame` (ya da tek başına `minigame_wechat` veya `minigame_douyin`) ve [HarmonyOS](../extensions.md) için `harmonyos` ekleyin; hepsi deneyseldir. `-run` bu makine için derlenen paketi başlatır ya da `-device` ile seçilen iPhone, simülatör veya Android cihaza yükler.

Dağıtılacak her şey bakılacak tek dizin olan `dist/releases` içine düşer:

| `dist/releases` içinde | Nedir |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | macOS, Windows ve Linux için [Yükleyiciler](installers.md) |
| `*.AppImage.zsync` | AppImageUpdate ve uyumlu başlatıcılar için delta güncelleme denetimleri |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | Mağazalar veya cihazlar için iOS, tvOS ve Android paketleri |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` ve `flatpak/` | Bir `store` derlemesinin [mağaza paketleri](stores.md) |
| `install.sh`, `install.ps1` | Uygulamayı [GitHub sürümlerinden](publishing.md#githubda-yayınlama) yükleyen betikler |
| `appcast-<target>.xml` | Uygulamaların [güncelleme](publishing.md#güncellemeler) yaparken okuduğu akışlar |
| `homebrew/<name>.rb`, `winget/` | Doğrudan sürüm [Homebrew cask ve winget bildirimleri](publishing.md#kanallar) |
| `*-web.zip` | Olduğu gibi açılıp sunulacak web sitesi |
| `miniprogram/<platform>/` | Geliştirici aracından yüklenecek her mini programın projesi |

Her dosya `hello-1.2.0-windows-x64-setup.exe` gibi `<name>-<version>-<system>-<arch>` biçiminde adlandırılır, böylece kullanıcılar bir sürüm sayfasında kendi sistemlerine uygun olanı bulur ve yanında `.sha256` dosyası bulunur. Başka bir sürümün derlemesi önce dizini boşaltır; aynı sürümün (başka makinelerdeki dahil) derlemeleri dizine eklenir. Simülatörlerin ve watchOS'un paketleri kendi `dist/<name>-<version>-<target>` dizinlerinde kalır.

Web sitesi, özgün modülden daha küçük olduklarında `.wasm.br` ve `.wasm.gz` dosyalarını içerir. Bunları destekleyen sunucularda önceden sıkıştırılmış dosyaları etkinleştirin. Bunları özgün `.wasm` URL'sinde `Content-Type: application/wasm`, eşleşen `Content-Encoding` ve `Vary: Accept-Encoding` ile sunun. Özgün modül herhangi bir statik sunucuda çalışır. [Web'de yayınlama](../web.md) anlamsal başlıkları, tarayıcı bağlantılarını, sayfa başına meta verileri ve CDN yüklemesini kapsar.

## Uçbirim (Terminal)

Uygulamayı etkileşimli bir uçbirimde `go tool nsgo dev -target tui` ile çalıştırın. `go tool nsgo test -target tui`, testlerini `nsgotest.Main` aracılığıyla orada çalıştırır (test süreci başına bir uygulama). Boyutu uçbirim belirler: bir hücre 8 x 16 yerleşim puntosunu temsil eder. Uygulamanızın stillerini açıkça seçin; bileşenler olağan biçim ve boyutlarını korur. `examples/tui` alanları, düğmeleri, kısayolları ve yeniden boyutlandırmayı gösterir.

`go tool nsgo build -target tui_macos_arm64` ya da eşleşen `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64` veya `tui_linux_x64` ile bir konsol yürütülebilir dosyası derleyin. `tui` derleme/denetleme grubu altısını da içerir ve `all` da bunları kapsar. Her paket dizini yürütülebilir dosyayı ve kaynakları içerir; GUI yükleyicisi yoktur. Altısı da yalnızca Go ile derlenir; tek istisna, macOS kütüphaneleri bildiren bir paketi bağlayan macOS terminal derlemesidir: Mac'te bu kütüphaneleri ad hoc imzalar, diğer sistemlerde yayımlandığı gibi ekler ve arm64 kütüphanesinin önceden imzalanmış olmasını ister.

Arka uç hücre metnini, arka planları, düz kenarlıkları, kırpmayı, kaydırmayı, odağı ve metin düzenlemeyi destekler. Uçbirimin yazı tipini ve renklerini kullanır; Mac dahil olmak üzere `mod` tuşu Control'dür. Ctrl+C bir düzenleyici içinde kopyalar ve hiçbir bağlama veya düzenleyici onu almadığında çıkar. Parantezli yapıştırma (bracketed paste) kısayolları çalıştırmadan metin ekler ve pano sürece özeldir. Tuval, görüntüler, medya, yerel barındırılan bileşenler, sistem menüleri/uyarıları, animasyonlar, yakınlaştırma, çift yönlü şekillendirme, baş/orta üç nokta ve sistem panosu köprüsü henüz uygulanmamıştır. `base/terminal` bir GUI uygulamasına gömülü uçbirim denetimi olmayı sürdürür.

`nsgo dev` uçbirime sahipken, araç ve uygulama tanılamaları `.nsgo/tui.log` dosyasına gider. Çıkış, kabuğa dönmeden önce ekranı, imleci ve uçbirim kiplerini geri yükler. Uçbirim test ekran görüntüleri, öykünücüyü yakalamak yerine hücreleri sabit taşınabilir bir yazı tipiyle rasterleştirir; o yazı tipinde eksik olan Unicode glifleri için metin doğrulamaları kullanın.

## Lisans bildirimleri

`nsgo build`, bağımsız paketin kaynakları arasına `THIRD_PARTY_NOTICES.txt` dosyasını koyar. Bu dosya, söz konusu hedefin kullandığı Go modüllerinin, Go çalışma zamanının ve NSGo'nun paketlediği Java veya JavaScript çalışma zamanının lisans metinlerini içerir. Web derlemeleri, diğer kaynaklarda olduğu gibi dosyayı içeriğine göre adlandırır. Aynı metni uygulama içi bir teşekkür ekranında göstermek için `core.ThirdPartyNotices()` kullanın. İşlev geliştirme aşamasında, testlerde ve gömülü kütüphanelerin derlemelerinde boş bir dize döndürür. [Yerel kütüphane bildirimleri](../native-libraries.md) kendi özgün lisans metinlerini aynı bildirimlere ekler.

Varsayılan olarak bilinmeyen veya eksik bir üçüncü taraf lisansı derlemeyi başarısız kılar ve algılanan bir copyleft lisansı uyarı verir. Uygulamanın Go çalışma alanında (`go.work`) listelenen modüller, uygulamanın kendi modülüyle birlikte birinci taraf kodu olarak ele alınır: içerdikleri tüm lisans dosyaları dahil edilir ve üçüncü taraf denetimlerini tetiklemezler. Her iki kuralı da `error` veya `warn` olarak ayarlayın. `allow` listesi tam modül yollarını her iki kuraldan da muaf tutar ve derlemenin bulduğu lisans metinlerini saklar.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Başka bir uygulamaya gömme

`-embed` uygulamayı kendi iOS veya Android uygulamanız için paketler: `-dynamic` ile dinamik çerçevelerden oluşan bir XCFramework ya da `NSGoView` veya `NsgoView` bileşeninin gösterdiği bir AAR. Go masaüstü programları uygulamaları `nsgo.NewView` ile, web sayfaları ise ana bilgisayarı sayfanınki veya `nsgo.yaml` içindeki `web.host`'un adlandırdığı olan sitenin `nsgo.js` betiğiyle gösterir. Deponun `examples/embed-*` örnekleri her birini gösterir; [Gömme](../embedding.md) konak tarafını kapsar.
