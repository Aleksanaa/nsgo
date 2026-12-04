---
title: HarmonyOS
description: Eine HarmonyOS-Vorschau einer Go-App bauen und ihr HAP signieren.
group: Erstellen und veröffentlichen
order: 40
---

```sh
go tool nsgo build -target harmonyos -run
```

`harmonyos` schreibt `<name>-<version>-harmonyos.hap` nach `dist/releases`. Die Engine läuft als WebAssembly in ArkWeb, und ein ArkTS-Host zeichnet das Einhängte mit ArkUI-Views, sodass Text, Felder, Scrollen und Dialoge vom System selbst stammen. Mit `hdc` in `PATH` installiert `-run` die HAP auf dem verbundenen Gerät oder Emulator und startet sie, und `nsgo test -target harmonyos` führt die Tests einer App aus einer unsignierten HAP auf einem Emulator unter einer separaten `.nsgotest`-Bundle-Identität aus und entfernt diese Test-HAP nach dem Lauf, sodass die installierte App verfügbar bleibt.

Um den ArkTS-Host aus den Vorlagen zu kompilieren und die `id` der App als Bundle-Namen zu verwenden, legen Sie `hvigorw` in `PATH` und setzen Sie `OHOS_BASE_SDK_HOME` auf ein OpenHarmony SDK mit API 26 (`26.0.0`), der Compile- und Target-SDK-Version der Vorlagen. `build.harmonyos_bundles` wählt `auto` (Standard), `exact` (erfordert das SDK) oder `padded` (füllt die ID auf die feste Länge des eingecheckten Hosts auf und benötigt kein SDK). Zielplattform-Tests nutzen dieselbe Einstellung und geben aus, welchen Host sie paketiert haben. `harmonyos.permissions` listet die `ohos.permission`-Namen auf, die die App anfordert, wie `MICROPHONE` und `CAMERA`, und `widget.title` bestimmt, was ihre Startbildschirm-Karte anzeigt.

HarmonyOS befindet sich in der Vorschau. Emulatoren können unsignierte HAPs installieren. [Die Architekturhinweise](https://github.com/nsgo-dev/nsgo/blob/main/docs/architecture/harmonyos.md) führen die ArkUI-Funktionen auf, die die Vorschau darstellt.

## Signierte HAPs

Setzen Sie `harmonyos.signing`, um eine HAP mit Ihren AppGallery-Connect-Materialien zu signieren. Eine direkte Installation auf einem Huawei-Telefon erfordert ein Debug-Zertifikat und ein Profil für dieses Gerät. Verwenden Sie für die Verteilung die Release-Materialien. [Huawei-Signierungsanleitung](https://developer.huawei.com/consumer/en/doc/harmonyos-guides-V2/command-line-building-app-hap-hvigor-0000001553061909-V2/)

```yaml
harmonyos:
  signing:
    keystore: signing/app.p12
    key_alias: app
    certificate: signing/app.cer
    profile: signing/app.p7b
```

Pfade sind relativ zu `nsgo.yaml`. Setzen Sie `NSGO_HARMONY_KEYSTORE_PASSWORD` und `NSGO_HARMONY_KEY_PASSWORD` in der Umgebung. Das Signieren nutzt `hap-sign-tool.jar` aus dem SDK sowie Java aus `JAVA_HOME` oder `PATH`. Der Build behält die exakte `id` der App bei, um dem Profil zu entsprechen, weshalb das Signieren auch im `auto`-Modus das SDK und `hvigorw` benötigt. `go tool nsgo doctor`, ausgeführt im App-Verzeichnis, prüft die Signaturkonfiguration und den Profil-Bundle-Namen ohne Passwörter. `build -run` übergibt `hdc` die signierte HAP.
