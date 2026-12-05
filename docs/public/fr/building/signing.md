---
title: Signature et notarisation
description: Signer les paquets pour chaque plateforme, signer les téléchargements Windows et notariser les applications Mac.
group: Compilation et publication
order: 84
---

## Signature

Nommez vos fichiers de signature dans `nsgo.yaml` :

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

- Les mots de passe viennent de l'environnement : `NSGO_KEYSTORE_PASSWORD`, `NSGO_KEY_PASSWORD` et `NSGO_CERTIFICATE_PASSWORD`.
- `-team` signe une compilation iPhone ; `-profile`, `-macos-profile` et les autres options `-…-profile` remplacent les profils.
- Une application Apple Watch se compile en IPA réservé à la montre ; donnez à l'application de la montre son propre profil avec `sign.watch_profile`, ou utilisez un profil générique.

## Signer les paquets Windows

`sign.certificate`, un `.pfx`, signe l'exécutable, ses bibliothèques, l'installeur et le MSIX. La signature tourne en Go, donc un Mac signe les compilations Windows sans le SDK Windows :

```yaml
sign:
  certificate: assets/codesign.pfx
  timestamp_url: http://timestamp.digicert.com  # the RFC 3161 server that timestamps them
```

Un certificat sur un jeton matériel ou un service cloud signe via votre propre commande, où `%1` est le fichier :

```yaml
sign:
  sign_command: "signtool sign /fd sha256 /tr http://timestamp.digicert.com /td sha256 /a %1"
```

La signature prouve l'éditeur ; la [réputation SmartScreen](https://learn.microsoft.com/windows/apps/package-and-deploy/smartscreen-reputation) se construit à part.

## Notariser

Les applications Mac notarisées s'ouvrent sans l'avertissement de Gatekeeper. Enregistrez vos identifiants une fois :

```sh
xcrun notarytool store-credentials hello --apple-id you@example.com --team-id ABCDE12345
```

Puis signez avec un Developer ID et nommez-les :

```yaml
sign:
  identity: "Developer ID Application: Example Inc (ABCDE12345)"
  notarize: hello   # the keychain profile above; or -notarize hello
```

`build` signe avec le runtime renforcé, soumet l'image disque, attend quelques minutes et agrafe le ticket. En CI, fixez plutôt `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` et `NSGO_NOTARY_ISSUER` à partir d'une clé d'API App Store Connect. Les descriptions d'usage dans `apple.info`, comme celle du micro, ajoutent les entitlements dont le runtime renforcé a besoin.
