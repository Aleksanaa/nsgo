---
title: Yükleyiciler
description: Disk görüntüleri, Windows kurulumları ve Linux paketleri ile uygulamanın yanında dağıtılan komut satırı programları.
group: Derleme ve yayınlama
order: 83
---

## build ne yazar

Masaüstü hedefleri için `build`, `dist/releases` içine yükleyiciler yazar:

| Sistem | Yükleyici |
| --- | --- |
| macOS | Uygulamayı Uygulamalar'a sürüklemek için imzalı ve [noter onaylı](signing.md#noter-onayı) bir `.dmg` |
| Windows | Kullanıcı için kuran, Başlat menüsü kısayolu ve kaldırıcı içeren, yapılandırılmışsa [imzalı](signing.md#windows-paketlerini-imzalamak) bir `-setup.exe` |
| Linux | `/opt/<slug>` içine kurulan bir `.deb` ve Arch `.pkg.tar.gz` ile her yerde çalışan bir `.AppImage` |

- `build.installers: false` (veya `-installers=false`) yükleyicileri atlar; `build.skip_installers: [macos]` bir sistemi atlar, örneğin disk görüntüsü bağlamanın başarısız olduğu ekransız bir Mac'te.
- Windows kurulumu yalnızca Go ile derlenir, uygulamanın dillerini konuşur ve sessiz kurulum için `/S`, klasör için `/D=<folder>` alır.
- AppImage FUSE gerektirir ve AppImageUpdate için bir güncelleme konumlayıcısı gömer; `.zsync` dosyasını yanına yükleyin. `linux.appimage_update` onu başka yere yönlendirir.

## Görseller ve meta veriler

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

- Bir `@2x` ikizi disk görüntüsünün arka planını keskin tutar. Uygulamanın simgesi için soldan dörtte bir, Uygulamalar için sağdan dörtte bir yer bırakın.
- Linux paketleri, yazılım merkezlerinin uygulamayı listelemesi için `linux.summary` ve `linux.license`'tan AppStream meta verisi yazar. `linux.share` içindeki dosyalar, kabuk tamamlamaları gibi `/usr/share` altına kurulur.

## Komutlar

Her biri bir Go main paketinden gelen komut satırı programlarını uygulamanın yanında dağıtın:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

| Sistem | Nereye giderler |
| --- | --- |
| macOS | `Contents/MacOS` içine, imzalı; Homebrew cask onları `PATH`'e bağlar |
| Windows | `.exe`'nin yanına; `windows.path` klasörü kullanıcının `Path`'ine ekler |
| Linux | `/opt/<slug>` içine, `.deb` ve Arch paketi tarafından `/usr/bin`'den bağlanır |

`core.App()`, komutlara uygulamanın adını ve sürümünü verir. Güncellemeler onları uygulamayla birlikte değiştirir. Mağaza paketleri onları içermez.
