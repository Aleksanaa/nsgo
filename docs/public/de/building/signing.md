---
title: Signieren und Notarisieren
description: Pakete für jede Plattform signieren, Windows-Downloads signieren und Mac-Apps notarisieren.
group: Erstellen und veröffentlichen
order: 84
---

## Signieren

Nenne deine Signierdateien in `nsgo.yaml`:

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

- Passwörter kommen aus der Umgebung: `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD` und `NSGO_CERTIFICATE_PASSWORD`.
- `-team` signiert einen iPhone-Build; `-profile`, `-macos-profile` und die anderen `-…-profile`-Flags überschreiben die Profile.
- Eine Apple-Watch-App baut als reine Watch-IPA; gib der Watch-App mit `sign.watch_profile` ein eigenes Profil oder nutze ein Wildcard-Profil.

## Windows-Pakete signieren

`sign.certificate`, eine `.pfx`, signiert die ausführbare Datei, ihre Bibliotheken, den Installer und das MSIX. Das Signieren läuft in Go, also signiert ein Mac Windows-Builds ohne Windows-SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

Ein Zertifikat auf einem Hardware-Token oder Cloud-Dienst signiert über deinen eigenen Befehl, wobei `%1` die Datei ist:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

Signieren belegt den Herausgeber; [SmartScreen-Reputation](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) baut sich getrennt auf.

## Notarisieren

Notarisierte Mac-Apps öffnen sich ohne die Warnung von Gatekeeper. Speichere deine Zugangsdaten einmal:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Dann signiere mit einer Developer ID und nenne sie:

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` signiert mit der gehärteten Laufzeit, reicht das Disk-Image ein, wartet einige Minuten und heftet das Ticket an. In CI setze stattdessen `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` und `NSGO_NOTARY_ISSUER` aus einem App-Store-Connect-API-Schlüssel. Nutzungsbeschreibungen in `apple.info`, etwa die des Mikrofons, fügen die Entitlements hinzu, die die gehärtete Laufzeit braucht.
