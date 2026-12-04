---
title: Boutiques d’apps
description: Compiler des paquets pour les boutiques, publier sur Google Play et App Store Connect, rédiger les fiches et livrer des packs de ressources et des dépôts Steam.
group: Compilation et publication
order: 35
---

`-channel store`, ou `updates.channel: store`, compile les cibles de bureau et Android pour leurs boutiques, qui se chargent des mises à jour, à la place des installateurs et scripts d'installation :

| Cible | Paquet de boutique |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.pkg` pour le Mac App Store : l'application dans le bac à sable (*App Sandbox*), signée avec l'identité du profil de provisionnement et empaquetée avec l'identité d'installateur de votre équipe |
| Windows | `<name>-<version>-windows-<arch>.msix` pour le Microsoft Store, qui le signe lors de la publication |
| Linux | `<name>-<version>-linux-<arch>.flatpak` installable, plus un `.tar.gz` contenant AppStream et `flatpak/<id>.yml` pour Flathub ou `flatpak-builder` sur le runtime de GNOME |
| Android | `<name>-<version>-android-<arch>.aab`, un App Bundle pour Google Play signé avec `sign.keystore`, la clé d'envoi (*upload key*) |

Le MSIX lit le nom d'affichage de chaque langue depuis `appName` dans les catalogues, en se repliant sur la langue source. Ses logos Démarrer, barre des tâches et Store incluent les variantes 100 %, 125 %, 150 %, 200 % et 400 %. L'outil génère leur index de ressources sous macOS ; aucun SDK Windows n'est requis.

`-target macos` sélectionne les deux architectures macOS sur le canal store et produit un unique `<name>-<version>-macos-universal.pkg`, tout comme `-target macos_universal`. Sélectionnez `-target android_arm64,android_x64` pour obtenir un unique `<name>-<version>-android-universal.aab` contenant `arm64-v8a` et `x86_64`. La tranche `x86_64` nécessite un NDK Android.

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

Le runtime cible l'API 36 lorsque `android.target_sdk` n'est pas défini. Une compilation d'Android App Bundle échoue en dessous de l'API 36, exigée par [Google Play](https://support.google.com/googleplay/android-developer/answer/11926878) pour les nouvelles applications mobiles et mises à jour à compter du 31 août 2026. Une compilation d'APK autonome émet un avertissement et continue.

Définissez `sign.macos_profile` pour signer le paquet Mac en vue de son téléversement. Sans widgets, le paquet non signé s'exécute tout de même dans le bac à sable, ce qui permet de tester l'accès au conteneur de l'application, au réseau et aux fichiers sélectionnés par l'utilisateur. Une compilation de boutique avec widgets exige à la fois `sign.macos_profile` pour `<id>` et un `sign.widgets_profile` macOS pour `<id>.widgets`, issus de la même équipe et accordant `apple.app_group` (`group.<id>` par défaut). Les deux paquets utilisent ce conteneur partagé ; aucune exception de répertoire personnel n'est ajoutée. `-installers=false` conserve le bac à sable et les signatures de profil tout en omettant le `.pkg` et son identité d'installateur. Téléversez le `.msix` dans Partner Center et le `.aab` dans Play Console. Soumettez `flatpak/<id>.yml` à Flathub une fois que la publication contient les archives qu'il nomme. `flatpak-builder` le compile aussi localement. Installez un paquet avec `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak` ; le runtime GNOME correspondant doit être installé ou disponible depuis un dépôt configuré. Les compilations produisent le paquet en Go sans chaîne d'outils Linux. Les paquets de boutique utilisent une icône transparente en l'absence d'illustration et `Utility` lorsque `linux.categories` n'est pas défini. Pour une installation hors Store, définissez [`sign.certificate`](signing.md#signer-les-paquets-windows) afin de signer le MSIX ; le sujet de son certificat doit correspondre à `windows.store.publisher`, et la machine destinataire doit faire confiance au certificat. Sans paramètres de signature, le Store signe le paquet téléversé.

## Publier sur Google Play

Activez l'API Google Play Developer et accordez à un compte de service l'autorisation de publier l'application sur le canal (*track*) choisi. Définissez `NSGO_PLAY_SERVICE_ACCOUNT` sur la clé JSON du compte ou sur le chemin de son fichier de clé. [Configuration de l'API Google Play](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

La commande trouve l'App Bundle correspondant à la version du projet dans `build.output/releases`. Passez un chemin `.aab` après les drapeaux pour sélectionner un fichier lorsqu'il existe plusieurs compilations. Utilisez `internal`, `production`, ou l'identifiant de canal d'un test fermé. La commande lit le nom du paquet et le code de version depuis le bundle, exige un code supérieur à toute version déjà sur ce canal, puis téléverse le bundle et valide la publication.

## Fiches de boutique

Les métadonnées des boutiques (titres, sous-titres, descriptions, mots-clés, notes de version, URL, captures d'écran et aperçus) résident dans le dépôt sous forme de fichiers texte YAML et Markdown dans `store/` (ou `store.dir` dans `nsgo.yaml`) :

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

Les deux fichiers `listing.yaml` exigent `version: 1` et refusent les clés inconnues. Les répertoires de locales canoniques tels que `zh-Hans` correspondent automatiquement au code de chaque boutique (`zh-Hans` sur App Store Connect, `zh-CN` sur Google Play), sauf surcharge par boutique avec `app_store.locale` ou `google_play.locale`.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

La validation s'exécute avant de lire les identifiants ou d'effectuer la moindre requête HTTP, en vérifiant les champs obligatoires, les codes de locale, les schémas d'URL, les fichiers et quantités de médias (jusqu'à 10 captures d'écran et 3 aperçus par type d'écran App Store ; jusqu'à 8 captures d'écran par type d'image Google Play), ainsi que les limites de caractères (App Store : titre 30, sous-titre 30, mots-clés 100, texte promotionnel 170, description 4000, notes de version 4000 ; Google Play : titre 30, description courte 80, description 4000, notes de version 500).

Les identifiants de téléversement proviennent uniquement de l'environnement : `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` et `NSGO_APP_STORE_ISSUER` (avec repli sur la clé de notarisation `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` et `NSGO_NOTARY_ISSUER`) pour App Store Connect, et `NSGO_PLAY_SERVICE_ACCOUNT` (chemin de fichier JSON du compte de service ou texte JSON) pour Google Play.

### Conformité des boutiques

Utilisez `nsgo.yaml` pour suivre l'état de chaque questionnaire de publication.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Passez une entrée à `true` après avoir rempli son questionnaire. Une compilation correspondante `-channel store` ou `-channel steam` vous rappelle les entrées réglées sur `false`. Omettez toute entrée que vous ne suivez pas dans le YAML.

- Remplissez le [questionnaire de classification par âge](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating) et les [informations de confidentialité de l'app](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) dans App Store Connect.
- Pour le [questionnaire sur le chiffrement](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation) d'Apple, définissez `apple.info.ITSAppUsesNonExemptEncryption` sur la réponse de votre application sous forme de booléen YAML. Si Apple envoie un code d'approbation, placez-le dans `apple.info.ITSEncryptionExportComplianceCode` sous forme de chaîne. Vous pouvez omettre ces clés et répondre lors du téléversement. Les compilations boutique Apple vérifient les types de ces clés ainsi que la structure du manifeste de confidentialité du paquet.
- Remplissez la section [Sécurité des données](https://support.google.com/googleplay/android-developer/answer/10787469) dans la Play Console. Les applications distribuées exclusivement sur le canal de test interne en sont exemptées.
- Remplissez l'[enquête sur le contenu](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) dans Steamworks avant de soumettre le jeu pour examen.

## App Store Connect

Créez une application dans App Store Connect et signez un IPA pour appareil iOS avec un profil de distribution App Store ou un PKG de boutique macOS avec l'identité d'installateur de votre équipe. Sur un Mac avec Xcode, définissez `NSGO_APP_STORE_KEY` sur le fichier `.p8` de la clé d'équipe App Store Connect ou son contenu, `NSGO_APP_STORE_KEY_ID` sur son ID de clé et `NSGO_APP_STORE_ISSUER` sur son ID d'émetteur ; sans eux, la clé de notarisation (`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`) est utilisée, comme pour les fiches de boutique. Accordez à cette clé l'accès à l'application et l'autorisation de téléverser des builds.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

L'outil vérifie le numéro de build du paquet avant de le téléverser, puis rapporte le résultat du traitement d'Apple pour TestFlight. Incrémentez `build_number` pour l'envoi suivant. Les numéros de build macOS doivent croître sur l'ensemble des versions de l'application, tandis qu'iOS peut repartir de zéro pour une nouvelle version. Soumettez séparément un build traité pour l'examen de l'App Store dans App Store Connect. [Guide de distribution d'Apple](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

Sur macOS et iOS, les effets de bord d'une vue défilante (`Scroll.EdgeEffects`), les flous d'arrière-plan macOS sans `IOS.BackdropMaterial` et les filtres de couleur d'arrière-plan (seuls, ou par-dessus un flou sans `IOS.BackdropMaterial`) dessinent via les classes privées `CABackdropLayer` et `CAFilter` de Core Animation, comme le font les matériaux et effets de bord propres à AppKit et UIKit, car aucune API publique ne floute selon un rayon, ne fait varier un flou sur une vue ou n'applique une matrice de couleurs en arrière-plan. L'examen de l'App Store peut rejeter les applications utilisant des API privées : NSGo ne les appelle que pour les vues défilantes avec barres de bord et ces filtres d'arrière-plan, mais chaque compilation macOS et iOS contient leurs noms.

Chaque paquet Apple produit par `build` — l'application, son extension de widgets, son App Clip, son application Apple Watch et un framework `-dynamic` `-embed` — embarque un manifeste de confidentialité, `PrivacyInfo.xcprivacy`, déclarant les API à motif requis utilisées par NSGo et le runtime Go : préférences utilisateur (`CA92.1`), horodatages de fichiers (`C617.1`) et heure de démarrage système (`35F9.1`). `apple.privacy` ajoute ceux propres à l'application : `accessed_apis`, les motifs de chaque catégorie, `tracking`, `tracking_domains` et `collected_data`, entrées de `NSPrivacyCollectedDataTypes` telles que nommées par Apple ; un fichier `PrivacyInfo.xcprivacy` dans `resources/` y est fusionné plutôt que remplacé.

Le `Info.plist` de chaque paquet iOS, tvOS et watchOS produit par `build` pour des appareils — celui de l'application, de son extension de widgets et de son App Clip — comporte les clés SDK et Xcode `DT` vérifiées par App Store Connect, lues depuis le Xcode qui compile, ainsi que `UIRequiredDeviceCapabilities: [arm64]` ; les paquets pour simulateur les omettent, et toute clé définie par `apple.info` conserve sa valeur. `apple.multiple_scenes: true` active `UIApplicationSupportsMultipleScenes` dans le manifeste de scène d'une application iOS, qui vaut `false` par défaut : sur un iPad, l'utilisateur peut alors ouvrir plusieurs fenêtres de l'application, chacune affichant de nouveau la vue principale avec son propre état ainsi que les signaux et le stockage partagés de l'application, jusqu'à ce que l'utilisateur la ferme.

## Packs d'actifs de boutique

Déclarez les répertoires d'actifs volumineux dans `mobile.asset_packs`. Les fichiers contenus dans ces répertoires sont livrés séparément de l'Android App Bundle de base et de l'application iOS. Les noms de packs commencent par une lettre minuscule et peuvent contenir des lettres minuscules, des chiffres et des tirets bas (`_`).

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Compilez les packs Android avec `go tool nsgo build -channel store -target android_arm64`. Utilisez `bundletool build-apks --local-testing` et `bundletool install-apks` pour tester le bundle sur un appareil. NSGo ouvre les packs `install-time` installés. Les modules `fast-follow` sont inclus pour la livraison via Play, et la lecture de ces packs depuis le SDK Play Asset Delivery reste à venir.

Sur iOS, `go tool nsgo build -target ios` associe `install-time` à la politique `essential` d'Apple et `fast-follow` à `prefetch`, tant à la première installation que lors des mises à jour. Xcode 26 ou ultérieur compile le téléchargeur Background Assets. Utilisez un `apple.app_group` partagé ou `group.<id>` par défaut. Le `sign.profile` de l'application et le `sign.asset_packs_profile` de l'extension `<id>.assetdownloader` doivent tous deux disposer de ce groupe. Téléversez les fichiers `.aar` depuis `dist/releases` aux côtés de l'IPA à l'aide du flux d'envoi de packs d'actifs d'App Store Connect. [Création de packs d'actifs gérés](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

Depuis une goroutine, appelez `mobile.AssetPackReady(ctx, "levels")` pour vérifier la disponibilité et `mobile.OpenAssetPackFile("levels", "intro.map")` pour ouvrir un fichier relatif au répertoire déclaré. Fermez le lecteur retourné après utilisation. [Tester les packs d'actifs Apple localement](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Dépôts Steam

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Définissez `updates.channel: steam` pour utiliser ce canal par défaut. Sélectionnez les cibles macOS, Windows et Linux. Téléversez chaque répertoire `dist/<name>-<version>-<target>` vers son dépôt Steam, en utilisant le bundle d'application sous macOS, l'exécutable sous Windows et Linux arm64, et `steam-launch.sh` sous Linux x64 comme option de lancement. Steam gère les mises à jour. Les répertoires ne contiennent ni installateurs, ni programme de mise à jour automatique, ni `steam_appid.txt`.

Les dépôts Linux x64 incluent GTK 4 et ses dépendances pour Steam Linux Runtime 3.0 et 4.0. Le lanceur ne les utilise que lorsque le système ne dispose pas de GTK 4.14 ou plus récent. Conservez `nsgo-gtk/` à côté du lanceur : son dossier `licenses/` contient les licences des bibliothèques, les sources à partir desquelles elles ont été compilées et le script de compilation, ce qu'exige la LGPL pour GLib, Pango et GTK. Linux arm64 nécessite GTK 4 disponible dans son environnement d'exécution.

Pour tester localement hors du client Steam, définissez `steam: {app_id: 480}` dans `nsgo.yaml`, en remplaçant 480 par votre App ID Steamworks. `go tool nsgo dev` écrit l'ID dans `steam_appid.txt` au sein de son répertoire de compilation natif et lance l'application avec ce répertoire comme répertoire de travail. [API Steamworks](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
