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
| [MyGo](https://github.com/egoist/mygo) | Go, web sayfaları | Kendi GPU çizicisi veya sistem webview'ı | macOS, Windows, Linux, iOS, Android, web |
| [Fyne](https://fyne.io), [Gio](https://gioui.org) | Go | Kendi çizicileri | Masaüstü, telefon, web |
| [Wails](https://wails.io) | Go, web sayfaları | Sistem webview'ı | Masaüstü; v3'te deneysel iOS, Android ve web sunucusu derlemeleri |
| [Flutter](https://flutter.dev) | Dart | Kendi çizicisi | Telefon, masaüstü, web |
| [Compose Multiplatform](https://www.jetbrains.com/compose-multiplatform/) | Kotlin | Kendi çizicisi; Android'de Compose | Telefon, masaüstü, web |
| [React Native](https://reactnative.dev) | JavaScript, TSX | Her platformun görünümleri | iOS, Android; diğerleri topluluk platformlarıyla |
| [.NET MAUI](https://dotnet.microsoft.com/apps/maui) | C# | Her platformun denetimleri | iOS, Android, macOS, Windows |
| [Avalonia](https://avaloniaui.net) | C# | Kendi çizicisi | Masaüstü, telefon, web |
| [Qt](https://www.qt.io) | C++, QML | Kendi çizicisi | Masaüstü, telefon, web (WebAssembly), gömülü cihazlar |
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
- **2B ve 3B oyunlar.** [NSGo Game](https://nsgo.dev/game/), macOS, iOS, Windows, Linux, Android, web ile WeChat ve Douyin [mini oyunları](building/mini-games.md) için Go ile çok platformlu 2B ve 3B oyunlar geliştirir.
- **Mini programlar.** WeChat, QQ, Alipay ve Douyin için derleyin; 2 MB ana paket sınırında kalmak için büyük WebAssembly modülleri alt paketlere otomatik bölünür ([mini programlar](building/mini-programs.md)).

## Zayıf yanlar

- **Küçük bir ekosistem**: bileşen, örnek ve yanıt açısından.
- **Platformlar biraz farklıdır**, yerel görünümlerde olduğu gibi; uygulamanızı her birinde kontrol edin.
- **TSX yorumlanır**, React Native veya Electron motorlarından yavaştır.

## NSH

NSGo, NSH'nin tasarımını taşır ([durum](index.md#durum)).

- **NSGo'yu seçin**: Rust veya TSX yerine Go için, her şeyi bir Mac'ten derlemek için ya da NSGo'nun eklediği şeyler için: Go shader'ları, simgeler, terminal, pencereler, tepsi simgeleri ve stilli `ui`.
- **NSH'yi seçin**: daha olgun bir proje, GPUI arka ucu veya 32 bit Android için.

## MyGo

İkisi de cgo'suz Go'dur ve masaüstü, telefon ile web'i kapsar. MyGo kendi arayüzünü her karede GPU'da çizer ya da sistem webview'ında web sayfaları barındırır; NSGo yerel platform görünümlerini günceller.

- **MyGo'yu seçin**: GPU'da her yerde aynı görünen uygulamalar veya Go çağıran web sayfası görünümleri için.
- **NSGo'yu seçin**: sistem metni, girişi ve erişilebilirliğiyle yerel platform görünümleri, [mini programlar](building/mini-programs.md) ve [mini oyunlar](building/mini-games.md) ya da [NSGo Game](https://nsgo.dev/game/) ile çok platformlu 2B ve 3B oyun geliştirme için.

## Diğerleri

- **Fyne ve Gio** (Go) her şeyi kendileri çizer ve yerel görünmez.
- **Wails** (Go) masaüstünde sistem webview'ında bir web sayfası gösterir; v3'te deneysel iOS, Android ve web sunucusu derlemeleri eklenir.
- **Flutter ve Compose Multiplatform** her pikseli çizer: olgun ve her yerde aynı, ama yerel değil.
- **React Native** de yerel görünümleri yönetir; en büyük ekosisteme sahiptir, telefonlara ve JavaScript'e odaklanır.
- **.NET MAUI** yerel denetimleri C# ile sarar; Linux ve web yoktur. **Avalonia** kendisi çizer.
- **Qt** olgundur ve C++ veya QML ile masaüstü, telefon, web (WebAssembly) ve gömülü cihazlara ulaşır.
- **Electron ve Tauri** web sayfaları gösterir; bedeli bellek ve web hissidir.

## Seçim

Genç bir proje sizin için uygunsa, tek bir Go kod tabanından telefon, masaüstü ve web'de yerel bir uygulama için NSGo'yu seçin. Kararlı bir API üzerinde yakında yayınlamak için olgun bir çerçeve seçin: telefonlar için Flutter veya React Native, masaüstü için Wails veya Tauri.
