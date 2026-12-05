---
title: Stores d'applications
description: Compiler des paquets de store, publier sur Google Play et App Store Connect, écrire les fiches, et livrer des packs de ressources et des dépôts Steam.
group: Compilation et publication
order: 85
---

## Paquets de store

`-channel store` (ou `updates.channel: store`) compile des paquets pour les stores, qui gèrent les mises à jour, au lieu d'installeurs :

| Cible | Paquet |
| --- | --- |
| macOS | Un `.pkg` en bac à sable pour le Mac App Store |
| Windows | Un `.msix` pour le Microsoft Store, qui le signe |
| Linux | Un `.flatpak`, plus un manifeste pour Flathub |
| Android | Un App Bundle `.aab` pour Google Play, signé avec votre clé de téléversement |

Chaque store demande quelques réglages :

```yaml
macos:
  category: public.app-category.productivity  # LSApplicationCategoryType, which the Mac App Store requires
  # entitlements: { com.apple.security.files.downloads.read-write: true }  # beyond the network, the files the user picks and what apple.info explains
windows:
  store:                               # as Partner Center's Product identity lists them
    identity: 12345Example.Hello
    publisher: CN=00000000-0000-0000-0000-000000000000
    publisher_name: Example
  # device_capabilities: [microphone, webcam]  # the devices the app uses, which Windows asks the user for
linux:
  summary: Says hello                  # one line for software centers
  license: MIT                         # an SPDX expression; LicenseRef-proprietary by default
  # flatpak_runtime: "51"              # GNOME's runtime version
android:
  target_sdk: 36                       # the targetSdkVersion Google Play requires
sign:
  macos_profile: assets/MacAppStore.provisionprofile  # the Mac App Store's profile
  # installer: "3rd Party Mac Developer Installer: Example (ABCDE12345)"  # by default the keychain's of the profile's team
```

- Google Play exige l'API 36, la valeur par défaut.
- Signez le paquet Mac avec `sign.macos_profile`. Avec des widgets, ajoutez un `sign.widgets_profile` macOS partageant `apple.app_group`.
- `-target macos` écrit un `.pkg` universel ; `-target android_arm64,android_x64` un `.aab` universel.
- Téléversez le `.msix` dans Partner Center et le `.aab` dans la Play Console, ou publiez comme ci-dessous. Soumettez `flatpak/<id>.yml` à Flathub.

## Publier sur Google Play

Donnez à un compte de service l'accès aux versions dans la Play Console ([configuration](https://developers.google.com/android-publisher/getting_started)), puis :

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- Les identifiants viennent de `NSGO_PLAY_SERVICE_ACCOUNT`, un fichier de clé ou son JSON, sinon des Application Default Credentials de Google, comme Workload Identity Federation en CI.
- `-track` vaut `internal`, `production` ou un test fermé.
- `-rollout 0.1` démarre un déploiement progressif :

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

Gérez le déploiement plus tard sans téléverser de nouveau :

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## Fiches des stores

Gardez titres, descriptions, notes de version et captures d'écran dans le dépôt, sous `store/` :

```text
store/
  listing.yaml              # version: 1, default_locale, app_store and google_play settings
  en-US/
    listing.yaml            # version: 1, title, subtitle, short_description, keywords, URLs, media
    description.md          # full description (optional file in place of YAML description)
    release_notes.md        # what's new (optional file in place of YAML release_notes)
    promotional_text.md     # App Store promotional text (optional file)
    screenshots/
  zh-Hans/
    listing.yaml
    description.md
    release_notes.md
    screenshots/
```

```sh
nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
nsgo publish -store play -track production -version-code 10400
```

`-dry-run` vérifie longueurs, langues et médias sans téléverser. App Store Connect utilise `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` et `NSGO_APP_STORE_ISSUER`, ou la clé de notarisation.

### Conformité des stores

Suivez les questionnaires de chaque store ; une compilation de store vous rappelle ceux encore à `false` :

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Remplissez les réponses d'Apple sur la [classification par âge](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), la [confidentialité](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) et le [chiffrement](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation), la [Sécurité des données](https://support.google.com/googleplay/android-developer/answer/10787469) de Google et le [Content Survey](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) de Steam. `apple.info.ITSAppUsesNonExemptEncryption` répond à la question du chiffrement dans la compilation.

## App Store Connect

Signez un IPA iOS avec un profil App Store, ou un `.pkg` macOS avec votre identité d'installeur, puis téléversez :

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

L'outil vérifie le numéro de build et rapporte le traitement pour TestFlight. Augmentez `build_number` à chaque téléversement. Soumettez à la revue dans App Store Connect.

Bon à savoir :

- Chaque bundle Apple porte un manifeste de confidentialité ; `apple.privacy` ajoute les déclarations de votre application.
- Les effets de bord de défilement et certains flous d'arrière-plan utilisent des API privées de Core Animation, comme les contrôles d'Apple ; la revue de l'App Store pourrait s'y opposer.
- `apple.multiple_scenes: true` permet aux utilisateurs d'iPad d'ouvrir plusieurs fenêtres de l'application.

## Packs de ressources des stores

Les grosses ressources peuvent se télécharger séparément de l'application de base, sur Android et iOS :

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` arrive avec l'application ; `fast-follow` juste après.
- Lisez-les depuis une goroutine avec `mobile.AssetPackReady` et `mobile.OpenAssetPackFile`.
- iOS demande Xcode 26, un App Group et `sign.asset_packs_profile` ; téléversez les fichiers `.aar` avec l'IPA ([guide d'Apple](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Dépôts Steam

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Téléversez chaque dossier `dist/<name>-<version>-<target>` dans son dépôt. Steam gère les mises à jour. Les dépôts Linux x64 apportent GTK 4 pour le Steam Linux Runtime ; gardez `nsgo-gtk/` à côté du lanceur. Pour les tests locaux, fixez `steam: {app_id: 480}` avec votre App ID.
