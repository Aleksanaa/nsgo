---
title: Compilar
description: Compila los paquetes de lanzamiento de una app para cada destino y encuentra lo que hay que distribuir.
group: Compilación y publicación
order: 30
---

```sh
go tool nsgo build
```

`build` escribe un paquete de lanzamiento optimizado para cada destino que enumera `nsgo.yaml`, en `dist/<name>-<version>-<target>`: un `.app`, un `.ipa`, un `.apk`, los directorios de Windows y Linux, o un sitio web. `-target` reemplaza la lista, y `all` significa todos los destinos que solo requieren Go y Xcode; añade `android_x64` cuando esté instalado un Android NDK, y `miniprogram`, o únicamente `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay` o `miniprogram_douyin`, para [miniprogramas](../extensions.md), `minigame`, o únicamente `minigame_wechat` o `minigame_douyin`, para [minijuegos](../extensions.md), y `harmonyos` para [HarmonyOS](../extensions.md), todos experimentales. `-run` inicia el paquete compilado para esta máquina, o lo instala en el iPhone, simulador o dispositivo Android que elija `-device`.

Todo lo que se distribuye termina en `dist/releases`, el único directorio en el que hay que mirar:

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

Cada archivo se denomina `<name>-<version>-<system>-<arch>`, como `hello-1.2.0-windows-x64-setup.exe`, para que los usuarios encuentren el de su sistema en la página de lanzamientos, y tiene junto a él su `.sha256`. Una compilación de otra versión vacía primero el directorio; las compilaciones de la misma versión, incluso en otras máquinas, se añaden a él. Los paquetes de simuladores y de watchOS permanecen en sus directorios `dist/<name>-<version>-<target>`.

El sitio web incluye `.wasm.br` y `.wasm.gz` cuando son más pequeños que el módulo original. Habilita archivos precomprimidos en los servidores que los admitan. Sírvelos en la URL `.wasm` original con `Content-Type: application/wasm`, el `Content-Encoding` correspondiente y `Vary: Accept-Encoding`. El módulo original funciona en cualquier servidor estático. [Publicación en la web](../web.md) cubre encabezados semánticos, enlaces de navegador, metadatos por página y carga desde CDN.

## Terminal

Ejecuta la aplicación en una terminal interactiva con `go tool nsgo dev -target tui`. `go tool nsgo test -target tui` ejecuta sus pruebas allí a través de `nsgotest.Main`, una aplicación por proceso de prueba. La terminal controla el tamaño: una celda representa 8 por 16 puntos de disposición. Elige explícitamente los estilos de tu aplicación; los componentes conservan sus formas y tamaños habituales. `examples/tui` muestra campos, botones, atajos y cambio de tamaño.

Compila un ejecutable de consola con `go tool nsgo build -target tui_macos_arm64`, o el correspondiente `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64` o `tui_linux_x64`. El grupo de compilación/comprobación `tui` incluye los seis, y `all` también los incluye. Cada directorio de paquete contiene el ejecutable y los recursos; no tiene instalador gráfico. Los seis se compilan solo con Go, salvo que una compilación de terminal para macOS que enlaza un paquete con bibliotecas de macOS declaradas las firma de forma ad hoc en un Mac; en otros sistemas las incluye tal como se publicaron y exige que una de arm64 ya esté firmada.

El backend admite texto en celdas, fondos, bordes sólidos, recorte, desplazamiento, foco y edición de texto. Usa la fuente y los colores de la terminal; Control es `mod`, incluso en Mac. Ctrl+C copia dentro de un editor y sale cuando ningún enlace o editor lo consume. El pegado entre corchetes inserta texto sin ejecutar atajos, y el portapapeles es local al proceso. El lienzo, las imágenes, los medios, los componentes nativos alojados, los menús/alertas del sistema, las animaciones, el zoom, el moldeado bidireccional, la elipsis inicial/media y un puente con el portapapeles del sistema aún no están implementados. `base/terminal` sigue siendo el control de terminal incrustado en una aplicación gráfica.

Mientras `nsgo dev` controla la terminal, los diagnósticos de la herramienta y de la aplicación se escriben en `.nsgo/tui.log`. Al salir se restauran la pantalla, el cursor y los modos de la terminal antes de volver al shell. Las capturas de pantalla de pruebas en terminal rasterizan las celdas con una fuente portátil fija en lugar de capturar el emulador; usa aserciones de texto para caracteres Unicode que falten en esa tipografía.

## Avisos de licencia

`nsgo build` incluye `THIRD_PARTY_NOTICES.txt` en los recursos del paquete independiente. Contiene los textos de licencia de los módulos de Go usados por ese destino, el entorno de ejecución de Go y el entorno de ejecución de Java o JavaScript empaquetado por NSGo. Las compilaciones web nombran el archivo según su contenido, igual que otros recursos. Usa `core.ThirdPartyNotices()` para mostrar el mismo texto en una pantalla de créditos dentro de la aplicación. La función devuelve una cadena vacía en desarrollo, pruebas y compilaciones de bibliotecas incrustadas. Las [declaraciones de bibliotecas nativas](../native-libraries.md) añaden sus textos de licencia originales a los mismos avisos.

De forma predeterminada, una licencia de terceros desconocida o ausente hace fallar la compilación, y una licencia copyleft detectada emite una advertencia. Los módulos listados en el espacio de trabajo de Go de la aplicación (`go.work`) se tratan como código propio junto al módulo de la aplicación: se incluyen todos los archivos de licencia que contengan y no activan las comprobaciones de terceros. Configura cualquiera de las reglas como `error` o `warn`. La lista `allow` exime rutas de módulo exactas de ambas reglas y conserva cualquier texto de licencia que la compilación haya encontrado.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Incrustar en otra aplicación

`-embed` empaqueta la aplicación para una aplicación iOS o Android propia: un XCFramework, de frameworks dinámicos con `-dynamic`, o un AAR cuyo `NSGoView` o `NsgoView` la muestra. Los programas de escritorio en Go muestran aplicaciones con `nsgo.NewView`, y las páginas web con el `nsgo.js` del sitio, cuyo anfitrión es el de la página o el que nombra `web.host` en `nsgo.yaml`. Los ejemplos `examples/embed-*` del repositorio muestran cada caso; [Incrustación](../embedding.md) cubre el lado del anfitrión.
