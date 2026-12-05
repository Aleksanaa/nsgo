---
title: Diğer çerçevelerle karşılaştırma
description: NSGo'nun NSH, MyGo ve diğer arayüz çerçeveleri arasındaki yeri ve nelerden vazgeçtiği.
order: 2
---

NSGo üç seçim yapar: uygulamalar Go ile yazılır, her platform onları kendi görünümleriyle çizer ve tek bir kod tabanı telefonları, masaüstlerini ve web'i kapsar.

## Bir bakışta

| Çerçeve | Dil | Şununla çizer | Hedefler |
| --- | --- | --- | --- |
| NSGo | Go; NSGo TSX ile TSX | Her platformun görünümleri | iOS, App Clip, tvOS, watchOS, Android, macOS, Windows, Linux, web; HarmonyOS, mini programlar ve mini oyunlar deneysel olarak |
| [NSH](https://nsh.dev) | Rust, TSX | Her platformun görünümleri | iOS, Android, macOS, Windows, Linux, web, GPUI uygulamaları, terminaller; topluluk platformlarıyla HarmonyOS ve WeChat mini programları |
| [MyGo](https://github.com/egoist/mygo) | Go, web sayfaları | Kendi GPU çizicisi veya sistem webview'ı | macOS, Windows, Linux, web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Kendi çizicileri | Masaüstü, telefon, web |
| [Wails](https://wails.io) | Go, web sayfaları | Sistem webview'ı | Masaüstü |
| [Flutter](https://flutter.dev) | Dart | Kendi çizicisi | Telefon, masaüstü, web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Kendi çizicisi; Android'de Compose | Telefon, masaüstü, web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | Her platformun görünümleri | iOS, Android; diğerleri topluluk platformlarıyla |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | Her platformun denetimleri | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Kendi çizicisi | Masaüstü, telefon, web |
| [Qt](https://www.qt.io) | C++, QML | Kendi çizicisi | Masaüstü, telefon, gömülü cihazlar |
| [Electron](https://www.electronjs.org), [Tauri](https://tauri.app) | Web sayfaları; Tauri için Rust | Paketlenmiş bir Chromium; Tauri için sistem webview'ı | Masaüstü; Tauri için telefon |

## Güçlü yanlar

- **Yerel görünümler.** Metin, giriş, seçim, kaydırma, erişilebilirlik ve menüler platformun kendisinindir.
- **Küçük ve hızlı.** [Kıyaslamalarda](https://nsgo.dev/benchmarks/) bir sayaç uygulaması masaüstünde yaklaşık 8 MB tutar ve en hızlı açılır.
- **Yalnızca Go.** C yok, cgo yok, JavaScript motoru yok.
- **Tek bir Mac'ten her platform.** Go ve Xcode her hedefi derler; Android SDK veya Windows araç zinciri gerekmez.
- **Her yayın dosyası için tek komut**: imzalı yükleyiciler, mağaza paketleri ve [güncellemeler](building/publishing.md#güncellemeler) ([derleme](building/index.md)).
- **Gömülebilir**: mevcut iOS, Android, masaüstü ve web uygulamalarına ([gömme](embedding.md)).
- **Hızlı döngü.** Kaydetmek uygulamayı yeniden derler ve yeniden başlatır ([çalıştırma ve hata ayıklama](debugging.md)).
- **Tek bir test kümesi**: pencere olmadan veya her platformda kullanıcı gibi davranır ([test](testing.md)).
- **Yerleşik**: [yerelleştirme](localization.md), [Go ile shader](canvas.md#shader) ve [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) ile TSX.

## Zayıf yanlar

- **Yeni.** API henüz kararlı değil; [yol haritasına](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md) bakın.
- **Küçük bir ekosistem**: bileşen, örnek ve yanıt açısından.
- **Platformlar biraz farklıdır**, yerel görünümlerde olduğu gibi; uygulamanızı her birinde kontrol edin.
- **TSX yorumlanır**, React Native veya Electron motorlarından yavaştır.

## NSH

NSGo, NSH'nin tasarımını taşır ([durum](index.md#durum)).

- **NSGo'yu seçin**: Rust veya TSX yerine Go için, her şeyi bir Mac'ten derlemek için ya da NSGo'nun eklediği şeyler için: Go shader'ları, simgeler, terminal, pencereler, tepsi simgeleri ve stilli `ui`.
- **NSH'yi seçin**: daha olgun bir proje, GPUI arka ucu veya 32 bit Android için.

## MyGo

İkisi de cgo'suz Go'dur. MyGo kendi arayüzünü her karede GPU'da çizer; NSGo yerel görünümleri günceller.

- **MyGo'yu seçin**: her yerde aynı görünen masaüstü uygulamaları veya Go çağıran web sayfası pencereleri için.
- **NSGo'yu seçin**: telefonlar da gerekiyorsa ve yerel metin, giriş ve erişilebilirlik istiyorsanız.

## Diğerleri

- **Fyne ve Gio** (Go) her şeyi kendileri çizer ve yerel görünmez.
- **Wails** (Go) sistem webview'ında bir web sayfası gösterir, yalnızca masaüstünde.
- **Flutter ve Compose Multiplatform** her pikseli çizer: olgun ve her yerde aynı, ama yerel değil.
- **React Native** de yerel görünümleri yönetir; en büyük ekosisteme sahiptir, telefonlara ve JavaScript'e odaklanır.
- **.NET MAUI** yerel denetimleri C# ile sarar; Linux ve web yoktur. **Avalonia** kendisi çizer.
- **Qt** olgundur ve C++ veya QML ile gömülü cihazlara ulaşır.
- **Electron ve Tauri** web sayfaları gösterir; bedeli bellek ve web hissidir.

## Seçim

Genç bir proje sizin için uygunsa, tek bir Go kod tabanından telefon, masaüstü ve web'de yerel bir uygulama için NSGo'yu seçin. Kararlı bir API üzerinde yakında yayınlamak için olgun bir çerçeve seçin: telefonlar için Flutter veya React Native, masaüstü için Wails veya Tauri.
