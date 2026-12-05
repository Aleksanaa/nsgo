---
title: Tiendas de apps
description: Compila paquetes de tienda, publica en Google Play y App Store Connect, escribe las fichas, y distribuye paquetes de recursos y depots de Steam.
group: Compilación y publicación
order: 85
---

## Paquetes de tienda

`-channel store` (o `updates.channel: store`) compila paquetes para las tiendas, que se encargan de las actualizaciones, en lugar de instaladores:

| Objetivo | Paquete |
| --- | --- |
| macOS | Un `.pkg` en sandbox para la Mac App Store |
| Windows | Un `.msix` para Microsoft Store, que lo firma |
| Linux | Un `.flatpak`, más un manifiesto para Flathub |
| Android | Un App Bundle `.aab` para Google Play, firmado con tu clave de subida |

Cada tienda necesita algunos ajustes:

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

- Google Play exige la API 36, que es la predeterminada.
- Firma el paquete de Mac con `sign.macos_profile`. Con widgets, añade un `sign.widgets_profile` de macOS que comparta `apple.app_group`.
- `-target macos` escribe un único `.pkg` universal; `-target android_arm64,android_x64` un único `.aab` universal.
- Sube el `.msix` en Partner Center y el `.aab` en Play Console, o publica como se indica abajo. Envía `flatpak/<id>.yml` a Flathub.

## Publicar en Google Play

Da a una cuenta de servicio acceso de publicación en Play Console ([configuración](https://developers.google.com/android-publisher/getting_started)) y luego:

```sh
nsgo build -target android -channel store
nsgo publish -target android -track internal
```

- Las credenciales vienen de `NSGO_PLAY_SERVICE_ACCOUNT`, un archivo de clave o su JSON; si no, de las credenciales predeterminadas de aplicación de Google, como Workload Identity Federation en CI.
- `-track` es `internal`, `production` o una prueba cerrada.
- `-rollout 0.1` empieza un lanzamiento escalonado:

```sh
nsgo publish -target android -track production -rollout 0.1 \
  -release-name "1.4" -in-app-update-priority 3
```

Gestiona el lanzamiento después sin volver a subir:

```sh
nsgo publish -target android -track production -rollout-action increase -rollout 0.25
nsgo publish -target android -track production -rollout-action halt
nsgo publish -target android -track production -rollout-action resume
nsgo publish -target android -track production -rollout-action complete
```

## Fichas de tienda

Guarda títulos, descripciones, notas de versión y capturas en el repositorio, bajo `store/`:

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

`-dry-run` comprueba longitudes, idiomas y medios sin subir. App Store Connect usa `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` y `NSGO_APP_STORE_ISSUER`, o la clave de notarización.

### Cumplimiento de las tiendas

Registra los cuestionarios de cada tienda; una compilación de tienda te recuerda los que siguen en `false`:

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Completa las respuestas de Apple sobre [clasificación por edades](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating), [privacidad](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) y [cifrado](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation), la [Seguridad de los datos](https://support.google.com/googleplay/android-developer/answer/10787469) de Google y la [Encuesta de contenido](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) de Steam. `apple.info.ITSAppUsesNonExemptEncryption` responde a la pregunta de cifrado en la compilación.

## App Store Connect

Firma una IPA de iOS con un perfil de App Store, o un `.pkg` de macOS con tu identidad de instalador, y súbelo:

```sh
nsgo publish ios path/to/Hello.ipa
nsgo publish macos path/to/Hello.pkg
```

La herramienta comprueba el número de compilación e informa del procesamiento para TestFlight. Sube `build_number` en cada subida. Envía a revisión en App Store Connect.

Conviene saber:

- Cada paquete de Apple lleva un manifiesto de privacidad; `apple.privacy` añade las declaraciones de tu app.
- Los efectos de borde del desplazamiento y algunos desenfoques de fondo usan APIs privadas de Core Animation, como los controles de Apple; la revisión podría objetar.
- `apple.multiple_scenes: true` permite a los usuarios de iPad abrir varias ventanas de la app.

## Paquetes de recursos de tienda

Los recursos grandes pueden descargarse aparte de la app base, en Android e iOS:

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

- `install-time` llega con la app; `fast-follow` justo después.
- Léelos desde una goroutine con `mobile.AssetPackReady` y `mobile.OpenAssetPackFile`.
- iOS necesita Xcode 26, un App Group y `sign.asset_packs_profile`; sube los archivos `.aar` con la IPA ([guía de Apple](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)).

## Depots de Steam

```sh
nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Sube cada carpeta `dist/<name>-<version>-<target>` a su depot. Steam se encarga de las actualizaciones. Los depots de Linux x64 traen GTK 4 para el Steam Linux Runtime; deja `nsgo-gtk/` junto al lanzador. Para probar en local, pon `steam: {app_id: 480}` con tu App ID.
