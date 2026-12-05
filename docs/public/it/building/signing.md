---
title: Firma e notarizzazione
description: Firma i pacchetti per ogni piattaforma, firma i download Windows e notarizza le app Mac.
group: Compilazione e rilascio
order: 84
---

## Firma

Indica i tuoi file di firma in `nsgo.yaml`:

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

- Le password vengono dall'ambiente: `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD` e `NSGO_CERTIFICATE_PASSWORD`.
- `-team` firma una build per iPhone; `-profile`, `-macos-profile` e le altre opzioni `-…-profile` sostituiscono i profili.
- Un'app Apple Watch si compila come IPA solo per l'orologio; dai all'app dell'orologio il suo profilo con `sign.watch_profile`, o usa un profilo jolly.

## Firmare i pacchetti Windows

`sign.certificate`, un `.pfx`, firma l'eseguibile, le sue librerie, l'installer e l'MSIX. La firma gira in Go, quindi un Mac firma le build Windows senza il Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

Un certificato su un token hardware o un servizio cloud firma tramite un tuo comando, dove `%1` è il file:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

La firma prova l'editore; la [reputazione SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) si costruisce a parte.

## Notarizzare

Le app Mac notarizzate si aprono senza l'avviso di Gatekeeper. Salva le credenziali una volta:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Poi firma con un Developer ID e indicale:

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` firma con il runtime rafforzato, invia l'immagine disco, attende qualche minuto e allega il ticket. In CI, imposta invece `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` e `NSGO_NOTARY_ISSUER` da una chiave API di App Store Connect. Le descrizioni d'uso in `apple.info`, come quella del microfono, aggiungono gli entitlement di cui ha bisogno il runtime rafforzato.
