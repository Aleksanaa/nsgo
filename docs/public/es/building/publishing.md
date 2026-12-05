---
title: Publicación y actualizaciones
description: Publica en GitHub e itch.io, y deja que las apps se actualicen solas mediante canales y lanzamientos escalonados.
group: Compilación y publicación
order: 86
---

## Publicar en GitHub

Una compilación de escritorio escribe `install.sh` e `install.ps1` en `dist/releases`, que instalan desde el repositorio de GitHub de `release.github`, o desde el remoto Git `origin`. Sube los archivos de la versión:

```sh
gh release create v1.2.0 dist/releases/*.*
```

Los usuarios instalan o actualizan con una línea, que imprime la compilación:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Los scripts comprueban las sumas y luego usan la imagen de disco, el gestor de paquetes de Linux o el instalador silencioso de Windows. `HELLO_VERSION=1.1.0` (el nombre de tu app en mayúsculas) elige una versión.

## Publicar en itch.io

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Con `BUTLER_API_KEY` definido, compila y sube:

```sh
nsgo build -channel none -installers=false -target web,macos_arm64
nsgo publish itch -target web,macos_arm64
```

Tras la primera subida web, fija el tipo de juego como HTML en itch.io ([Butler](https://itch.io/docs/butler/pushing.html)).

## Actualizaciones

`updates` hace que la app se actualice sola, a la manera de cada plataforma:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

1. Ejecuta `nsgo keygen`. Confirma la clave pública como `updates.key`; guarda la secreta en `NSGO_UPDATES_KEY` donde se compilan las versiones, como un secreto de CI.
2. Cada compilación directa firma sus instaladores y escribe `appcast-<target>.xml`, un feed de [Sparkle](https://sparkle-project.org). Súbelos con los instaladores.
3. `-release-notes notes.md` añade notas de versión al aviso de actualización.

| Plataforma | Cómo se actualiza |
| --- | --- |
| macOS | Sparkle descarga, verifica e instala la nueva imagen de disco; el menú de la app recibe Buscar actualizaciones… |
| Windows | WinSparkle ejecuta el nuevo instalador en silencio |
| Linux, Android | La app descarga y verifica el paquete, y lo instala con el consentimiento del usuario |
| iOS | La App Store la actualiza |
| Web | `updater.Check` ofrece recargar una versión nueva |

### Canales de versión y lanzamientos escalonados

- `-release-channel beta` ofrece una versión solo a los usuarios que se apuntaron con `updater.SetChannel(cx, "beta")`. Mantén un `feed` que combine las entradas de los canales.
- `-phased-rollout 24h` llega cada día a una séptima parte más de los usuarios; una comprobación manual la obtiene al momento. Windows no tiene lanzamientos escalonados.

### Canales

El canal decide quién actualiza la app. `-channel` sustituye a `updates.channel`:

| Canal | Para | Actualiza |
| --- | --- | --- |
| `direct` | GitHub, tu web, Homebrew y winget | La propia app |
| `store` | Tiendas de apps y Flathub | La tienda ([paquetes de tienda](stores.md)) |
| `steam` | Steam | Steam ([depots](stores.md#depots-de-steam)) |
| `none` | Distribuciones de Linux y reempaquetadores | Nada |

Nunca subas una compilación directa a una tienda. Las versiones directas también escriben un cask de Homebrew y un manifiesto de winget en `dist/releases`. Una app instalada por una tienda, Flatpak o TestFlight deja las actualizaciones en sus manos.

### Comprobar desde la app

- `updater.Check(cx)` comprueba ahora, como el elemento de menú; `updater.CheckInBackground(cx)` solo avisa cuando hay algo nuevo; `updater.CheckDaily(cx)` como mucho una vez al día.
- `updater.Status(cx)` sigue el estado, incluido el progreso de descarga en Linux y Android.
- `updater.SetAutomaticChecks` y `updater.SetChannel` guardan las elecciones del usuario.
- `updater.CapabilityOf(cx)` dice cómo se actualiza esta copia, sin petición de red.

Las compilaciones de desarrollo nunca se actualizan.
