---
title: Derleme
description: Her hedef için yayın paketleri derleyin ve neyin dağıtılacağını bulun.
group: Derleme ve yayınlama
order: 80
---

## Derlemek

```sh
nsgo build
```

`build`, `nsgo.yaml`'ın `build.targets` içindeki her hedef için bir yayın paketi yazar.

- `-target` başkalarını seçer; `all`, yalnızca Go ve Xcode gerektiren her hedef demektir.
- Deneysel hedefler: [mini programlar](mini-programs.md) için `miniprogram`, [mini oyunlar](mini-games.md) için `minigame` ve [HarmonyOS](harmonyos.md) için `harmonyos`. `android_x64` bir Android NDK gerektirir.
- `-run` derlemeyi bu makinede başlatır veya `-device`'ın seçtiği cihaza kurar.

## Ne dağıtılır

Her şey `dist/releases` içine gider:

| `dist/releases` içinde | Ne |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | macOS, Windows ve Linux için [yükleyiciler](installers.md) |
| `*.AppImage.zsync` | AppImageUpdate ve uyumlu başlatıcılar için delta güncelleme denetimleri |
| `*-ios.ipa`, `*-tvos.ipa`, `*-watchos.ipa`, `*.apk` | Mağazalar veya cihazlar için iOS, tvOS, watchOS ve Android paketleri |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` ve `flatpak/` | Bir `store` derlemesinin [mağaza paketleri](stores.md) |
| `install.sh`, `install.ps1` | Uygulamayı [GitHub sürümlerinden](publishing.md#githubda-yayınlamak) kuran betikler |
| `appcast-<target>.xml` | Uygulamaların [güncellemek](publishing.md#güncellemeler) için okuduğu akışlar |
| `homebrew/<name>.rb`, `winget/` | Doğrudan yayın için [Homebrew cask ve winget manifestleri](publishing.md#kanallar) |
| `*-web.zip` | Açılıp olduğu gibi sunulacak site |
| `miniprogram/<platform>/` | Her mini programın, geliştirici aracından yüklenecek projesi |
| `minigame/<platform>/` | Her mini oyunun, geliştirici aracından yüklenecek projesi |

Dosyalar `hello-1.2.0-windows-x64-setup.exe` gibi `<name>-<version>-<system>-<arch>` olarak adlandırılır ve her birinin yanında bir `.sha256` bulunur. Başka bir sürümün derlemesi önce klasörü boşaltır.

Web derlemesi önceden sıkıştırılmış `.wasm.br` ve `.wasm.gz` içerir; nasıl sunulacağı için [Web'de yayınlama](../web.md) bölümüne bakın.

## Sabitlenmiş paketleme indirmeleri

`nsgo fetch -target linux_x64,macos_arm64,windows_x64`, `build`'in paketlemek için indirdiği dosyaları URL'leri ve sağlama toplamlarıyla listeler. Çevrimdışı CI için onları bir klasöre koyun ve `NSGO_DOWNLOADS_DIR`'ı oraya yönlendirin. Bu, Go modüllerini veya [kitaplıkların yerel dosyalarını](../libraries.md#go-paketlerinden-kitaplıklar) kapsamaz.

## Terminal

`nsgo dev -target tui` uygulamayı bir terminalde çalıştırır ve `nsgo build -target tui_macos_arm64` (veya başka bir `tui_` hedefi) bir konsol yürütülebilir dosyası derler. Bir hücre 8'e 16 noktadır. Metin, kenarlıklar, kaydırma, odak ve düzenleme çalışır; tuvaller, görseller, medya ve animasyon henüz çalışmaz. `dev` terminali kullanırken günlükler `.nsgo/tui.log`'a gider. `examples/tui` bölümüne bakın.

## Lisans bildirimleri

`build`, uygulamanın bağladığı her şeyin lisanslarını içeren `THIRD_PARTY_NOTICES.txt`'yi pakete koyar. `core.ThirdPartyNotices()`, bir emeği geçenler ekranı için onu döndürür.

Bilinmeyen bir lisans derlemeyi başarısız kılar, copyleft bir lisans uyarı verir. Kuralları değiştirin veya incelediğiniz bir modüle izin verin:

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Başka bir uygulamaya gömmek

`-embed`, uygulamayı kendi iOS veya Android uygulamanız için XCFramework veya AAR olarak paketler. [Gömme](../embedding.md) bölümüne bakın.
