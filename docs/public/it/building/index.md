---
title: Compilazione
description: Compila pacchetti di rilascio per ogni target e trova cosa distribuire.
group: Compilazione e rilascio
order: 80
---

## Compilare

```sh
nsgo build
```

`build` scrive un pacchetto di rilascio per ogni target in `build.targets` di `nsgo.yaml`.

- `-target` ne sceglie altri; `all` significa ogni target che richiede solo Go e Xcode.
- Target sperimentali: `miniprogram` e i [miniprogrammi](mini-programs.md), `minigame` e i [minigiochi](mini-games.md), e `harmonyos` per [HarmonyOS](harmonyos.md). `android_x64` richiede un Android NDK.
- `-run` avvia la build su questa macchina, o la installa sul dispositivo scelto da `-device`.

## Cosa distribuire

Tutto finisce in `dist/releases`:

| In `dist/releases` | Cosa |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Installer](installers.md) per macOS, Windows e Linux |
| `*.AppImage.zsync` | Controlli di aggiornamento delta per AppImageUpdate e launcher compatibili |
| `*-ios.ipa`, `*-tvos.ipa`, `*-watchos.ipa`, `*.apk` | I pacchetti iOS, tvOS, watchOS e Android, per gli store o i dispositivi |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` e `flatpak/` | I [pacchetti per gli store](stores.md) di una build `store` |
| `install.sh`, `install.ps1` | Script che installano l'app dalle [release GitHub](publishing.md#pubblicare-su-github) |
| `appcast-<target>.xml` | I feed che le app leggono per [aggiornarsi](publishing.md#aggiornamenti) |
| `homebrew/<name>.rb`, `winget/` | I [manifest cask di Homebrew e winget](publishing.md#canali) delle release dirette |
| `*-web.zip` | Il sito, da decomprimere e servire così com'è |
| `miniprogram/<platform>/` | Il progetto di ogni miniprogramma, da caricare dal suo strumento di sviluppo |
| `minigame/<platform>/` | Il progetto di ogni minigioco, da caricare dal suo strumento di sviluppo |

I file si chiamano `<name>-<version>-<system>-<arch>`, come `hello-1.2.0-windows-x64-setup.exe`, ognuno con un `.sha256` accanto. Una build di un'altra versione svuota prima la cartella.

La build web include `.wasm.br` e `.wasm.gz` precompressi; vedi [Pubblicare sul web](../web.md) per servirli.

## Download di impacchettamento fissati

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` elenca i file che `build` scarica per impacchettare, con URL e checksum. Per una CI offline, mettili in una cartella e punta `NSGO_DOWNLOADS_DIR` a essa. Non copre i moduli Go né i [file nativi delle librerie](../libraries.md#librerie-dai-pacchetti-go).

## Terminale

`nsgo dev -target tui` esegue l'app in un terminale, e `nsgo build -target tui_macos_arm64` (o un altro target `tui_`) compila un eseguibile da console. Una cella è 8 per 16 punti. Testo, bordi, scorrimento, focus e modifica funzionano; canvas, immagini, media e animazione non ancora. Mentre `dev` occupa il terminale, i log vanno in `.nsgo/tui.log`. Vedi `examples/tui`.

## Note di licenza

`build` mette `THIRD_PARTY_NOTICES.txt` nel pacchetto, con le licenze di tutto ciò che l'app collega. `core.ThirdPartyNotices()` lo restituisce, per una schermata dei riconoscimenti.

Una licenza sconosciuta fa fallire la build e una copyleft genera un avviso. Cambia le regole, o permetti un modulo che hai esaminato:

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Incorporare in un'altra app

`-embed` impacchetta l'app per la tua app iOS o Android, come XCFramework o AAR. Vedi [Incorporamento](../embedding.md).
