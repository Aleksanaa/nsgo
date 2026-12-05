---
title: Yerel kitaplıklar
description: Önceden derlenmiş paylaşılan kitaplıkları ve Apple framework'lerini bir Go paketiyle dağıtın.
group: Araç zinciri
order: 59
---

Yerel bir kitaplığı purego ile yükleyen bir Go paketi, onu dizinindeki bir `nsgo-natives.yaml` ile dağıtır. Bir uygulama paketi içe aktardığında NSGo dosyaları doğrular, imzalar ve paketler. Uygulama yazarının başka bir şey yapması gerekmez.

macOS, Windows, Linux ve Android arm64 derlemelerinde cgo kapalıdır. `nsgo build` ve `nsgo check`, uygulamanın modülünden içe aktarılanlar dahil olmak üzere uygulama paketlerinde cgo'yu reddeder. Bir bağımlılık cgo dosyaları olmadan derlenirse uyarır, çalışmadığı bilinen yer tutucu uygulamaları ise reddeder. `nsgo add`, bu hedeflerde eklenecek paketleri ve bağımlılıklarını aynı şekilde denetler. SQLite için `github.com/mattn/go-sqlite3` yerine `github.com/ncruces/go-sqlite3`, GORM için de bu kitaplığın `gormlite` lehçesini kullanın.

## Kitaplıkları bildirmek

```yaml
version: 2
libraries:
  macos_arm64:
    - name: libexample.dylib
      path: lib/macos-arm64/libexample.dylib
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  macos_x64:
    - name: libexample.dylib
      url: https://downloads.example.org/v1.0/macos-x64/libexample.dylib
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  windows_arm64: []
  windows_x64: []
  linux_arm64: []
  linux_x64: []
  ios:
    - name: Example.framework
      url: https://downloads.example.org/v1.0/ios/Example
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  ios_simulator:
    - name: Example.framework
      path: lib/ios-simulator/Example
      sha256: "<64 hexadecimal digits for this file>"
      licenses: [licenses/LICENSE, licenses/NOTICE]
  tvos: []
  tvos_simulator: []
```

- Paketin derlendiği her hedefi listeleyin; `[]` orada hiçbir şey gerekmediği anlamına gelir.
- Her kitaplığın bir `name`'i, pakette bir `path`'i veya bir https `url`'si, `sha256`'sı ve uygulamanın bildirimlerinde yer alan `licenses`'ı vardır.
- `macos_universal`, iki macOS girdisini `lipo` ile birleştirir.
- Android, HarmonyOS, watchOS, web ve mini programlar bu dosyadan hiçbir şey paketlemez.

## Paketlemek ve yüklemek

| Hedef | Kitaplığın gittiği yer |
| --- | --- |
| macOS | `<app>.app/Contents/Frameworks` |
| Windows, Linux, terminal | Yürütülebilir dosyanın yanı |
| iOS ve tvOS | `<app>.app/Frameworks/<Name>.framework/<Name>` |

Kitaplığı, yürütülebilir dosyaya göre o klasörden yükleyin. İhtiyaç duyduğu her eş kitaplığı da bildirin.

## iOS ve tvOS framework'leri

Bir framework, doğru platform için, uygulamanın en düşük işletim sisteminden yeni olmayan, kurulum adı `@rpath/<Name>.framework/<Name>` olan bir arm64 dinamik kitaplık olmalıdır. NSGo onun `Info.plist`'ini yazar ve uygulamayla birlikte imzalar. `nsgo build -embed` henüz framework taşıyamaz.

## Linux paketleri

`linux`, uygulamanın `.deb` ve Arch paketinin bağımlı olması veya önermesi gereken sistem paketlerini adlandırır:

```yaml
version: 2
libraries:
  # ...
linux:
  linux_x64:
    depends:
      deb: [libva2, libva-drm2, libpulse0]
      arch: [libva, libpulse]
    recommends:
      deb: [va-driver-all]
      arch: ["intel-media-driver: hardware decoding on Intel GPUs"]
  linux_arm64:
    depends:
      deb: [libavcodec61, libavformat61, libpulse0]
      arch: [ffmpeg, libpulse]
```

## Vendoring sırasında dosyaları korumak

`go mod vendor`'ın onları tutması için manifesti ve lisansları gömün:

```go
import "embed"

//go:embed nsgo-natives.yaml licenses/*
var _ embed.FS
```
