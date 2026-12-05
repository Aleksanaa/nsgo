---
title: Erstellen
description: Release-Pakete für jedes Ziel bauen und finden, was man ausliefert.
group: Erstellen und veröffentlichen
order: 80
---

## Bauen

```sh
nsgo build
```

`build` schreibt ein Release-Paket für jedes Ziel in `build.targets` von `nsgo.yaml`.

- `-target` wählt andere; `all` bedeutet jedes Ziel, das nur Go und Xcode braucht.
- Experimentelle Ziele: `miniprogram` und [Miniprogramme](mini-programs.md), `minigame` und [Minispiele](mini-games.md) sowie `harmonyos` für [HarmonyOS](harmonyos.md). `android_x64` braucht ein Android-NDK.
- `-run` startet den Build auf diesem Rechner oder installiert ihn auf dem Gerät, das `-device` wählt.

## Was man ausliefert

Alles landet in `dist/releases`:

| In `dist/releases` | Was |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Installer](installers.md) für macOS, Windows und Linux |
| `*.AppImage.zsync` | Delta-Update-Steuerdateien für AppImageUpdate und kompatible Launcher |
| `*-ios.ipa`, `*-tvos.ipa`, `*-watchos.ipa`, `*.apk` | Die Pakete für iOS, tvOS, watchOS und Android, für Stores oder Geräte |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` und `flatpak/` | Die [Store-Pakete](stores.md) eines `store`-Builds |
| `install.sh`, `install.ps1` | Skripte, die die App aus [GitHub-Releases](publishing.md#auf-github-veröffentlichen) installieren |
| `appcast-<target>.xml` | Die Feeds, die Apps zum [Aktualisieren](publishing.md#updates) lesen |
| `homebrew/<name>.rb`, `winget/` | [Homebrew-Cask- und winget-Manifeste](publishing.md#kanäle) für Direkt-Releases |
| `*-web.zip` | Die Website, zum Entpacken und unverändert Ausliefern |
| `miniprogram/<platform>/` | Das Projekt jedes Miniprogramms, zum Hochladen aus seinem Entwicklertool |
| `minigame/<platform>/` | Das Projekt jedes Minispiels, zum Hochladen aus seinem Entwicklertool |

Dateien heißen `<name>-<version>-<system>-<arch>`, etwa `hello-1.2.0-windows-x64-setup.exe`, jede mit einer `.sha256` daneben. Ein Build einer anderen Version leert den Ordner zuerst.

Der Web-Build enthält vorkomprimierte `.wasm.br` und `.wasm.gz`; wie man sie ausliefert, steht unter [Im Web veröffentlichen](../web.md).

## Festgelegte Paketierungs-Downloads

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` listet die Dateien, die `build` zum Paketieren herunterlädt, mit URLs und Prüfsummen. Für Offline-CI lege sie in einen Ordner und richte `NSGO_DOWNLOADS_DIR` darauf. Das deckt keine Go-Module und keine [nativen Dateien von Bibliotheken](../libraries.md#bibliotheken-aus-go-paketen) ab.

## Terminal

`nsgo dev -target tui` führt die App in einem Terminal aus, und `nsgo build -target tui_macos_arm64` (oder ein anderes `tui_`-Ziel) baut eine Konsolenanwendung. Eine Zelle ist 8 mal 16 Punkte groß. Text, Rahmen, Scrollen, Fokus und Bearbeiten funktionieren; Leinwände, Bilder, Medien und Animation noch nicht. Solange `dev` das Terminal belegt, gehen Logs nach `.nsgo/tui.log`. Siehe `examples/tui`.

## Lizenzhinweise

`build` legt `THIRD_PARTY_NOTICES.txt` ins Paket, mit den Lizenzen von allem, was die App linkt. `core.ThirdPartyNotices()` gibt sie zurück, für einen Credits-Bildschirm.

Eine unbekannte Lizenz lässt den Build scheitern, und eine Copyleft-Lizenz warnt. Ändere die Regeln oder erlaube ein Modul, das du geprüft hast:

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## In eine andere App einbetten

`-embed` paketiert die App für deine eigene iOS- oder Android-App, als XCFramework oder AAR. Siehe [Einbetten](../embedding.md).
