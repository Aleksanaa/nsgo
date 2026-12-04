---
title: Yükleyiciler
description: Masaüstü için disk görüntüleri, Windows kurulum programları ve Linux paketleri ile uygulamanın yanında dağıtılan komut satırı programları.
group: Derleme ve yayınlama
order: 33
---

Masaüstü hedefleri için `build`, kullanıcıların uygulamayı kuracağı dosyaları her biri bir `.sha256` sağlama toplamıyla birlikte `dist/releases` içine yazar:

| Hedef | Yükleyici |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`; uygulamayı, bir oku ve sürükleyip bırakılacak Applications bağlantısını gösteren, `sign.identity` ile imzalanmış ve [noter onaylı](signing.md#noter-onayı) bir disk görüntüsü |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`; kullanıcı için (yine kullanıcının daha önce seçtiği klasöre, çalışıyorsa uygulamayı kapatarak) Başlat menüsü kısayolu, isteğe bağlı masaüstü kısayolu ve yalnızca kurduğunu kaldıran bir kaldırıcı ile kurulum yapan, uygulamanın Windows paketlerini imzaladığı yerde [`sign.certificate`](signing.md#windows-paketlerini-imzalama) ile imzalanmış yerel bir Windows yükleyicisi; `windows.command_line` ayrıca `.com` eşlikçisini kurar ve uygulamanın klasörünü kullanıcının `Path` değişkenine ekler, böylece kurulumdan sonra açılan konsollar uygulamanın komutunu çalıştırırken eşlikçiyi de bulan Win+R uygulamayı başlatır ve açtığı konsolu kapatır; kaldırıcı klasörü `Path`'ten yalnızca bir yükleyici eklediyse çıkarır, sizin zaten sahip olduğunuz bir girdiyi asla çıkarmaz |
| Linux | Debian ve Ubuntu için `<name>-<version>-linux-<arch>.deb` ve Arch Linux için `<name>-<version>-linux-<arch>.pkg.tar.gz` — uygulamayı `/opt/<slug>` dizinine bir komut, [komutlarına](#komutlar) bağlantılar, masaüstü girdisi ve simgesiyle kurar (Arch paketi `pacman -Qkk` için `.MTREE` içerir) — ve kurulum olmadan herhangi bir dağıtımda çalışan `<name>-<version>-linux-<arch>.AppImage` |

Windows kurulum programı ve kaldırıcı, herhangi bir sistemde yalnızca Go ile derlenir ve yerel Windows iletişim kutularını kullanır. Uygulamanın kataloglarındaki dillerden karşılığını bildikleri her birini (Basitleştirilmiş ve Geleneksel Çince dahil) sistemin arayüz dilini seçerek konuşurlar; `/LANG=<LCID>` tek bir çalıştırma için bir dil seçer, örneğin Basitleştirilmiş Çince için `/LANG=2052`. `/S` sessizce kurar veya kaldırır, sondaki bir `/D=<folder>` klasörü (boşluklar dahil) seçer ve `/RELAUNCH` bir güncellemeden sonra uygulamayı açar. `/D` olmadan bir yükseltme, yerini aldığı kurulumun klasörüne kurar. `-installers=false` veya `build.installers: false` yalnızca paketleri derler.

Yükleyiciler uygulamanın kendi resimlerini ve simgelerini alır; aksi durumda her biri uygulamanın simgesini veya yerleşik resmi kullanır:

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

`DMGBackground@2x.png` gibi iki katı boyutunda bir ikizi olan arka plan PNG'si Retina ekranlarda keskin kalır. Uygulamanın simgesi soldan dörtte bir içeride, Applications sağdan dörtte bir içeride ve her birinin adı yukarıdan aşağıya ortalanmış olarak (yerleşik resmin okunu çizdiği yerde) yer alır; kendi arka planınızda bunlar için yer bırakın. Linux paketlerinin kendi resimleri yoktur; uygulamanın simgesini kurarlar.

Linux paketleri ayrıca yazılım merkezlerinin uygulamayı listelediği AppStream meta verisini (`/usr/share/metainfo/<id>.metainfo.xml`) `linux.summary`, ayarlıysa `linux.license` ve uygulamanın adlarından (`linux.categories` hiçbiri adlandırmazsa kategori olarak `Utility` ile) yazar ve kurar; AppImage bunu AppDir'inin `usr/share` dizininde, meta verinin adlandırdığı `usr/share/applications` içindeki masaüstü girdisine bir bağlantının yanında tutar. Sistemin `/usr/share` dizininden okuduğu daha zengin meta veriler, ek masaüstü girdileri, kabuk tamamlamaları veya kılavuz sayfaları gibi dosyalar `nsgo.yaml`'a göre `linux.share` tarafından adlandırılan dizine gider: `.deb` ve Arch paketi bunun ağacını `/usr/share` altına, AppImage ise AppDir'inin `usr/share` dizini altına kurar. Bunun `metainfo/<id>.metainfo.xml` dosyası NSGo'nun yazdığının yerini alır ve uygulamanın masaüstü girdisi veya simgesi gibi paketin kendisinin yazdığı bir yoldaki dosya derlemeyi başarısız kılar. Nasıl adlandırılırsa adlandırılsın `resources/` içindeki dosyalar `/opt/<slug>` içinde yürütülebilir dosyanın yanında kalır ve mağaza derlemelerinin Flatpak'leri yalnızca NSGo'nun meta verisini alır.

AppImage, çoğu dağıtımda bulunan FUSE'a ihtiyaç duyar ve tıpkı paketler gibi GTK 4'ü sistemden alır; çalışma zamanı kullanıcı önbelleğine bir kez indirilir.

AppImage'lar, `release.github` veya GitHub `origin` uzak deposunu kullanarak en son kararlı sürümü ve bu uygulamanın mimarisini seçen bir `gh-releases-zsync` konum belirleyicisi gömer. Her `.AppImage` dosyasını üretilen `.AppImage.zsync` dosyasıyla birlikte yükleyin. Başka bir sunucu için `linux.appimage_update` ayarını HTTP aralık desteğiyle sunulan kararlı bir URL olan `zsync|https://example.com/latest.AppImage.zsync` olarak yapın; ayrıca bir ön sürüm kanalı için `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` biçimini de kabul eder. Açık bir boş dize gömülü keşfi devre dışı bırakır; bir GitHub deposu veya yapılandırılmış bir konum belirleyici olmadan da boş kalır. `.zsync` dosyası yine de imzalı appcast'ten ayrı olarak üretilir.

## Komutlar

Bir uygulama masaüstü yürütülebilir dosyasının yanında, örneğin uygulamanın verileri üzerinde çalışan bir CLI gibi komut satırı programları dağıtabilir. Bunları her biri bir Go main paketinden derlenecek şekilde `commands` altında listeleyin:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

Bir ad harflerden, rakamlardan, `-` ve `_` karakterlerinden oluşur ve herhangi bir büyük/küçük harf biçiminde uygulamanın yürütülebilir dosyası, Linux komutu, `Uninstall`, `AppRun` veya başka bir komutun adı olamaz. `macos_universal`, tıpkı uygulamanınkini birleştirdiği gibi her komutun iki macOS derlemesini birleştirir.

Bir paket `build.ldflags` ve `-ldflags`, ardından `-X` değerleri kazanan kendi `ldflags` bayrakları ve ardından uygulamanın kimliği ile bağlanır; böylece `core.App()`, tıpkı uygulamaya verdiği gibi komuta da `nsgo.yaml` içindeki adı, kimliği, sürümü ve derleme numarasını verir. `core`'u içe aktarmayan bir komut, sürümü hem uygulamanın hem de komutlarının aldığı `build` üzerindeki `-ldflags "-X main.version=1.2.0"` gibi bir `-X` ile alır.

| Paket | Komutlar |
| --- | --- |
| macOS | `Contents/MacOS` içinde, uygulamadan önce olduğu gibi `<id>.<command>` adıyla imzalanır: geçici (ad hoc) olarak ya da `sign.identity`, güçlendirilmiş çalışma zamanı (hardened runtime) ve zaman damgasıyla (böylece uygulama [noter onayı](signing.md#noter-onayı) alır), ancak uygulamanın yetkileri olmadan. Disk görüntüsü `PATH` üzerine hiçbir şey koymaz; [Homebrew cask](publishing.md#kanallar) her komutu bağlar ve bir kullanıcı `/Applications/<name>.app/Contents/MacOS/<command>` yolunu kendisi bağlayabilir |
| Windows | `<name>.exe` yanında, olduğu gibi [imzalanmış](signing.md#windows-paketlerini-imzalama), yükleyicinin kurduğu ve kaldırıcısının sildiği `<command>.exe`; `windows.path` ile yükleyici, tıpkı `windows.command_line`'ın yaptığı gibi klasörü kullanıcının `Path` değişkenine de ekler, böylece kurulumdan sonra açılan konsollar komutları bulur. Bir güncellemenin yeniden adlandırdığı veya kaldırdığı bir komut, uygulamanın artık göndermediği bir dosya gibi klasörde kalır; çünkü kaldırıcı yalnızca kendi sürümünün kurduğunu siler |
| Linux | `.deb` ve Arch paketinin sahip olduğu `/usr/bin/<command>` bağlantısıyla `/opt/<slug>` içinde yer alır; böylece paketi kaldırmak bağlantıyı da kaldırır ve dpkg ile pacman başka bir paketin üzerine kurulum yapmayı reddeder; AppImage bunları uygulamanın yanında tutar ve `PATH` üzerine hiçbir şey koymaz |

Yükleyiciler, sağlama toplamları ve [güncelleme](publishing.md#güncellemeler) appcast'leri komutları uygulamanın diğer dosyalarını taşıdığı gibi taşır; bu nedenle bir güncelleme bunları uygulamayla birlikte değiştirir. Mac App Store korumalı alanı, MSIX ve Flatpak yalnızca uygulamanın kendi yürütülebilir dosyasını çalıştırdığı için [mağaza paketleri](stores.md) bunları dışarıda bırakır.
