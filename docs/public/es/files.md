---
title: Archivos y almacenamiento
description: Elige y guarda fotos y archivos, lee recursos incluidos, guarda ajustes y datos, sincroniza en la nube y guarda secretos.
group: Funciones de plataforma
order: 67
---

## Fotos y archivos

`cx.PickImages` muestra el selector de fotos del sistema y responde con `core.PickedFile`, cuyos bytes, nombre, tipo y tamaño en píxeles lee la aplicación. `cx.TakePhoto` muestra la cámara donde la plataforma tiene una; `cx.Env().CanTakePhoto` indica si la tiene. En macOS, Windows y Linux muestra la vista previa de la cámara del escáner con un botón Hacer foto. `cx.ScanCode` abre una vista previa de la cámara y responde con el primer código que lee, un código QR salvo que `ScanOptions.Kinds` pida otros, o nil cuando el usuario la cierra; `cx.Env().CanScanCode` indica si la plataforma tiene un escáner: en dispositivos macOS, iOS y Android con cámara, equipos Windows que tengan una, escritorios Linux con el portal Camera y `pipewiresrc` de GStreamer, y navegadores con `getUserMedia` y `BarcodeDetector`. macOS presenta una hoja cuando la ventana que lo solicita es visible, Windows y Linux un modal sobre la ventana, y la web una superposición sobre la página. Pon `NSCameraUsageDescription` en `apple.info` para macOS e iOS, y `CAMERA` en `android.permissions` para Android. Android, Windows y Linux leen todos los tipos salvo PDF417. Trata el texto del código como entrada no fiable.

En tvOS, `PickImages` responde sin imágenes y `TakePhoto` devuelve `core.ErrNoCamera`; NSGo no proporciona el selector de Cámara de Continuidad.

En las pruebas, `nsgotest.App.PickImages`, `nsgotest.App.TakePhoto` y `nsgotest.App.ScanCode` reciben registros `nsgotest.ImagePick` para las selecciones y capturas y registros `nsgotest.CodeScan` para los escaneos, y responden en lugar de la interfaz del sistema. Los ganchos funcionan sin interfaz gráfica y en los anfitriones `nsgo test -target` compatibles. `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` da una cámara a un destino que no la tiene.

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` selecciona archivos de cualquier tipo, `cx.PickDirectories` selecciona carpetas como un `fs.FS`, y `cx.SaveFile` guarda un archivo o bytes mediante el cuadro de diálogo de guardado del sistema. Ambos selectores aceptan un `Title`, una etiqueta `Button` y una carpeta `Start`, y `PickFilesOptions.TypesName` da nombre al menú de tipos, de modo que una aplicación puede mostrarlos en su propio idioma; son indicaciones, que macOS, Windows y Linux siguen, iOS solo para `Start`, y Android y la web en absoluto. `cx.PickScreenColor` selecciona un color en cualquier lugar de la pantalla donde `cx.Env().CanPickScreenColor()` es true: macOS, Windows, Linux con el portal Screenshot del escritorio y navegadores con `EyeDropper`.

Establece `core.SaveOptions.Start` en una carpeta absoluta existente para abrir allí el cuadro de diálogo de guardado en macOS, Windows, Linux e iOS. Con una indicación vacía o inutilizable, o en otros destinos, el sistema elige la carpeta.

Establece `core.SaveOptions.Accept` para validar el destino elegido antes de escribir. Se ejecuta en la goroutine del motor. Devolver un error deja el destino intacto. En macOS, Windows y en el selector GTK dentro del proceso en Linux, el cuadro de diálogo muestra el motivo y permite al usuario elegir otra ruta. Cancelar tras un rechazo informa de `saved == false`, la ruta rechazada y el error. En Android y en el portal de escritorio de Linux, un rechazo completa el guardado con ese resultado. Android permite al usuario elegir una carpeta y proporciona un URI de árbol con el nombre de archivo solicitado como su parámetro de consulta `name`. Crea el documento tras la aprobación e informa del URI del nuevo documento si tiene éxito. La plataforma abandona la escritura si la comprobación no responde en cinco segundos. iOS y HarmonyOS informan de un error en los guardados que requieren una comprobación. La web no tiene ruta de destino y usa su flujo de guardado habitual.

En las pruebas sin interfaz gráfica, `App.PickFiles`, `App.PickDirectories` y `App.SaveFile` reciben registros `nsgotest.FilePick`, `nsgotest.DirectoryPick` y `nsgotest.FileSave`. Los mismos registros están en `app.FilePicks`, `app.DirectoryPicks` y `app.Saves`.

### Recursos incluidos

Pon archivos en el directorio `resources/` de la aplicación y usa `cx.ReadAsset("asset:maps/level.bin", done)` para leerlos desde Go. La función de retorno recibe `([]byte, error)` en la goroutine del motor tras la lectura y se descarta si su propietario desaparece o se vuelve a ejecutar. Usa `errors.Is(err, core.ErrAssetNotFound)` para identificar los archivos que faltan. La lectura carga el archivo completo en memoria.

## Almacenamiento

`cx.Storage()` es el almacenamiento clave-valor de la aplicación, guardado en el dispositivo y compartido por todos los grafos de la aplicación. Las lecturas son síncronas y, leídas dentro de un cálculo, lo suscriben a los cambios; `SetItem` devuelve un `core.StorageFullError` al superar la cuota (`core.StorageQuota`, 5 MiB de forma predeterminada). Es un archivo sin cifrar que cualquier programa del usuario puede leer, así que guarda los tokens y las contraseñas en [secretos](#secretos).

`cx.Store()` devuelve el almacén subyacente, para un anfitrión que crea otra raíz con `core.RootOptions.Storage`, como uno que ejecuta un complemento en una goroutine propia: ambas raíces comparten entonces las entradas de la aplicación y lo que se guarda en el dispositivo. Es el almacén completo, no la partición que `cx.ProvideStorage` da al código que la aplicación no escribió.

Un anfitrión que proporciona su propia persistencia llama a `core.NewStore(backend)` con un `core.StorageBackend`: `Load() (map[string]string, error)` carga una vez, y `Write(core.StorageChange)` recibe los cambios en orden. Haz un switch sobre `change.Op` (`core.StorageSet`, `core.StorageRemove`, `core.StorageClear`) y usa `change.Key` y `change.Value`. Pasa `nil` para un almacenamiento que solo se mantiene en memoria.

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` enumera las claves, `RemoveItem` elimina una y `Clear` vacía el almacenamiento. `cx.DataDir()` y `cx.CacheDir()` dan las carpetas de la aplicación para archivos para los que el almacenamiento clave-valor es demasiado pequeño; `cx.LogsDir()` da el directorio de la plataforma para los archivos de registro, y un `Scope.ProvideStorage` da a un subárbol una partición propia.

Un App Clip de iOS y su aplicación completa comparten estas ubicaciones de datos y almacenamiento cuando se configuran `app_clip` y un `apple.app_group` explícito; sus cachés siguen separadas. Activar el grupo no migra los datos existentes del entorno aislado. [Almacenamiento de App Clip](building/integration.md#app-clips) trata la configuración y la firma.

En HarmonyOS, las operaciones de archivo de Go como `os.ReadFile`, `os.WriteFile` y `os.Rename` funcionan en estos directorios y en `os.TempDir()`. Las rutas relativas empiezan en el directorio de archivos. Los bloqueos de archivo consultivos y los enlaces simbólicos no están disponibles.

### Las carpetas del usuario

`desktop.UserDir(cx, desktop.DownloadsDir)` devuelve la ruta de una de las carpetas del usuario: `DocumentsDir`, `DownloadsDir`, `DesktopDir`, `PicturesDir`, `MusicDir` o `VideosDir`. Consulta al sistema cada vez, así que sigue a una carpeta que el usuario haya movido: las carpetas del directorio personal en macOS (`Movies` para los vídeos), las carpetas conocidas en Windows, incluidas las de OneDrive, y los directorios de usuario XDG en Linux. Puede que la carpeta aún no exista. Los teléfonos, la web y HarmonyOS no tienen carpetas así a las que una aplicación llegue por ruta, ni tampoco Linux para una carpeta que `user-dirs.dirs` omite: `UserDir` devuelve `core.ErrUserDirUnavailable`, y la aplicación se lo pide al usuario con `cx.PickDirectories` o `cx.SaveFile` en su lugar.

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

Las pruebas nunca obtienen las carpetas del usuario: cada una es un directorio vacío dentro del directorio temporal de la prueba, y `nsgotest.UserDirs(map[core.StandardDir]string{…})` las fija, y una carpeta omitida queda no disponible.

### Informes de fallos

Las compilaciones nativas de publicación guardan las trazas de fallos de Go en `cx.LogsDir()/crashes`. Apple registra las excepciones de Objective-C no capturadas, Android registra las excepciones de Java no capturadas y Windows registra las excepciones SEH que llegan a su filtro de nivel superior. Enumera los informes pendientes en el siguiente inicio con `cx.CrashReports()`. Cada informe identifica la versión, la compilación y la plataforma que lo produjo. Llama a `Open()` para leer el texto de diagnóstico, cierra el lector y luego llama a `Acknowledge()` para eliminar el informe cuando la aplicación lo haya procesado. Ejecuta estas operaciones de archivo en una goroutine.

## Espacio en disco

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` consulta de forma asíncrona el volumen que contiene `cx.DataDir()` y llama a la función de retorno en la goroutine del motor. `Total` es la capacidad que informa el sistema, `Available` es lo que la aplicación puede usar para una operación solicitada por el usuario, y `Opportunistic` es lo que puede usar para cachés y precarga. Los tres están en bytes. `Available` incluye el espacio que el sistema recupera bajo demanda donde informa de esa cifra. Las plataformas con una única cifra de espacio libre la devuelven en ambos campos. En la web, `Total` es la cuota de almacenamiento estimada por el navegador para el origen y `Available` es la parte sin usar. Cuando el servicio no está disponible, devuelve `core.ErrDiskSpaceUnavailable`.

Las compilaciones de Apple requieren que `apple.privacy.accessed_apis` en `nsgo.yaml` declare `NSPrivacyAccessedAPICategoryDiskSpace`. Declara `E174.1` para comprobar el espacio antes de escribir o para liberar archivos cuando queda poco espacio, con un cambio que el usuario pueda observar. Declara `85F4.1` para mostrar al usuario el espacio disponible. La aplicación debe seguir las restricciones de Apple sobre el uso y la compartición de las lecturas. Una compilación sin la categoría devuelve `core.ErrNotDeclared`. [Motivos aprobados por Apple](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

Establece la respuesta de una prueba con `nsgotest.DiskSpace(space, err)`.

## Almacenamiento en la nube

El paquete `cloud` sincroniza entre dispositivos pequeñas entradas clave-valor (`cloud.Get`, `cloud.Set`, `cloud.Delete`, `cloud.Keys`) y archivos más grandes o instantáneas de partidas guardadas (`cloud.ReadFile`, `cloud.WriteFile`, `cloud.DeleteFile`, `cloud.ListFiles`): el almacén clave-valor de iCloud y los contenedores de documentos ubicuos en macOS e iOS, y Saved Games de Google Play Games en Android.

Cada operación entrega su función de retorno en la goroutine del motor y la omite si `cx` se ha desechado. `cx.Env().CanUseCloudStorage()` informa de si el almacenamiento en la nube está disponible; cuando el usuario no ha iniciado sesión, faltan los entitlements o la plataforma no tiene un backend nativo en la nube (Windows, Linux y la web), cada llamada devuelve `cloud.ErrUnavailable` y nunca descarta escrituras en silencio.

```go
if cx.Env().CanUseCloudStorage() {
	cloud.WriteFile(cx, "saves/slot1.sav", saveBytes, func(err error) {
		if err != nil {
			status.Set(err.Error())
		}
	})
}

cloud.WatchChanges(cx, func(ev cloud.ChangeEvent) {
	reload(ev.Keys, ev.Files)
})

cloud.OnConflict(cx, func(c cloud.Conflict) {
	_ = c.Resolve(mergeSaves(c.Local, c.Remote))
})
```

`cloud.WatchChanges` y `cloud.OnConflict` entregan en la goroutine del motor los cambios externos desde varios dispositivos y los conflictos de versión, y se limpian automáticamente cuando `cx` se desecha. Leer un archivo en conflicto devuelve un `*cloud.ConflictError` (que coincide con `errors.Is(err, cloud.ErrConflict)`).

Para activar los entitlements de iCloud de Apple en `nsgo build`, añade una sección `cloud:` (o `icloud:`) a `nsgo.yaml`:

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

El perfil de firma debe conceder las capacidades de iCloud que solicitas. En macOS solo las compilaciones para la Mac App Store (`sign.macos_profile`) llevan iCloud, ya que macOS lo concede solo con un perfil de aprovisionamiento; una compilación Developer ID lo omite con una advertencia. En Android, el almacenamiento en la nube necesita el SDK de Play Games Services v2 en la aplicación y un jugador que haya iniciado sesión.

En tiendas de escritorio como Steam, Steam Auto-Cloud sincroniza `cx.DataDir()` directamente sin código adicional: sigue escribiendo allí los archivos de partida locales y deja que Steam sincronice el directorio.

En las pruebas, `nsgotest` da a cada aplicación un almacén en la nube aislado en memoria: cambia la disponibilidad con `nsgotest.CloudAvailable` o `app.SetCloudAvailable`, simula actualizaciones externas desde varios dispositivos con `app.SimulateCloudChange` y prueba la resolución de conflictos con `app.SimulateCloudConflict`.

## Secretos

`cx.Secrets()` es el almacén seguro de la aplicación, para tokens de actualización, claves de API y contraseñas: `Get`, `Set` y `Delete` de una cadena por cuenta, que la plataforma protege. Una cuenta inexistente se lee como `("", false, nil)`, y donde la plataforma no tiene un almacén seguro, como en la web, cada llamada devuelve `core.ErrSecretsUnavailable`; NSGo nunca recurre a un almacenamiento sin protección. El sistema puede hacer esperar una llamada, como cuando un llavero pregunta al usuario, así que hazlas fuera de la goroutine del motor y devuelve el resultado con `cx.Post`.

```go
secrets := cx.Secrets()
go func() {
	token, ok, err := secrets.Get("refresh-token")
	cx.Post(func() {
		if err == nil && ok {
			login(token)
		}
	})
}()
```

| Plataforma | Dónde se guarda un secreto |
| --- | --- |
| macOS | Una contraseña genérica del llavero de inicio de sesión: `kSecAttrService` es el servicio, `kSecAttrAccount` la cuenta |
| iOS, tvOS, watchOS | Una contraseña genérica del llavero, de la misma manera |
| Windows | Una credencial genérica del Administrador de credenciales cuyo destino es `service/account`, de 2560 bytes como máximo |
| Linux | Un elemento del Secret Service (GNOME Keyring, KWallet) con los atributos `service` y `account`; no disponible donde la sesión no ejecuta ninguno |
| Android | Cifrado con una clave AES del Android Keystore, en los archivos privados de la aplicación, fuera de las copias de seguridad; las lecturas también recurren a los valores que `expo-secure-store` cifró en sus `SharedPreferences` de `SecureStore` |
| Miniprogramas de WeChat | Almacenamiento cifrado por la plataforma (`wx.setStorage` / `wx.getStorage` con `encrypt: true`, biblioteca base 2.21.3+); no disponible en bibliotecas base anteriores |
| Web, otros miniprogramas | No disponible (`core.ErrSecretsUnavailable`): los navegadores no tienen un almacén de secretos de cliente protegido por el sistema operativo (guarda las sesiones web en cookies `HttpOnly` establecidas por el servidor), y los miniprogramas de QQ, Alipay y Douyin carecen de almacenamiento cifrado |

El servicio es el ID de la aplicación (`core.App().ID`) de forma predeterminada. Una aplicación que procede de otro framework mantiene la sesión iniciada de sus usuarios nombrando los elementos que escribió ese framework: `Service` y, en las plataformas de Apple, `AccessGroup` y `Accessible`. En Android, establece `Service` en el `keychainService` de `expo-secure-store` (`"key_v1"` de forma predeterminada) para leer los valores que cifró en `SharedPreferences`; escribir o eliminar borra la entrada migrada. En iOS, `core.SecretAfterFirstUnlock` permite que el trabajo en segundo plano lea un elemento mientras el teléfono está bloqueado, y una accesibilidad `ThisDeviceOnly` lo mantiene fuera de las copias de seguridad. En macOS, un `AccessGroup` mueve los elementos al llavero de protección de datos, lo que requiere una compilación firmada por un equipo cuyo entitlement `keychain-access-groups` incluya el grupo, configurado en `macos.entitlements` en `nsgo.yaml` tanto para compilaciones de la Mac App Store como Developer ID.

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` guarda los secretos de una aplicación en memoria, en `App.Secrets`, y `nsgotest.Secrets` inicia una prueba con algunos, de modo que una prueba nunca toca el llavero de la máquina.
