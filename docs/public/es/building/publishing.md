---
title: Publicación y actualizaciones
description: Publica en GitHub e itch.io, y deja que las apps se actualicen solas mediante canales de lanzamiento y despliegues por fases.
group: Compilación y publicación
order: 36
---

## Publicar en GitHub

Cuando la compilación incluye un destino de macOS, Windows o Linux, `dist/releases` también contiene `install.sh` e `install.ps1`, que instalan la aplicación desde los lanzamientos del repositorio de GitHub que nombra `release.github`, o en su defecto el del remoto Git `origin` de la aplicación; sin ninguno de los dos, `build` no escribe ninguno y lo indica:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Sube sus archivos —los del nivel superior sin `miniprogram/`— al lanzamiento etiquetado `v<version>` (`release.tag_prefix` sustituye a `v`; los scripts codifican los caracteres reservados de URL en ese prefijo).

Los usuarios instalan o actualizan entonces la aplicación con una sola línea, que la compilación imprime:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

En macOS el script copia la aplicación desde la imagen de disco en `/Applications`, o en `~/Applications` cuando no puede escribir allí; en Linux instala el paquete de Arch con `pacman`, o en su defecto el de Debian con `apt-get` o `dpkg`, mediante `sudo`; en Windows ejecuta el instalador en modo silencioso, que instala donde ya esté la aplicación. Cada uno verifica primero el archivo frente a su suma de comprobación. `<NAME>_VERSION`, el nombre de la aplicación en mayúsculas, como `HELLO_VERSION=1.1.0`, instala otro lanzamiento, y `<NAME>_DOWNLOAD_URL` descarga desde un espejo.

## Publicar en itch.io

Establece `itch.project` con el identificador `owner/game` de tu juego en itch.io dentro de `nsgo.yaml`. Para sobrescribir los nombres de canal, configura `itch.channels` por destino de compilación. Los valores predeterminados son `html5` para web, `osx-<arch>` para macOS, `windows-<arch>` para Windows y `linux-<arch>` para Linux.

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Con `BUTLER_API_KEY` configurado como secreto en CI, compila y sube los destinos.

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

Usa los mismos `-output` y `-version` en ambos comandos si los sobrescribes. La subida toma el directorio de paquete de cada destino y establece su versión en itch.io con la versión de la compilación. NSGo usa `butler` en `PATH` o descarga una copia fijada desde itch.io. Tras la primera subida web, configura el tipo de juego en itch.io como HTML y marca la subida como ejecutable en el navegador. [Documentación de Butler](https://itch.io/docs/butler/pushing.html)

## Actualizaciones

`updates` hace que la aplicación se mantenga actualizada tal como lo hacen su plataforma y el canal desde el que la obtienen los usuarios:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` imprime un par de claves sin escribir ningún archivo: pon la clave pública en `updates.key` y haz commit de ella, y guarda la clave secreta fuera del repositorio, en un gestor de contraseñas y en `NSGO_UPDATES_KEY` donde se compilen los lanzamientos, como un secreto de GitHub Actions. Cada compilación directa firma los instaladores con la clave secreta y escribe `appcast-<target>.xml` junto a ellos, un feed en el formato de [Sparkle](https://sparkle-project.org) que la aplicación lee bajo `feed`: sube los appcasts junto con los instaladores. Sin la clave secreta, `build` no escribe appcast de macOS ni de Windows, ya que estos solo instalan instaladores firmados, y las aplicaciones de Linux y Android que lean un appcast sin firmar abren la página del lanzamiento en lugar de instalar su paquete.

`-release-notes notes.md` inserta un archivo Markdown con las notas del lanzamiento, como su sección del registro de cambios, en cada appcast, renderizado como HTML sin el HTML en bruto del propio archivo. Sparkle y WinSparkle lo muestran en sus cuadros de diálogo de actualización, y el aviso en Linux y Android lo muestra como texto debajo de la versión, hasta 1.500 caracteres; las aplicaciones lo leen como `core.UpdateCheck.Notes`.

| Destino | Cómo se actualiza una compilación directa |
| --- | --- |
| macOS | Sparkle, que `build` incluye en la aplicación, comprueba a diario, ofrece la nueva versión, descarga la imagen de disco, verifica su firma, la instala y reinicia la aplicación; el menú predeterminado de la aplicación incluye Buscar actualizaciones…, que una aplicación con menú propio añade con `updater.Check` |
| Windows | WinSparkle, junto al ejecutable, hace lo mismo en el idioma que muestra la aplicación al iniciarse, cuando WinSparkle dispone de él, y ejecuta el instalador en silencio, que inicia la nueva versión |
| Linux, Android | La aplicación lee su appcast y, en cuanto el usuario elige Actualizar, transmite y verifica el paquete firmado directamente en disco informando del progreso (`updater.Status` y el indicador de progreso de tarea de la plataforma), luego lo instala mediante `pkexec dpkg`, `pkexec pacman` (`.pkg.tar.gz`/`.pkg.tar.zst`), sustitución atómica de AppImage (reiniciando en Linux) o el instalador de paquetes de Android; las instalaciones fuera de esos formatos o un appcast sin firmar ofrecen en su lugar la página del lanzamiento |
| iOS | La aplicación consulta al App Store, que la actualiza, y ofrece su página allí |

Para una aplicación web independiente publicada, `updater.Check(cx)` compara la versión en ejecución con un `nsgo.json` actualizado y ofrece recargar tras confirmar. También detecta archivos de compilación modificados bajo la misma etiqueta de versión. No necesita clave de appcast; los canales explícitos `none`/`steam` siguen desactivando las comprobaciones, y los anfitriones incrustados gestionan sus propias recargas. Los miniprogramas usan el gestor de actualizaciones de su plataforma y solo reinician una vez que la actualización descargada está lista. Estos destinos comprueban actualizaciones cuando la aplicación llama al actualizador; el momento de comprobación y descarga en miniprogramas corresponde al anfitrión. No exponen configuradores de preferencias de comprobación automática. Un manejador personalizado `cx.CheckForUpdates` usa `UpdateCheck.Restart` para una actualización preparada cuya etiqueta de versión puede faltar.

### Canales

El canal decide quién actualiza la aplicación. `-channel` reemplaza a `updates.channel` para una compilación, de modo que un mismo proyecto compila para cada uno:

| Canal | Para | Los paquetes |
| --- | --- | --- |
| `direct` | GitHub, un sitio web, casks de Homebrew y winget, que instalan los propios archivos del lanzamiento | Se actualizan a sí mismos como se indicó arriba |
| `store` | El App Store, el Mac App Store, Microsoft Store, Google Play, Flathub y otras tiendas | Son los [paquetes de tienda](stores.md) y no llevan autoactualizador; iOS y macOS consultan a su App Store sin clave, y una instalación de Google Play puede usar el flujo de actualización nativo de Play |
| `steam` | Steam | Producen [directorios de depósito](stores.md#depósitos-de-steam) que actualiza Steam |
| `none` | Distribuciones de Linux y cualquiera que reempaquete la aplicación | No comprueban nada |

Las tiendas rechazan aplicaciones que se actualizan a sí mismas, así que sube siempre una compilación `store`, nunca una directa. Cada lanzamiento directo con instaladores de macOS o Windows también genera un cask de Homebrew (`dist/releases/homebrew/<name>.rb`, que declara `auto_updates true`, sumas de comprobación y URL de descarga para las imágenes de disco compiladas, y un enlace `binary` para cada uno de los [comandos](installers.md#comandos) de la aplicación) y un manifiesto multiarchivo de winget (`dist/releases/winget/<id>.yaml`, `<id>.installer.yaml` y `<id>.locale.en-US.yaml` para los instaladores NSIS compilados). Dondequiera que el sistema indique quién instaló la aplicación, la aplicación también lo comprueba: una aplicación Android de otra tienda, un Flatpak o Snap y una compilación de TestFlight dejan las actualizaciones en manos de esa tienda. Una llamada manual a `updater.Check` en una instalación de Google Play solicita a Play In-App Updates que ofrezca su flujo inmediato cuando esté permitido; Play gestiona el consentimiento, la descarga, la instalación y el reinicio. Las compilaciones de desarrollo nunca entran en ese flujo. Los paquetes independientes de Android incluyen el SDK; los [anfitriones incrustados](../embedding.md#android) lo proporcionan a través de Gradle.

### Comprobación desde la aplicación

`updater.Check(cx)` comprueba igual que un elemento de menú *Buscar actualizaciones…* y muestra lo que encuentra; `updater.CheckInBackground(cx)` muestra solo si hay una versión más nueva, y `updater.CheckDaily(cx)` hace eso como máximo una vez al día. `updater.Status(cx)` lee el progreso en vivo de descarga e instalación en Linux y Android. Mientras `automatic` esté activado, la aplicación comprueba de ese modo en Linux, compilaciones directas de Android y compilaciones del App Store de Apple al iniciarse y cada vez que el usuario vuelve a ella; si una comprobación falla, como cuando no hay conexión, se vuelve a intentar una hora después. Las compilaciones de desarrollo nunca se actualizan. En compilaciones de Steam, estas tres funciones no hacen nada.

`updater.CapabilityOf(cx)` informa de cómo se actualiza esta copia sin hacer una petición de red: `ManagedSelf`, `ManagedPage`, `ManagedDevelopment`, `ManagedChannel`, `ManagedStore` (con su nombre `Store`) o `ManagedUnavailable`. Una compilación de desarrollo, un canal desactivado o una instalación de tienda producen una explicación específica del motivo al comprobar; `core.UpdateCheck.Err` se reserva para fallos como un feed erróneo o un actualizador empaquetado que no puede cargarse.

Lee `updater.Status(cx)` dentro de un enlace reactivo para seguir `Capability`, `AutomaticChecks`, `AutomaticDownloads`, `Available`, `Notes` y `LastCheck`, y en Linux y Android las propiedades `Phase`, `Loaded` y `Total` de una actualización (`Fraction()` para una barra de progreso). `updater.SetAutomaticChecks(cx, on)` guarda la elección del usuario y cambia el planificador diario en tiempo de ejecución. Sparkle y WinSparkle gestionan sus propias preferencias; Linux, Android e iOS guardan la elección en una partición de almacenamiento privada. `updater.SetAutomaticDownloads(cx, on)` solo está admitido en macOS, con `updates.automatic_downloads` como valor predeterminado; otras plataformas informan `false` e ignoran el configurador. Las compilaciones no admitidas o gestionadas externamente informan ambos ajustes en falso. WinSparkle informa de los metadatos de actualización encontrada leyendo el appcast después de su llamada de retorno de hallazgo; sigue controlando la instalación. Linux resuelve al inicio la pertenencia a paquetes de Debian o Arch y la identidad de AppImage; esas copias informan `ManagedSelf`, mientras que otras copias sin empaquetar informan `ManagedPage` antes de cualquier comprobación.
