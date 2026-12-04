---
title: Signieren und Notarisieren
description: Pakete für jede Plattform signieren, Windows-Downloads mit Authenticode signieren und Mac-Apps notarisieren.
group: Erstellen und veröffentlichen
order: 34
---

```yaml
sign:
  identity: "Apple Development: you@example.com (ABCDE12345)"  # signs the macOS app, else ad hoc
  profile: assets/AppStore.mobileprovision  # signs the IPA
  keystore: assets/release.p12              # signs APKs, with key_alias
  certificate: assets/codesign.pfx          # signs the Windows app and its installer
  # widgets_profile: assets/Widgets.mobileprovision  # the iOS extension's profile; use a macOS profile for a Mac App Store build
  # share_profile: assets/Share.mobileprovision      # signs the IPA's share extension
  # clip_profile: assets/Clip.mobileprovision        # signs the IPA's App Clip
```

Die Passwörter des Keystores stammen aus `NSGO_KEYSTORE_PASSWORD` und `NSGO_KEY_PASSWORD`. `-team` signiert das Paket für das iPhone. `-profile`, `-widgets-profile`, `-share-profile`, `-clip-profile` und `-macos-profile` ersetzen die Provisioning-Profile der App, der Widget-Erweiterung, der Share-Erweiterung, des App Clips und des Mac App Store über die Kommandozeile. `-installer` ersetzt die Mac-Installer-Distribution-Identität.

## Windows-Pakete signieren

Authenticode identifiziert den Herausgeber eines Windows-Downloads; [SmartScreen prüft dessen Reputation separat](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). `sign.certificate`, eine `.pfx`-Datei, signiert die ausführbare Datei, den Befehlsbegleiter, die Programme und Bibliotheken aus den Ressourcen der App, den Installer samt Uninstaller sowie das für den Store-Kanal gebaute MSIX; sein Passwort stammt aus `NSGO_CERTIFICATE_PASSWORD`. Die Signaturen werden in Go genau so erstellt, wie `signtool` sie erstellt, sodass ein Mac sie ohne Windows SDK signieren kann:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

`sign.timestamp_url` verwendet standardmäßig den Server von DigiCert, und `none` lässt die Signaturen ohne Zeitstempel, wodurch sie bei Ablauf des Zertifikats ungültig werden. Ein Zertifikat auf einem Hardware-Token oder in einem Cloud-Dienst signiert stattdessen über einen eigenen Befehl, in dem `%1` die zu signierende Datei darstellt und den der Build für jede der obigen Dateien ausführt:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

`build` bricht ab, wenn der Befehl erfolgreich zurückkehrt, aber die ausführbare Datei der App, der Befehlsbegleiter, eine PE-Ressource oder die Setup-Datei ohne eingebettete Authenticode-Signatur verbleibt.

Der Uninstaller innerhalb des Installers wird vor dem Einbetten signiert, mit demselben `sign.certificate` bzw. `sign.sign_command` wie die App und das Setup. `-certificate`, `-sign-command` und `-timestamp-url` setzen diese Werte über die Kommandozeile.

## Notarisieren

Auf einem Mac heruntergeladene Apps öffnen sich ohne Gatekeeper-Warnung, sobald Apple sie notarisiert hat. Signieren Sie mit einer Developer ID und benennen Sie die Zugangsdaten, die `notarytool` in Ihrem Schlüsselbund ablegt:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` signiert dann mit Hardened Runtime, reicht das Disk-Image ein, wartet einige Minuten auf Apples Bescheid und heftet das Ticket an das Image und die App; eine Ablehnung gibt Apples Protokoll aus. In der CI treten `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` und `NSGO_NOTARY_ISSUER` – `.p8`-Datei, ID und Aussteller eines App-Store-Connect-API-Schlüssels – an die Stelle des Profils. Die Hardened Runtime verweigert Mikrofon, Kamera, Kalender und Standort, sofern die App sie nicht beansprucht – was `build` veranlasst, wenn `apple.info` `NSMicrophoneUsageDescription`, `NSCameraUsageDescription`, eine Kalender-/Erinnerungs-Nutzungsbeschreibung oder eine Standort-Nutzungsbeschreibung enthält.
