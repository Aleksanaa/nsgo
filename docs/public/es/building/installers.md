---
title: Instaladores
description: Imágenes de disco, instaladores de Windows y paquetes de Linux para escritorio, y los programas de línea de comandos que se distribuyen junto a la app.
group: Compilación y publicación
order: 33
---

Para los destinos de escritorio, `build` escribe en `dist/releases` aquello desde lo que los usuarios instalan la aplicación, cada uno con una suma de comprobación `.sha256`:

| Destino | Instalador |
| --- | --- |
| macOS | `<name>-<version>-macos-<arch>.dmg`, una imagen de disco que muestra la aplicación, una flecha y un enlace a Aplicaciones al que arrastrarla, firmada con `sign.identity` y [notarizada](signing.md#notarizar) |
| Windows | `<name>-<version>-windows-<arch>-setup.exe`, un instalador nativo de Windows que instala para el usuario, de nuevo en la carpeta que eligió anteriormente, cerrando la aplicación si está en ejecución, con un acceso directo en el menú Inicio, uno opcional en el escritorio y un desinstalador que elimina solo lo que instaló, [firmado con `sign.certificate`](signing.md#firmar-paquetes-de-windows) donde la aplicación firma paquetes de Windows; `windows.command_line` también instala el complemento `.com` y añade la carpeta de la aplicación al `Path` del usuario, de modo que las consolas abiertas tras instalar ejecutan el comando de la aplicación, mientras que Win+R, que también encuentra el complemento, inicia la aplicación y cierra la consola que abrió; el desinstalador retira la carpeta de `Path` solo si la añadió un instalador, nunca una entrada previa |
| Linux | `<name>-<version>-linux-<arch>.deb` para Debian y Ubuntu, y `<name>-<version>-linux-<arch>.pkg.tar.gz` para Arch Linux, que instalan la aplicación en `/opt/<slug>` con un comando, enlaces a sus [comandos](#comandos), su entrada de escritorio e icono (el paquete de Arch incluye `.MTREE` para `pacman -Qkk`), y `<name>-<version>-linux-<arch>.AppImage`, que se ejecuta en cualquier distribución sin instalar |

El instalador y el desinstalador de Windows se compilan solo con Go, en cualquier sistema, y usan diálogos nativos de Windows. Hablan los idiomas de los catálogos de la aplicación para los que tienen textos, incluidos chino simplificado y tradicional, eligiendo el idioma de la interfaz del sistema; `/LANG=<LCID>` elige uno para una sola ejecución, como `/LANG=2052` para chino simplificado. `/S` instala o desinstala en silencio, un `/D=<folder>` final elige la carpeta, con espacios incluidos, y `/RELAUNCH` abre la aplicación tras una actualización. Sin `/D`, una actualización instala en la carpeta de la instalación que reemplaza. `-installers=false` o `build.installers: false` compila únicamente los paquetes.

Los instaladores admiten imágenes e iconos propios de la aplicación; de lo contrario, cada uno usa el icono de la aplicación o la imagen integrada:

```yaml
macos:
  dmg_background: assets/DMGBackground.png  # the disk image's window, which takes its size in points
  dmg_icon: assets/DMGIcon.png              # the disk image's icon: an .icns or a square PNG
windows:
  installer_icon: assets/Setup.png          # the setup program's icon: an .ico or a square PNG
  uninstaller_icon: assets/Uninstall.png    # the uninstaller's
```

Un PNG de fondo con un gemelo del doble de tamaño, como `DMGBackground@2x.png`, se mantiene nítido en pantallas Retina. El icono de la aplicación se sitúa a un cuarto desde la izquierda y Aplicaciones a un cuarto desde la derecha, cada uno con su nombre centrado verticalmente, donde la imagen integrada dibuja su flecha; deja espacio para ellos en un fondo propio. Los paquetes de Linux no tienen imágenes propias; instalan el icono de la aplicación.

Los paquetes de Linux también instalan los metadatos AppStream de la aplicación, `/usr/share/metainfo/<id>.metainfo.xml`, con los que la listan los centros de software, redactados a partir de `linux.summary`, `linux.license` (si está definido) y los nombres de la aplicación, con `Utility` como categoría cuando `linux.categories` no indica ninguna; la AppImage los guarda en el `usr/share` de su AppDir, junto a un enlace a su entrada de escritorio en `usr/share/applications`, que los metadatos mencionan. Los archivos que el sistema lee desde `/usr/share`, como metadatos más completos, entradas de escritorio adicionales, completados de shell o páginas de manual, van en el directorio indicado por `linux.share`, relativo a `nsgo.yaml`: el `.deb` y el paquete de Arch instalan su árbol bajo `/usr/share`, y la AppImage bajo el `usr/share` de su AppDir. Su `metainfo/<id>.metainfo.xml` reemplaza al que escribe NSGo, y cualquier archivo en una ruta que el paquete escriba por sí mismo, como la entrada de escritorio o el icono de la aplicación, hace fallar la compilación. Los archivos de `resources/`, se llamen como se llamen, permanecen junto al ejecutable en `/opt/<slug>`, y los Flatpak de compilaciones para tienda usan únicamente los metadatos de NSGo.

La AppImage necesita FUSE, presente en la mayoría de las distribuciones, y toma GTK 4 del sistema, igual que los paquetes; su entorno de ejecución se descarga una vez en la caché del usuario.

Las AppImages incrustan un localizador `gh-releases-zsync` usando `release.github` o el remoto `origin` de GitHub, seleccionando el último lanzamiento estable y la arquitectura de esta aplicación. Sube cada `.AppImage` junto con su archivo `.AppImage.zsync` generado. Para otro alojamiento, establece `linux.appimage_update` en `zsync|https://example.com/latest.AppImage.zsync`, una URL estable servida con soporte de rangos HTTP; también acepta `gh-releases-zsync|owner|repo|latest-pre|name-*-linux-x64.AppImage.zsync` para un canal preliminar. Una cadena vacía explícita desactiva el descubrimiento incrustado; sin repositorio de GitHub ni localizador configurado también queda vacío. El archivo `.zsync` sigue generándose, separado del appcast firmado.

## Comandos

Una aplicación puede incluir programas de línea de comandos junto a su ejecutable de escritorio, como una CLI que opere sobre los datos de la aplicación. Enuméralos bajo `commands`, cada uno compilado a partir de un paquete `main` de Go:

```yaml
commands:
  - name: hello-cli             # the file's name, hello-cli.exe on Windows
    package: ./cmd/hello-cli    # a main package, built for each desktop target with CGO_ENABLED=0 and build.tags
    ldflags: [-X main.channel=beta]  # its own linker flags, after build.ldflags
windows:
  path: true                    # the installer puts the app's folder on the user's Path
```

Un nombre consta de letras, dígitos, `-` y `_`, y no puede coincidir en ninguna combinación de mayúsculas y minúsculas con el ejecutable de la aplicación, su comando de Linux, `Uninstall`, `AppRun` ni otro comando. `macos_universal` une las dos compilaciones de macOS de cada comando, igual que une las de la aplicación.

Un paquete se enlaza con `build.ldflags` y `-ldflags`, luego sus propios `ldflags`, cuyos valores `-X` prevalecen, y después la identidad de la aplicación, de modo que `core.App()` devuelve al comando el nombre, el ID, la versión y el número de compilación de `nsgo.yaml`, igual que a la aplicación. Un comando que no importe `core` recibe la versión mediante `-X`, como `-ldflags "-X main.version=1.2.0"` en `build`, que reciben tanto la aplicación como sus comandos.

| Paquete | Comandos |
| --- | --- |
| macOS | En `Contents/MacOS`, firmados antes que la aplicación tal cual, como `<id>.<command>`: ad hoc, o con `sign.identity`, el entorno de ejecución reforzado y una marca de tiempo para que la aplicación se [notarice](signing.md#notarizar), pero sin los entitlements de la aplicación. La imagen de disco no añade nada a `PATH`; el [cask de Homebrew](publishing.md#canales) enlaza cada comando, y el usuario puede enlazar `/Applications/<name>.app/Contents/MacOS/<command>` por su cuenta |
| Windows | `<command>.exe` junto a `<name>.exe`, [firmado](signing.md#firmar-paquetes-de-windows) tal cual, que el instalador instala y su desinstalador elimina; con `windows.path`, el instalador también añade la carpeta al `Path` del usuario, tal como hace `windows.command_line`, para que las consolas abiertas tras instalar encuentren los comandos. Un comando que una actualización renombre o retire permanece en la carpeta, igual que cualquier archivo que la aplicación ya no distribuya, ya que el desinstalador solo elimina lo que instaló su versión |
| Linux | En `/opt/<slug>` con un enlace `/usr/bin/<command>` del que son propietarios el `.deb` y el paquete de Arch, de modo que eliminar el paquete lo borra, y dpkg y pacman rechazan instalar sobre el de otro paquete; la AppImage los guarda junto a la aplicación y no añade nada a `PATH` |

Los instaladores, sus sumas de comprobación y los appcasts de [actualización](publishing.md#actualizaciones) incluyen los comandos igual que los demás archivos de la aplicación, por lo que una actualización los reemplaza junto con ella. Los [paquetes de tienda](stores.md) los omiten, ya que la zona aislada del Mac App Store, MSIX y Flatpak solo ejecutan el ejecutable propio de la aplicación.
