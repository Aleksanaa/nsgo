---
title: Tiendas de apps
description: Compila paquetes para las tiendas, publica en Google Play y App Store Connect, escribe las fichas de tienda y distribuye paquetes de recursos y depots de Steam.
group: Compilación y publicación
order: 35
---

`-channel store`, o `updates.channel: store`, compila los destinos de escritorio y Android para sus tiendas, que son quienes los actualizan, en lugar de los instaladores y scripts de instalación:

| Destino | Paquete de tienda |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.pkg` para el Mac App Store: la aplicación en la App Sandbox, firmada con la identidad del perfil de aprovisionamiento y empaquetada con la identidad de instalador de tu equipo |
| Windows | `<name>-<version>-windows-<arch>.msix` para Microsoft Store, que lo firma al publicarlo |
| Linux | `<name>-<version>-linux-<arch>.flatpak` instalable, además de un `.tar.gz` con AppStream y `flatpak/<id>.yml` para Flathub o flatpak-builder sobre el entorno de ejecución de GNOME |
| Android | `<name>-<version>-android-<arch>.aab`, un App Bundle para Google Play firmado con `sign.keystore`, la clave de subida |

El MSIX lee el nombre visible de cada idioma del campo `appName` de los catálogos, recurriendo al idioma de origen. Sus logotipos de Inicio, barra de tareas y Tienda incluyen variantes al 100 %, 125 %, 150 %, 200 % y 400 %. La herramienta escribe su índice de recursos en macOS; no se necesita el SDK de Windows.

`-target macos` selecciona ambas arquitecturas de macOS en el canal de tienda y genera un único `<name>-<version>-macos-universal.pkg`, al igual que `-target macos_universal`. Selecciona `-target android_arm64,android_x64` para obtener un único `<name>-<version>-android-universal.aab` con `arm64-v8a` y `x86_64`. La porción `x86_64` requiere un Android NDK.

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

El entorno de ejecución apunta al nivel de API 36 cuando `android.target_sdk` no está configurado. La compilación de un Android App Bundle falla por debajo de la API 36, requisito que [Google Play exige](https://support.google.com/googleplay/android-developer/answer/11926878) para nuevas aplicaciones móviles y actualizaciones a partir del 31 de agosto de 2026. Una compilación de APK independiente muestra una advertencia y continúa.

Configura `sign.macos_profile` para firmar el paquete de Mac para subirlo. Sin widgets, el paquete sin firmar sigue ejecutándose en la zona aislada, lo que te permite probar el acceso al contenedor de la aplicación, a la red y a los archivos que elige el usuario. Una compilación de tienda con widgets requiere tanto `sign.macos_profile` para `<id>` como un `sign.widgets_profile` de macOS para `<id>.widgets`, del mismo equipo y que conceda `apple.app_group` (de forma predeterminada `group.<id>`). Ambos paquetes utilizan ese contenedor compartido; no se añade ninguna excepción al directorio personal. `-installers=false` conserva las firmas de la zona aislada y del perfil mientras omite el `.pkg` y su identidad de instalador. Sube el `.msix` en el Centro de partners y el `.aab` en Play Console. Envía `flatpak/<id>.yml` a Flathub una vez que el lanzamiento contenga los archivos que nombra. `flatpak-builder` también lo compila localmente. Instala un paquete con `flatpak install --user ./<name>-<version>-linux-<arch>.flatpak`; el entorno de ejecución correspondiente de GNOME debe estar instalado o disponible en un remoto configurado. Las compilaciones generan el paquete en Go sin cadena de herramientas de Linux. Los paquetes de tienda usan un icono transparente cuando falta el material gráfico y `Utility` cuando `linux.categories` no está configurado. Para instalarlo fuera de la Tienda, configura [`sign.certificate`](signing.md#firmar-paquetes-de-windows) para firmar el MSIX; el sujeto de su certificado debe coincidir con `windows.store.publisher`, y la máquina receptora debe confiar en el certificado. Sin configuración de firma, la Tienda firma el paquete subido.

## Publicar en Google Play

Habilita la API de Google Play Developer y da permiso a una cuenta de servicio para publicar la aplicación en la pista elegida. Establece `NSGO_PLAY_SERVICE_ACCOUNT` con la clave JSON de la cuenta o con la ruta a su archivo de clave. [Configuración de la API de Google Play](https://developers.google.com/android-publisher/getting_started)

```sh
go tool nsgo build -target android -channel store
go tool nsgo publish -target android -track internal
```

El comando busca el App Bundle de la versión del proyecto en `build.output/releases`. Pasa una ruta `.aab` después de las marcas para elegir un archivo cuando haya varias compilaciones. Usa `internal`, `production` o el ID de pista de una prueba cerrada. El comando lee el paquete y el código de versión del bundle, exige un código superior al de cualquier lanzamiento en esa pista, y luego sube el bundle y confirma el lanzamiento.

## Fichas de tienda

Los metadatos de la tienda (títulos, subtítulos, descripciones, palabras clave, notas de la versión, URL, capturas de pantalla y vistas previas) residen en el repositorio como archivos YAML y Markdown en texto plano bajo `store/` (o `store.dir` en `nsgo.yaml`):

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

Ambos archivos `listing.yaml` exigen `version: 1` y rechazan claves desconocidas. Los directorios de configuración regional canónicos como `zh-Hans` se asignan automáticamente al código de cada tienda (`zh-Hans` en App Store Connect, `zh-CN` en Google Play) salvo que se sobrescriban por tienda con `app_store.locale` o `google_play.locale`.

```sh
go tool nsgo publish -store all -dry-run                  # validate lengths, locales and media without uploading
go tool nsgo publish -store appstore,play                 # validate and upload to App Store Connect and Google Play
go tool nsgo publish -store play -track production        # also update release notes on the named Play track
```

La validación se ejecuta antes de leer credenciales o realizar cualquier petición HTTP, comprobando campos obligatorios, códigos de idioma, esquemas de URL, archivos multimedia y cantidades (hasta 10 capturas de pantalla y 3 vistas previas por tipo de pantalla en App Store; hasta 8 capturas por tipo de imagen en Google Play), además de los límites de caracteres (App Store: título 30, subtítulo 30, palabras clave 100, texto promocional 170, descripción 4000, notas de la versión 4000; Google Play: título 30, descripción breve 80, descripción 4000, notas de la versión 500).

Las credenciales de subida proceden únicamente del entorno: `NSGO_APP_STORE_KEY`, `NSGO_APP_STORE_KEY_ID` y `NSGO_APP_STORE_ISSUER` (recurriendo a la clave de notarización `NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID` y `NSGO_NOTARY_ISSUER`) para App Store Connect, y `NSGO_PLAY_SERVICE_ACCOUNT` (ruta al archivo JSON de la cuenta de servicio o el texto JSON) para Google Play.

### Cumplimiento de tiendas

Usa `nsgo.yaml` para hacer seguimiento del estado de cada cuestionario de lanzamiento.

```yaml
compliance:
  app_store: { age_rating: false }
  google_play: { data_safety: false }
  steam: { content_survey: false }
```

Cambia una entrada a `true` tras completar su cuestionario. Una compilación correspondiente con `-channel store` o `-channel steam` te recordará las entradas configuradas en `false`. Omite cualquier entrada de la que no hagas seguimiento en YAML.

- Completa el [cuestionario de clasificación por edades](https://developer.apple.com/help/app-store-connect/manage-app-information/set-an-app-age-rating) y los [detalles de privacidad de la app](https://developer.apple.com/help/app-store-connect/manage-app-information/manage-app-privacy) en App Store Connect.
- Para el [cuestionario de cifrado de Apple](https://developer.apple.com/help/app-store-connect/manage-app-information/determine-and-upload-app-encryption-documentation), establece `apple.info.ITSAppUsesNonExemptEncryption` con la respuesta de tu aplicación como booleano YAML. Si Apple envía un código de aprobación, ponlo en `apple.info.ITSEncryptionExportComplianceCode` como cadena. Puedes omitir las claves y responder al subir la compilación. Las compilaciones de tienda de Apple comprueban los tipos de estas claves y la estructura del manifiesto de privacidad del paquete.
- Completa la sección [Seguridad de los datos](https://support.google.com/googleplay/android-developer/answer/10787469) en Play Console. Las aplicaciones distribuidas exclusivamente en la pista de pruebas internas están exentas.
- Completa la [Encuesta de contenido](https://partner.steamgames.com/doc/gettingstarted/contentsurvey) en Steamworks antes de enviar el juego a revisión.

## App Store Connect

Crea una aplicación en App Store Connect y firma un IPA de dispositivo iOS con un perfil de distribución del App Store o un PKG de tienda de macOS con la identidad de instalador de tu equipo. En un Mac con Xcode, establece `NSGO_APP_STORE_KEY` al archivo `.p8` de la clave de tu equipo en App Store Connect o a su contenido, `NSGO_APP_STORE_KEY_ID` al ID de la clave y `NSGO_APP_STORE_ISSUER` a su ID de emisor; sin ellos se usa la clave de notarización (`NSGO_NOTARY_KEY`, `NSGO_NOTARY_KEY_ID`, `NSGO_NOTARY_ISSUER`), igual que para las fichas de tienda. Da a esa clave acceso a la aplicación y permiso para subir compilaciones.

```sh
go tool nsgo publish ios path/to/Hello.ipa
go tool nsgo publish macos path/to/Hello.pkg
```

La herramienta comprueba el número de compilación del paquete antes de subirlo y luego informa del resultado de procesamiento de Apple para TestFlight. Incrementa `build_number` para la siguiente subida. Los números de compilación de macOS aumentan a lo largo de todas las versiones de la aplicación, mientras que iOS permite reiniciar la secuencia en una nueva versión. Envía por separado una compilación procesada a revisión en App Store Connect. [Guía de distribución de Apple](https://developer.apple.com/documentation/xcode/preparing-your-app-for-distribution)

En macOS e iOS, los efectos de borde de una vista desplazable (`Scroll.EdgeEffects`), los desenfoques de fondo de macOS sin `IOS.BackdropMaterial` y los filtros de color de fondo (solos o sobre un desenfoque sin `IOS.BackdropMaterial`) se dibujan mediante las clases privadas `CABackdropLayer` y `CAFilter` de Core Animation, igual que los propios materiales y efectos de borde de AppKit y UIKit, ya que ninguna API pública desenfoca por un radio, varía un desenfoque a través de una vista ni aplica una matriz de color de fondo. La revisión del App Store puede rechazar aplicaciones que usen API privadas: NSGo solo las llama para vistas desplazables con barras de borde y esos filtros de fondo, pero todas las compilaciones de macOS e iOS contienen sus nombres.

Todo paquete de Apple que escribe `build` —la aplicación, su extensión de widgets, App Clip y aplicación de Apple Watch, así como un framework `-dynamic` `-embed`— lleva un manifiesto de privacidad, `PrivacyInfo.xcprivacy`, que declara las API de motivo requerido que usan NSGo y el entorno de ejecución de Go: valores predeterminados de usuario (`CA92.1`), marcas de tiempo de archivos (`C617.1`) y hora de arranque del sistema (`35F9.1`). `apple.privacy` añade los propios de la aplicación: `accessed_apis`, los motivos de cada categoría, `tracking`, `tracking_domains` y `collected_data`, entradas de `NSPrivacyCollectedDataTypes` tal como Apple las nombra; un `PrivacyInfo.xcprivacy` en `resources/` se fusiona con ellos en lugar de reemplazarse.

El `Info.plist` de cada paquete de iOS, tvOS y watchOS que `build` genera para dispositivos —el de la aplicación, el de su extensión de widgets y el de su App Clip— incluye las claves `DT` del SDK y de Xcode que comprueba App Store Connect, leídas del Xcode que realiza la compilación, y `UIRequiredDeviceCapabilities: [arm64]`; los paquetes de simulador las omiten, y cualquier clave que defina `apple.info` conserva su valor. `apple.multiple_scenes: true` establece `UIApplicationSupportsMultipleScenes` en el manifiesto de escenas de una aplicación iOS, que es falso de forma predeterminada: en un iPad, el usuario puede abrir entonces más de una ventana de la aplicación, y cada una muestra de nuevo la vista principal con su propio estado y con las señales y almacenamiento compartidos de la aplicación, hasta que el usuario la cierre.

## Paquetes de activos de tienda

Declara directorios grandes de activos en `mobile.asset_packs`. Los archivos contenidos en esos directorios se distribuyen por separado del Android App Bundle base y de la aplicación iOS. Los nombres de paquete empiezan por una letra minúscula y pueden contener letras minúsculas, dígitos y guiones bajos.

```yaml
mobile:
  asset_packs:
    - {name: levels, dir: resources/levels, delivery: install-time}
    - {name: voices, dir: large-assets/voices, delivery: fast-follow}
```

Compila paquetes de Android con `go tool nsgo build -channel store -target android_arm64`. Usa `bundletool build-apks --local-testing` y `bundletool install-apks` para probar el paquete en un dispositivo. NSGo abre los paquetes `install-time` instalados. Los módulos `fast-follow` se incluyen para distribución en Play, aunque la lectura de esos paquetes desde el SDK de Play Asset Delivery aún está pendiente.

En iOS, `go tool nsgo build -target ios` asigna `install-time` a la política essential de Apple y `fast-follow` a prefetch, tanto en la primera instalación como en las actualizaciones. Xcode 26 o posterior compila el descargador de Background Assets. Usa un `apple.app_group` compartido o el predeterminado `group.<id>`. Tanto el `sign.profile` de la aplicación como el `sign.asset_packs_profile` de la extensión `<id>.assetdownloader` necesitan ese grupo. Sube los archivos `.aar` de `dist/releases` junto con el IPA mediante el flujo de subida de paquetes de activos de App Store Connect. [Creación de paquetes de activos gestionados](https://developer.apple.com/documentation/backgroundassets/creating-managed-asset-packs)

Desde una goroutine, llama a `mobile.AssetPackReady(ctx, "levels")` para comprobar si está listo y a `mobile.OpenAssetPackFile("levels", "intro.map")` para abrir un archivo relativo al directorio declarado. Cierra el lector devuelto después de usarlo. [Prueba local de paquetes de activos de Apple](https://developer.apple.com/documentation/backgroundassets/testing-asset-packs-locally)

## Depósitos de Steam

```sh
go tool nsgo build -channel steam -target macos_universal,windows_x64,linux_x64
```

Establece `updates.channel: steam` para usar este canal de forma predeterminada. Selecciona destinos de macOS, Windows y Linux. Sube cada directorio `dist/<name>-<version>-<target>` a su depósito de Steam, usando el paquete de aplicación en macOS, el ejecutable en Windows y Linux arm64, y `steam-launch.sh` en Linux x64 como opción de inicio. Steam gestiona las actualizaciones. Los directorios no contienen instaladores, actualizador propio ni `steam_appid.txt`.

Los depósitos de Linux x64 incluyen GTK 4 y sus dependencias para Steam Linux Runtime 3.0 y 4.0. El lanzador los usa únicamente cuando el sistema no dispone de GTK 4.14 o posterior. Mantén `nsgo-gtk/` junto al lanzador: su carpeta `licenses/` contiene las licencias de las bibliotecas, las fuentes desde las que se compilaron y el script de compilación, tal como exige la LGPL para GLib, Pango y GTK. Linux arm64 necesita GTK 4 disponible en su entorno de ejecución.

Para pruebas locales fuera del cliente de Steam, configura `steam: {app_id: 480}` en `nsgo.yaml`, sustituyendo 480 por tu App ID de Steamworks. `go tool nsgo dev` escribe el ID en `steam_appid.txt` dentro de su directorio de compilación nativa e inicia la aplicación con ese directorio como directorio de trabajo. [API de Steamworks](https://partner.steamgames.com/doc/api/steam_api), [SteamPipe](https://partner.steamgames.com/doc/sdk/uploading).
