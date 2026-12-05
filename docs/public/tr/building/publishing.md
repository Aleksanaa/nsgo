---
title: Yayınlama ve güncellemeler
description: GitHub ve itch.io'da yayınlayın, uygulamaların kanallar ve aşamalı dağıtımlarla kendini güncellemesini sağlayın.
group: Derleme ve yayınlama
order: 86
---

## GitHub'da yayınlamak

Bir masaüstü derlemesi `dist/releases` içine, `release.github`'daki GitHub deposundan veya `origin` Git uzağından kuran `install.sh` ve `install.ps1` yazar. Sürümün dosyalarını yükleyin:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Kullanıcılar sonra derlemenin yazdırdığı tek bir satırla kurar veya günceller:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Betikler sağlama toplamlarını denetler, ardından disk görüntüsünü, Linux paket yöneticisini veya sessiz Windows yükleyicisini kullanır. `HELLO_VERSION=1.1.0` (uygulamanızın adı büyük harflerle) bir sürüm seçer.

## itch.io'da yayınlamak

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

`BUTLER_API_KEY` ayarlıyken derleyin ve yükleyin:

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

İlk web yüklemesinden sonra itch.io'da oyun türünü HTML olarak ayarlayın ([Butler](https://itch.io/docs/butler/pushing.html)).

## Güncellemeler

`updates`, uygulamanın her platformun kendi yoluyla kendini güncellemesini sağlar:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. `nsgo keygen` çalıştırın. Ortak anahtarı `updates.key` olarak commit'leyin; gizli olanı, sürümlerin derlendiği yerde, örneğin bir CI gizlisi olarak `NSGO_UPDATES_KEY` içinde tutun.
2. Her doğrudan derleme yükleyicilerini imzalar ve bir [Sparkle](https://sparkle-project.org) akışı olan `appcast-<target>.xml` yazar. Onları yükleyicilerle birlikte yükleyin.
3. `-release-notes notes.md`, güncelleme istemine sürüm notları ekler.

| Platform | Nasıl güncellenir |
| --- | --- |
| macOS | Sparkle yeni disk görüntüsünü indirir, doğrular ve kurar; uygulama menüsüne Güncellemeleri Denetle… eklenir |
| Windows | WinSparkle yeni yükleyiciyi sessizce çalıştırır |
| Linux, Android | Uygulama paketi indirir ve doğrular, sonra kullanıcının onayıyla kurar |
| iOS | App Store günceller |
| Web | `updater.Check` yeni bir sürümü yeniden yüklemeyi önerir |

### Yayın kanalları ve aşamalı dağıtımlar

- `-release-channel beta`, bir sürümü yalnızca `updater.SetChannel(cx, "beta")` ile katılan kullanıcılara sunar. Kanalların öğelerini birleştiren bir `feed` tutun.
- `-phased-rollout 24h` her gün kullanıcıların yedide birine daha ulaşır; elle yapılan bir denetim onu hemen alır. Windows'ta aşamalı dağıtım yoktur.

### Kanallar

Kanal, uygulamayı kimin güncelleyeceğine karar verir. `-channel`, `updates.channel`'ın yerine geçer:

| Kanal | Kimin için | Güncellemeler |
| --- | --- | --- |
| `direct` | GitHub, web siteniz, Homebrew ve winget | Uygulama kendini günceller |
| `store` | Uygulama mağazaları ve Flathub | Mağaza günceller ([mağaza paketleri](stores.md)) |
| `steam` | Steam | Steam günceller ([depolar](stores.md#steam-depoları)) |
| `none` | Linux dağıtımları ve yeniden paketleyiciler | Hiçbir şey |

Doğrudan bir derlemeyi asla bir mağazaya yüklemeyin. Doğrudan sürümler ayrıca `dist/releases` içine bir Homebrew cask'ı ve bir winget manifesti yazar. Bir mağaza, Flatpak veya TestFlight tarafından kurulan bir uygulama güncellemeleri ona bırakır.

### Uygulamadan denetlemek

- `updater.Check(cx)` menü öğesi gibi hemen denetler; `updater.CheckInBackground(cx)` yalnızca yeni bir şey varsa konuşur; `updater.CheckDaily(cx)` en fazla günde bir kez.
- `updater.Status(cx)`, Linux ve Android'deki indirme ilerlemesi dahil durumu izler.
- `updater.SetAutomaticChecks` ve `updater.SetChannel` kullanıcının seçimlerini tutar.
- `updater.CapabilityOf(cx)`, ağ isteği yapmadan bu kopyanın nasıl güncellendiğini söyler.

Geliştirme derlemeleri asla güncellenmez.
