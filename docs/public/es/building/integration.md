---
title: Integración con el sistema
description: Abrir al iniciar sesión, abrir documentos y enlaces, recibir contenido compartido, vistas previas de QuickLook y App Clips.
group: Compilación y publicación
order: 32
---

## Iniciar al iniciar sesión

`desktop.SetLaunchAtLogin(cx, on)` registra la aplicación en el mecanismo de inicio de sesión de la plataforma, y `desktop.LaunchAtLogin(cx, done)` lo lee. Un MSIX compilado con la herramienta actual incluye automáticamente una tarea de inicio deshabilitada; habilitarla respeta el interruptor de aplicaciones de inicio del usuario y la política del administrador. Las instalaciones ordinarias de Windows y Linux conservan su valor Run y su entrada XDG autostart. macOS usa el servicio de inicio de sesión nativo del paquete de aplicación.

Flatpak solicita el portal Background, que puede pedir consentimiento, sin conceder acceso a los archivos de configuración del anfitrión. Una lectura posterior espera la respuesta nativa. El portal no dispone de una consulta de inicio de solo lectura: las lecturas en Flatpak devuelven únicamente la última respuesta confirmada en esta ejecución, falso antes de haber una, y no pueden detectar un cambio fuera de la aplicación ni recuperar la configuración en la siguiente ejecución.

Un Snap empaquetado externamente declara el nombre del archivo autostart en su aplicación:

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo escribe ese nombre de archivo en `$SNAP_USER_DATA/.config/autostart`, que snapd lanza mediante el envoltorio de la aplicación. `desktop.LaunchedAtLogin(cx)` distingue un inicio al iniciar sesión antes de que la aplicación se construya, incluida una activación `StartupTask` de MSIX.

## Tipos de archivo

`file_types` registra los documentos que abre una aplicación: desde el Finder, el Dock y Abrir con en macOS, desde Abrir con del Explorador mediante el instalador de Windows o el MSIX en Windows, mediante la entrada de escritorio de los paquetes Debian, Arch, AppImage y Flatpak en Linux, y mediante Abrir en en iOS:

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

El instalador de Windows añade la aplicación a Abrir con sin reemplazar la predeterminada del usuario, y elimina sus registros al actualizar y desinstalar. Linux asigna los tipos MIME de extensiones comunes desde una tabla fija, y da a una extensión desconocida del tipo propio de la aplicación `application/x-<type id>` con una definición de MIME compartido. `mime` designa tipos existentes en su lugar; un tipo importado cuya extensión falte en la tabla lo necesita. Ejecutar una AppImage no registra nada: una herramienta de integración de escritorio instala su entrada y definiciones.

La aplicación recibe los archivos mediante `desktop.OnOpenFiles`, incluido un lanzamiento posterior en Windows o Linux mientras está en ejecución y aperturas de documentos en escenas de iOS. Los archivos que lanzaron la aplicación esperan al primer manejador:

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

En iOS, los documentos normales se importan en archivos temporales propiedad de la aplicación con sus nombres originales. Las lecturas de proveedores de archivos se coordinan fuera del hilo de interfaz de usuario y sus ámbitos de seguridad finalizan antes de que se ejecute el manejador. Mueve una importación a `cx.DataDir()` para conservarla; las ediciones afectan a la copia. iOS usa el icono de documento de la aplicación; `icon` se aplica en macOS. Los App Clips y los paquetes de tvOS no registran tipos de documento. Las aperturas de archivos permanecen separadas de `OnOpenLinks`.

`desktop.AddRecentFile(cx, path)` registra un documento abierto por el usuario: en el menú del Dock y Archivo › Abrir recientes en macOS, en la categoría Recientes de la Jump List en Windows, y en los archivos usados recientemente del escritorio en Linux. Una selección llega al mismo manejador. `desktop.ClearRecentFiles` olvida los registros de la aplicación, conservando en Linux el historial de otras aplicaciones sobre archivos compartidos; Linux también respeta la configuración de historial de GTK.

`desktop.SetDockMenu(cx, items)` establece acciones en el icono de la aplicación: el menú del Dock en macOS, las tareas de la Jump List en Windows y la lista rápida en el dock de Ubuntu, Plasma y Dash to Dock en Linux cuando se admiten listas rápidas. Linux necesita una entrada de escritorio instalada que coincida con el `id` de la aplicación, y conserva submenús, separadores, elementos marcados y deshabilitados. El menú pertenece al ámbito que lo estableció, y el último configurador entre las ventanas de la aplicación lo reemplaza.

## Enlaces

`url_schemes` dota a la aplicación de enlaces propios, como `myapp://settings`, que la abren desde un navegador, otra aplicación, `open`, `start` o `xdg-open`. Las aplicaciones de macOS, iOS y Android los registran, así como el instalador de Windows, el paquete MSIX y la entrada de escritorio de Linux incluida en los paquetes Debian, Arch, AppImage y Flatpak. Desinstalar los elimina.

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

La aplicación los recibe mediante `desktop.OnOpenLinks`, también mientras está en ejecución: en Windows y Linux un segundo lanzamiento entrega su enlace a la aplicación en ejecución y sale. Un enlace que lanzó la aplicación espera al primer manejador. Cualquiera puede escribir un enlace así, y en Windows y Linux el manejador recibe cualquier URL con la que se inicie la aplicación, por lo que conviene comprobar el esquema y preguntar al usuario antes de que un enlace modifique algo:

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

En iOS y Android, `mobile.OnOpenLinks` recibe enlaces al iniciar y mientras la aplicación está en ejecución. Abre uno con `xcrun simctl openurl booted myapp://settings` en el simulador de iOS o `adb shell am start -a android.intent.action.VIEW -d myapp://settings` en Android. `app.OpenLinks("myapp://settings")` entrega uno en una prueba.

Para enlaces universales de iOS, declara hosts HTTPS explícitos con `app_links: [links.example.com]`. Cada host es un nombre DNS sin esquema, ruta, puerto, dirección IP ni comodín; los nombres se pasan a minúsculas y se rechazan los duplicados. La herramienta escribe `applinks:<host>` en el entitlement Associated Domains de la aplicación completa, incluida la firma gestionada por Xcode; un perfil IPA debe autorizarlo. Los App Clips conservan las declaraciones `appclips:` independientes de `app_clip.domains`.

Cada host debe servir un archivo `apple-app-site-association` que nombre la aplicación completa en `https://<host>/.well-known/apple-app-site-association`; los metadatos del paquete por sí solos no pueden autorizar un enlace universal. Los [requisitos de asociación de Apple](https://developer.apple.com/documentation/xcode/supporting-associated-domains) describen la configuración del servidor. Las firmas ad hoc del simulador omiten los entitlements restringidos de desarrollador, por lo que una prueba de delegado no establece la asociación con el servidor.

En iOS, `mobile.OpenedURL(cx)` rastrea la invocación más reciente de App Clip, enlace universal o URL de esquema personalizado, incluido el valor inicial antes de que se monte la raíz. La entrega de esquemas personalizados sigue llegando a `mobile.OnOpenLinks`; el valor de invocación está actualizado cuando se ejecuta ese manejador. Las aperturas de archivos permanecen en `OnOpenFiles` y no reemplazan la URL de invocación. El soporte de invocación en Android/Web se sigue por separado en #1475.

## Android App Links

`app_links` nombra hosts HTTPS explícitos cuyos enlaces abren la aplicación completa de Android:

```yaml
app_links: [example.com, shop.example.com]
```

El APK y el App Bundle declaran un filtro `ACTION_VIEW` navegable con `autoVerify` para cada host. Usa hosts DNS sin esquema, ruta, puerto, comodín ni dirección IP. Sirve `https://<host>/.well-known/assetlinks.json` con el ID de paquete de la aplicación y la huella del certificado de firma; Android verifica esa asociación antes de dirigir enlaces a la aplicación. La herramienta no publica archivos de asociación; la [guía de verificación de Android](https://developer.android.com/training/app-links/verify-applinks) describe su configuración. Un anfitrión Android incrustado declara sus propios filtros de intención y reenvía los enlaces aceptados a su `NsgoView`.

`mobile.OpenedURL(cx)` lee la invocación aceptada antes del primer renderizado de la raíz y cambia cuando otro enlace abre la aplicación en ejecución. `mobile.OnOpenLinks` sigue recibiendo cada enlace aceptado. Una aplicación web de página completa lee la dirección actual de su página mediante `mobile.OpenedURL`, incluidos el historial del navegador y los cambios de hash; una aplicación montada dentro de otra página no lee la dirección de la página contenedora. Usa [`cx.AppURL`](../addresses.md) cuando la aplicación también escriba su dirección.

## Elementos compartidos entrantes en Android

Elige los tipos MIME que la aplicación gestiona desde la hoja de compartir de Android:

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

Las compilaciones de APK y App Bundle registran esos tipos tanto para un único elemento como para múltiples elementos. Registra [`mobile.OnShared`](../services.md#abrir-enlaces-y-archivos) para recibir cada elemento compartido.

Para una aplicación web con direcciones basadas en rutas, establece `web.base` a su directorio de despliegue (`/` o `/my-app/`) y configura tu servidor de producción para servir `index.html` en las rutas de la aplicación. El servidor de desarrollo ya proporciona ese respaldo para peticiones de navegación HTML. Los recursos permanecen relativos a esa base HTML fija cuando se recarga un enlace profundo. Consulta [Direcciones de la aplicación](../addresses.md).

## Elementos compartidos entrantes en iOS

Declara los Uniform Type Identifiers que acepta la extensión de compartir, con tipos de URL y texto antes de tipos de archivo más amplios:

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` y `dev` empaquetan una extensión de compartir en Go, `<id>.share`, junto con la aplicación. Xcode la firma y registra su App Group para ejecuciones en dispositivo. Para un IPA, habilita el mismo App Group para `<id>` y `<id>.share`; `sign.profile` y `sign.share_profile` deben concederlo. Los App Clips, tvOS y watchOS no tienen extensión de compartir.

La extensión copia hasta 128 elementos y 512 MiB de archivos en el App Group y luego completa la hoja de compartir. `mobile.OnShared` recibe esos lotes mientras la aplicación está activa o la siguiente vez que el usuario la abre; sobreviven a que la extensión y la aplicación se cierren antes de la entrega. iOS no proporciona ninguna API compatible para que una extensión Share pase a primer plano o lance su aplicación contenedora. Por tanto, esta transferencia no abre automáticamente la aplicación.

## App Clips

Un App Clip es una pequeña parte de una aplicación iOS que se ejecuta desde un enlace, un código o una etiqueta NFC sin instalar la aplicación. `app_clip` compila uno dentro del paquete de iOS, a partir de un paquete `main` propio para enlazar únicamente lo que muestra:

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

El clip lee el enlace que lo abrió con `mobile.OpenedURL`, que cambia cuando otro enlace lo abre de nuevo, y `mobile.IsAppClip` indica si el código se ejecuta como tal. El sistema descarga un clip de hasta 15 MB, o 100 MB a partir de iOS 17 cuando solo lo abren enlaces, y `build` rechaza uno mayor; un clip que enlaza `ui` ocupa unos 11 MB. `dev -target ios_simulator -clip https://example.com/order?table=12` ejecuta únicamente el clip en el simulador, abierto desde ese enlace; `-target ios` lo ejecuta en un iPhone e imprime el código QR del enlace: añade el enlace en Ajustes > Desarrollador > Experiencias locales y luego escanéalo con la cámara. Usa `-release` si los símbolos de desarrollo hacen que el clip supere el límite de tamaño del QR. Apple firma App Clips únicamente para equipos del Apple Developer Program, no para equipos personales.

`dev -target ios` y `build -run -target ios` también conservan el clip dentro de la aplicación completa: Xcode lo firma como un destino separado y lo incrusta antes de firmar la aplicación. La firma automática necesita una cuenta de equipo de pago autenticada en Xcode, con aprovisionamiento tanto para la aplicación como para el clip. Para el App Store, habilita App Clips para `<id>`, firma el clip con `sign.clip_profile` y sirve el archivo `apple-app-site-association` de los dominios. El ejemplo `examples/appclip` del repositorio es una cafetería cuyo clip realiza pedidos en una mesa.

Para pasar un pedido u otros datos locales a la aplicación completa, configura un grupo explícito junto a `app_clip`:

```yaml
apple:
  app_group: group.dev.example.hello
```

El clip y la aplicación completa comparten entonces `cx.DataDir()` y `cx.Storage()` en el contenedor del grupo. Los archivos bajo el directorio de datos y las entradas clave-valor que escribe el clip están disponibles cuando se inicia la aplicación completa; `cx.LogsDir()` sigue ese directorio, mientras que cada paquete conserva su propia caché. La firma de Xcode reclama el grupo para ambos destinos; al usar perfiles, habilita el mismo grupo para ambos App ID y concédelo en `sign.profile` y `sign.clip_profile`. Una concesión ausente rechaza la firma, y un grupo inaccesible detiene el arranque. Un directorio de datos explícito del anfitrión sigue teniendo prioridad.

Sin `apple.app_group`, cada paquete conserva su propio almacenamiento en zona aislada. Habilitar el ajuste no migra los datos almacenados previamente en esas zonas aisladas, y las aplicaciones con solo widgets mantienen su ubicación de almacenamiento existente. Guarda los secretos compartidos en el llavero en lugar de almacenamiento plano. El ejemplo de la cafetería persiste el pedido de su clip y lo muestra en la aplicación completa.

Desde una acción explícita del usuario dentro del clip, llama a `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` para pedir a StoreKit que recomiende su aplicación completa correspondiente. `AppClipOverlayBottomRaised` deja espacio para una barra inferior. La función devuelta descarta esa solicitud; la limpieza del ámbito también la descarta, y una solicitud más antigua no puede descartar una más reciente. Las llamadas fuera de un App Clip nativo de iOS no hacen nada. El App Store decide si puede cargar y mostrar la recomendación, por lo que la llamada no informa ni de una oferta mostrada ni de una instalación. Mantén utilizable la tarea del clip sin instalar la aplicación completa. [Guía de superposición de Apple](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## Widgets y Live Activities

`build` y `dev` compilan con el compilador Swift de Xcode la extensión que dibuja los widgets y Live Activities de la aplicación dentro de los paquetes de macOS e iOS, sin ningún paso separado. En iOS, la aplicación y sus widgets comparten un grupo de aplicaciones: `-run` en un iPhone hace que Xcode firme ambos y registre el grupo; para un IPA, habilítalo tanto para `<id>` como para `<id>.widgets`, y firma la extensión con `sign.widgets_profile`. Los APK y AAB independientes de Android incluyen los proveedores de App Widget y los recursos de `widgets`; el entorno de ejecución Java precompilado dibuja sus líneas temporales sin necesidad de SDK ni compilador Java en las compilaciones de aplicaciones. Android 16 muestra las Live Activities como Live Updates, que no necesitan extensión. [Widgets](../widgets.md) y [Live Activities](../live-activities.md) cubren su configuración y API.
