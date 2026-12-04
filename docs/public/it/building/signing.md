---
title: Firma e notarizzazione
description: Firmare i pacchetti di ogni piattaforma, firmare i download Windows con Authenticode e notarizzare le app per Mac.
group: Compilazione e rilascio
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

Le password del keystore provengono da `NSGO_KEYSTORE_PASSWORD` e `NSGO_KEY_PASSWORD`. `-team` firma il pacchetto dell'iPhone. `-profile`, `-widgets-profile`, `-share-profile`, `-clip-profile` e `-macos-profile` sostituiscono da riga di comando i profili di provisioning dell'app, dell'estensione widget, dell'estensione di condivisione, dell'App Clip e del Mac App Store. `-installer` sostituisce l'identità Mac Installer Distribution.

## Firmare i pacchetti Windows

Authenticode identifica l'editore di un download Windows; [SmartScreen ne verifica la reputazione separatamente](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). `sign.certificate`, un file `.pfx`, firma l'eseguibile, il compagno da riga di comando, i programmi e le librerie portati dalle risorse dell'app, l'installer con il proprio programma di disinstallazione e l'MSIX compilato per il canale Store; la relativa password proviene da `NSGO_CERTIFICATE_PASSWORD`. Le firme vengono generate in Go, come le genera `signtool`, così un Mac le appone senza bisogno del Windows SDK:

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

`sign.timestamp_url` ha come valore predefinito quello di DigiCert, mentre `none` lascia le firme prive di marca temporale, facendole scadere al termine del certificato. Un certificato su token hardware o su un servizio cloud firma invece tramite un comando proprio, in cui `%1` rappresenta il file da firmare e che la build esegue per ciascuno dei file sopra indicati:

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

`build` si arresta se il comando riesce ma lascia l'eseguibile dell'app, il compagno da riga di comando, una risorsa PE o l'eseguibile di installazione privi di una firma Authenticode incorporata.

Il programma di disinstallazione all'interno dell'installer viene firmato prima di essere incorporato, con lo stesso `sign.certificate` o `sign.sign_command` dell'app e del programma di installazione. `-certificate`, `-sign-command` e `-timestamp-url` impostano questi valori da riga di comando.

## Notarizzazione

Le app scaricate su un Mac si aprono senza l'avviso di Gatekeeper una volta che Apple le ha notarizzate. Firma con un Developer ID e indica le credenziali conservate da `notarytool` nel tuo portachiavi:

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` firma quindi con l'hardened runtime, invia l'immagine disco, attende il verdetto di Apple — qualche minuto — e applica il ticket sia all'immagine sia all'app; un eventuale rifiuto stampa il log di Apple. In CI, `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` e `NSGO_NOTARY_ISSUER`, ovvero file `.p8`, ID ed emittente di una chiave API App Store Connect, sostituiscono il profilo. L'hardened runtime nega microfono, fotocamera, calendari e posizione a meno che l'app non li dichiari, cosa che `build` fa quando `apple.info` contiene `NSMicrophoneUsageDescription`, `NSCameraUsageDescription`, una descrizione d'uso per calendari o promemoria oppure una descrizione d'uso per la posizione.
