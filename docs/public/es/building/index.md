---
title: Compilación
description: Compila paquetes de publicación para cada objetivo y encuentra lo que hay que distribuir.
group: Compilación y publicación
order: 80
---

## Compilar

```sh
nsgo build
```

`build` crea un paquete de publicación para cada objetivo de `build.targets` en `nsgo.yaml`.

- `-target` elige otros; `all` significa todos los objetivos que solo necesitan Go y Xcode.
- Objetivos experimentales: `miniprogram` y los [miniprogramas](mini-programs.md), `minigame` y los [minijuegos](mini-games.md), y `harmonyos` para [HarmonyOS](harmonyos.md). `android_x64` necesita un Android NDK.
- `-run` arranca la compilación en esta máquina, o la instala en el dispositivo que elige `-device`.

## Qué distribuir

Todo va en `dist/releases`:

| En `dist/releases` | Qué es |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Instaladores](installers.md) para macOS, Windows y Linux |
| `*.AppImage.zsync` | Controles de actualización delta para AppImageUpdate y lanzadores compatibles |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | Los paquetes de iOS, tvOS y Android, para tiendas o dispositivos |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` y `flatpak/` | Los [paquetes de tienda](stores.md) de una compilación `store` |
| `install.sh`, `install.ps1` | Scripts que instalan la aplicación desde los [lanzamientos de GitHub](publishing.md#publicar-en-github) |
| `appcast-<target>.xml` | Los feeds que leen las aplicaciones que se [actualizan](publishing.md#actualizaciones) |
| `homebrew/<name>.rb`, `winget/` | [Manifiestos de Homebrew cask y winget](publishing.md#canales) para distribución directa |
| `*-web.zip` | El sitio web, listo para descomprimir y servir tal cual |
| `miniprogram/<platform>/` | El proyecto de cada miniprograma, para subirlo desde su herramienta de desarrollo |

Los archivos se llaman `<name>-<version>-<system>-<arch>`, como `hello-1.2.0-windows-x64-setup.exe`, cada uno con un `.sha256` al lado. Una compilación de otra versión vacía antes la carpeta.

La compilación web incluye `.wasm.br` y `.wasm.gz` precomprimidos; consulta [Publicar en la web](../web.md) para servirlos.

## Descargas de empaquetado fijadas

`nsgo fetch -target linux_x64,macos_arm64,windows_x64` lista los archivos que `build` descarga para empaquetar, con sus URL y sumas de comprobación. Para CI sin conexión, ponlos en una carpeta y apunta `NSGO_DOWNLOADS_DIR` a ella. Esto no cubre los módulos Go ni los [archivos nativos de las bibliotecas](../libraries.md#código-nativo-en-bibliotecas-go).

## Terminal

`nsgo dev -target tui` ejecuta la app en una terminal, y `nsgo build -target tui_macos_arm64` (u otro objetivo `tui_`) compila un ejecutable de consola. Una celda mide 8 por 16 puntos. Texto, bordes, desplazamiento, foco y edición funcionan; lienzos, imágenes, medios y animación aún no. Mientras `dev` usa la terminal, los registros van a `.nsgo/tui.log`. Consulta `examples/tui`.

## Avisos de licencia

`build` pone en el paquete `THIRD_PARTY_NOTICES.txt`, con las licencias de todo lo que enlaza la app. `core.ThirdPartyNotices()` lo devuelve, para una pantalla de créditos.

Una licencia desconocida hace fallar la compilación y una copyleft avisa. Cambia las reglas, o permite un módulo que revisaste:

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Integrar en otra app

`-embed` empaqueta la app para tu propia app de iOS o Android, como XCFramework o AAR. Consulta [Integración](../embedding.md).
