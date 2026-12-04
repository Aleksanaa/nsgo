---
title: Signature et notarisation
description: Signer les paquets de chaque plateforme, signer les téléchargements Windows avec Authenticode et notariser les apps Mac.
group: Compilation et publication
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

Les mots de passe du keystore proviennent de `NSGO_KEYSTORE_PASSWORD` et `NSGO_KEY_PASSWORD`. `-team` signe le paquet iPhone. `-profile`, `-widgets-profile`, `-share-profile`, `-clip-profile` et `-macos-profile` remplacent respectivement en ligne de commande les profils de provisionnement de l'application, de l'extension de widgets, de l'extension de partage, de l'App Clip et du Mac App Store. `-installer` remplace l'identité Mac Installer Distribution.

## Signer les paquets Windows

Authenticode identifie l'éditeur d'un téléchargement Windows ; [SmartScreen vérifie sa réputation séparément](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation). `sign.certificate`, un fichier `.pfx`, signe l'exécutable, le compagnon en ligne de commande, les programmes et bibliothèques apportés par les ressources de l'application, l'installateur avec son désinstallateur, ainsi que le MSIX compilé pour le canal Store ; son mot de passe provient de `NSGO_CERTIFICATE_PASSWORD`. Les signatures sont effectuées en Go, comme les produit `signtool`, afin qu'un Mac les signe sans le SDK Windows :

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

`sign.timestamp_url` utilise par défaut celui de DigiCert, et `none` laisse les signatures sans horodatage, ce qui entraîne leur expiration en même temps que le certificat. Un certificat stocké sur un jeton matériel ou dans un service cloud signe à la place via une commande dédiée, dans laquelle `%1` représente le fichier à signer et que la compilation exécute pour chacun des fichiers ci-dessus :

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

`build` s'arrête si la commande réussit mais laisse l'exécutable de l'application, le compagnon de commande, une ressource PE ou l'exécutable d'installation sans signature Authenticode intégrée.

Le désinstallateur intégré à l'installateur est signé avant d'y être incorporé, avec le même `sign.certificate` ou `sign.sign_command` que l'application et l'installateur. `-certificate`, `-sign-command` et `-timestamp-url` les définissent depuis la ligne de commande.

## Notariser

Les applications téléchargées sur Mac s'ouvrent sans l'avertissement de Gatekeeper une fois qu'Apple les a notarisées. Signez avec un Developer ID et indiquez le nom des identifiants conservés par `notarytool` dans votre trousseau :

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` signe alors avec le runtime renforcé, soumet l'image disque, attend le verdict d'Apple — quelques minutes — et agrafe le ticket à l'image et à l'application ; un rejet affiche le journal d'Apple. En CI, `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` et `NSGO_NOTARY_ISSUER` — le fichier `.p8`, l'ID et l'émetteur d'une clé API App Store Connect — remplacent le profil. Le runtime renforcé interdit l'accès au microphone, à la caméra, aux calendriers et à la localisation à moins que l'application ne les déclare, ce que fait `build` lorsque `apple.info` contient `NSMicrophoneUsageDescription`, `NSCameraUsageDescription`, une description d'utilisation des calendriers ou rappels, ou une description d'utilisation de la localisation.
