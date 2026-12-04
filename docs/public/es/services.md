---
title: Servicios de plataforma
description: Alertas, el portapapeles, abrir enlaces y archivos, iconos de menú, el ciclo de vida de la app, la batería, la orientación y los gestos del sistema.
group: Funciones de plataforma
order: 64
---

## Alertas y el portapapeles

`cx.ShowAlert` muestra la alerta o la hoja de acciones de la plataforma. Sus `Actions` se devuelven por índice, y un rol dibuja los botones de cancelación y destructivos al modo de la plataforma. En macOS, las alertas y los selectores de archivos usan una hoja mientras su ventana es visible. Una ventana oculta, minimizada o fuera de pantalla, o una aplicación de la bandeja sin ventana, abre en cambio el cuadro de diálogo por separado. Cerrar la ventana que lo solicitó cancela sus cuadros de diálogo.

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

`SetClipboard` escribe texto y `SetClipboardImage` una imagen. `ReadClipboard`, `ReadClipboardImage` y `ReadClipboardFiles` responden de forma asíncrona, y `HasClipboardText` y `HasClipboardImage` leen lo que contiene el portapapeles sin aviso de pegado. `core.FileFromURL` abre como `core.File` las URL que dan `ReadClipboardFiles` y `View.OnFileDrop`: URL `file:` y, en la web, URL `blob:`.

tvOS no tiene portapapeles público. Las escrituras en el portapapeles se ignoran, las lecturas no devuelven contenido y las comprobaciones de presencia devuelven false.

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

En macOS y Windows, `ReadClipboardItems` da una instantánea de todas las representaciones en bytes disponibles, hasta 48 MiB. Cada elemento lleva valores `ClipboardRepresentation` ordenados con un `Type` nativo y sus `Data` sin procesar, incluidos los formatos que solo indican presencia, con datos vacíos. `ClipboardFormats` enumera los nombres de formato nativos sin copiar su contenido. Para restaurar una instantánea, pásala a `WriteClipboardItems` junto con una función de retorno opcional que recibe el error de escritura. Un slice vacío vacía el portapapeles. Compara la igualdad de los valores de `ClipboardChangeCount` para detectar una nueva copia, incluso cuando el texto copiado es idéntico.

macOS conserva los límites entre elementos y los nombres de tipo del portapapeles. Windows usa un único elemento y conserva los nombres Win32 respaldados por bytes, como `CF_HDROP`, y los formatos registrados, como `Rich Text Format`. Al escribir combina los elementos con formatos distintos y usa un byte cero para un contenido vacío. Se omiten los identificadores GDI, los formatos de visualización por el propietario y los ID de formato numéricos privados. En otras plataformas, las funciones de retorno de lectura y escritura reciben `CodeUnavailable` y la del recuento recibe `-1`.

## Abrir enlaces y archivos

`cx.OpenURL` abre una URL en el navegador o la aplicación del sistema, y `core.CheckURL` indica qué rechaza: sin esquema, más de 16 KiB, espacios, una dirección web sin host, y `javascript:`, `data:`, `blob:`, `file:`, `about:` y `asset:`.

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

`cx.OpenFile` abre un archivo que tiene la aplicación en la aplicación asociada a su tipo, y `cx.Share` muestra la hoja para compartir del sistema para archivos, texto o ambos en macOS, iOS, Android, Windows, Linux (a través del portal de escritorio o del gestor de archivos) y la web (`navigator.share`). Un `core.SharedFile` es una ruta en disco —o, para `Share` en la web y en cualquier lugar donde un archivo se mantenga en memoria, sus bytes `Data`— con el nombre y el tipo que ve la otra aplicación. En los escritorios, `desktop.RevealFile` muestra un archivo o una carpeta seleccionados en Finder, el Explorador o el gestor de archivos, y `desktop.TrashFile` lo mueve a la Papelera; nunca elimina de forma permanente: responde `core.ErrNoTrash` y deja el elemento en su sitio cuando el volumen no tiene papelera o la papelera no lo conservaría, como un archivo mayor que la Papelera de reciclaje.

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

`mobile.OnShared(cx, func(items []mobile.SharedItem) { ... })` recibe texto y archivos para [`android.share_types`](building/integration.md#elementos-compartidos-entrantes-en-android) o [`apple.share_types`](building/integration.md#elementos-compartidos-entrantes-en-ios). Los contenidos compartidos en Android pueden iniciar la aplicación; iOS los pone en cola en un App Group hasta que la aplicación está activa o el usuario la abre de nuevo. Los contenidos compartidos pendientes esperan al primer manejador. iOS conserva el lote de la bandeja de entrada hasta que la función de retorno termina; la entrega es al menos una vez aunque el proceso finalice. El texto llega en `Text`, y los archivos llegan como copias legibles en caché con `Path`, `Name` y `MIME`. Mueve o copia un archivo a un almacenamiento persistente si debe sobrevivir a la caché.

`desktop.LookUp` muestra el panel de diccionario del sistema para un texto, como hace un toque con tres dedos en macOS, dibujado sobre un recuadro de una vista: el texto y el recuadro de una selección con la `Ref` de su vista `Selectable`. `desktop.CanLookUp` indica si puede hacerlo, en una ventana en macOS; Windows, Linux y la web no tienen ese panel. En las pruebas, `nsgotest.App.LookUps` enumera los paneles mostrados donde `nsgotest.Environment` establece `CanLookUp`.

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

`desktop.QuickLook` solicita vistas previas de archivos, empezando por un índice, y actualiza los archivos cuando se vuelve a llamar mientras el panel está abierto. `desktop.CanQuickLook` informa de la disponibilidad en una ventana propia de la aplicación en macOS y Windows, y en Linux cuando la sesión expone el servicio D-Bus de GNOME Sushi en ejecución o activable. Windows usa el controlador de vista previa registrado para el tipo de archivo; los formatos admitidos dependen de los controladores o el visor instalados. Un resultado true significa que se hizo la solicitud a la plataforma, no que esta mostrara el archivo.

Espacio o Escape cierran el panel. Las teclas de flecha seleccionan archivos de la solicitud en Windows y en las versiones de Sushi que informan de la selección y la propiedad en X11. En Wayland, Linux abre actualmente una vista previa sin ventana padre; el cierre automático con el propietario y la selección con flechas no están disponibles. Los visores específicos de KDE y la web no son compatibles.

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

## Iconos de menús nativos

`desktop.MenuItem.Icon` muestra un icono junto a un elemento en los menús de la aplicación, del Dock, de la bandeja y emergentes en macOS, Windows y Linux. Un `desktop.MenuIcon` acepta un icono vectorial analizado (`SVG`, como `lucide.Folder()`), bytes de imagen codificados (`Data`, PNG, JPEG, GIF, WebP o SVG) o un `core.ImageSource` local, de recurso o de píxeles (`Source`). Establecer `Template` tiñe una imagen monocroma con el color del texto del menú, siguiendo la apariencia clara y oscura (y el estado de resaltado en macOS); los iconos `SVG` monocromos se tratan como plantillas de forma predeterminada.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

Los iconos se cargan de forma síncrona desde fuentes locales; las URL remotas y las imágenes no válidas dejan el elemento sin icono. Las etiquetas de menú, los atajos y los indicadores de casilla y de opción conservan su comportamiento nativo.

En las pruebas, `nsgotest.MenuItem.Icon` registra el icono de cada elemento en `app.Menu`, `app.DockMenu` y `app.PopupMenu`.

## Ciclo de vida y dispositivo

`cx.Env().Lifecycle()` indica si la aplicación está activa, inactiva o en segundo plano: en los escritorios, la ventana en la que está `cx`, de modo que el contenido de una ventana minimizada puede pausarse mientras otra ventana se muestra, y en el ámbito propio de la aplicación, todas sus ventanas en conjunto. `desktop.Minimized(cx)` indica si esa ventana está minimizada, y `desktop.FrontmostApp(cx)` qué aplicación está en primer plano en el escritorio, incluida la propia aplicación, y si su ventana está a pantalla completa, tal como la sigue una mascota de escritorio o un registrador de tiempo; `desktop.CanReadFrontmostApp(cx)` indica si se sigue, en macOS, Windows, X11 y compositores Wayland compatibles. `cx.OnQuit` limpia al salir, sea cual sea la forma de salir, con 200 ms para su trabajo. `desktop.OnQuitRequest` puede cancelar o aplazar un elemento de menú Salir del escritorio o `desktop.RequestQuit(cx)`. En macOS, Windows y Linux también se ejecuta después de `OnClosing` cuando cerrar una ventana terminaría la aplicación. `desktop.RequestRestart(cx)` consulta a los mismos manejadores antes de reiniciar; `desktop.Restart(cx)` sigue siendo inmediato. Los reinicios del actualizador en Linux y Windows también consultan, de modo que guardar puede cancelarlos o aplazarlos. Cuando el sistema informa de un cierre de sesión, un reinicio o un apagado, `q.Forced()` es true y la aplicación continúa a través de `OnQuit`. Comprueba `Forced()` antes de pedir una decisión al usuario. `cx.SetAppearance` fuerza el modo claro u oscuro, `cx.SetLocale` elige el idioma, `cx.OnKey` vincula un atajo de teclado, que reposa mientras lo que muestra su propietario está oculto o bajo un cuadro de diálogo salvo que `core.KeyOptions{OverModals: true}` lo mantenga, que toma su tecla antes que el menú de la aplicación salvo que `YieldsToMenu` la deje a un elemento de menú habilitado que tome el mismo atajo donde está el foco (mientras un campo de texto o una vista web tiene el foco, un elemento `MenuNotEditing` deja su tecla al vínculo y la retiene de los elementos posteriores con el mismo atajo, y el menú de Linux no toma ninguna tecla pulsada sin Control, Alt o una tecla de logotipo, así que allí el vínculo conserva esa tecla), que funciona en la ventana en la que está `cx` salvo que `AllSurfaces` lo vincule en todas las ventanas y paneles de la aplicación, también en los que se abran después, para un atajo de toda la aplicación, que reposa en todos ellos mientras lo que muestra su propietario está oculto en la ventana en la que está vinculado, y que deja a un control enfocado las teclas que usa, a un botón su Retorno y Espacio y a un control deslizante, una barra de pestañas o un grupo de opciones sus flechas, salvo que se vincule con `core.KeyAlways` o `core.KeyNotEditing`; `cx.OnOpenFiles` recibe los documentos abiertos en macOS, Windows, Linux e iOS. iOS importa los archivos normales a un almacenamiento temporal propiedad de la aplicación; muévelos a `cx.DataDir()` para conservarlos. En macOS, cerrar la ventana que proporcionó el menú de la aplicación restaura el menú de la ventana superviviente más reciente, o el predeterminado cuando no queda ninguna.

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

En Wayland, el seguimiento de la aplicación en primer plano requiere la versión 2 o posterior del protocolo wlr foreign-toplevel del compositor; otros compositores informan de `CanReadFrontmostApp` como false. Su ID es el ID de aplicación de Wayland, su nombre procede de la entrada de escritorio cuando está disponible y su PID es 0. Las aplicaciones empaquetadas de Windows usan su AUMID en lugar de una ruta de frame-host. macOS sigue el estado de presentación a pantalla completa de AppKit en lugar de deducirlo del tamaño de la ventana.

`cx.Env().DeviceName()` es el nombre que el usuario dio al dispositivo, y `cx.Env().DeviceModel()` su modelo de hardware, como `Mac15,7`, `iPhone15,2` o `Google Pixel 8`, de modo que una aplicación puede distinguir dos dispositivos emparejados. macOS, Android, Windows y Linux dan ambos; iOS da el modelo, y el nombre solo a una aplicación con el entitlement de Apple para el nombre del dispositivo asignado por el usuario. watchOS da su identificador de hardware, HarmonyOS su nombre comercial o modelo de producto, y los miniprogramas la marca y el modelo de la plataforma; esos destinos dejan vacío el nombre asignado por el usuario. La web no da ninguno de los dos. Las pruebas los establecen con `nsgotest.Environment`.

`cx.Env().ThermalState()` informa de `core.ThermalNominal`, `ThermalFair`, `ThermalSerious` o `ThermalCritical` en las plataformas de Apple y en Android API 29 o posterior. `cx.Env().LowPowerMode()` informa de `core.LowPowerOn` o `LowPowerOff` en las plataformas de Apple, Android, Windows y sesiones de Linux con power-profiles-daemon. Donde el sistema no da ningún valor, las lecturas devuelven `ThermalUnknown` y `LowPowerUnknown`. Cada lectura sigue los cambios de forma independiente, de modo que una aplicación puede ajustar su carga de trabajo mientras se ejecuta. En las pruebas, establece `ThermalState` y `LowPowerMode` en `core.Environment` mediante `nsgotest.Environment` o `app.SetEnvironment`.

## Mantener la pantalla encendida

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` mantiene la pantalla encendida hasta que se ejecuta la función de liberación devuelta o se desecha el ámbito actual. En Android la retención se aplica mientras la aplicación es visible. En la web funciona en un contexto seguro con compatibilidad con Screen Wake Lock, y la página vuelve a solicitar el bloqueo cuando se hace visible. Safari puede requerir una pulsación o una tecla antes de conceder la primera solicitud. Las retenciones solo del equipo no tienen efecto en estas dos plataformas.

## Orientación de la interfaz

Llama a `cx.RequestOrientation(core.OrientationLandscape)` en el ámbito de un reproductor a pantalla completa para pedir a iOS, Android, HarmonyOS o al navegador la orientación horizontal. Tiene efecto la solicitud más reciente cuyo ámbito sigue vivo. Cuando ese ámbito termina, se reanuda la solicitud anterior o la aplicación vuelve a su política de orientación habitual.

En iOS 16 y posterior, la solicitud puede girar la interfaz de inmediato. En versiones anteriores de iOS restringe la siguiente rotación del sistema. Las `IOS.SupportedOrientations` de un modal presentado tienen prioridad. En Android y HarmonyOS, una combinación de direcciones verticales y horizontales que el sistema no puede representar se reduce a una única dirección permitida, dando preferencia a la que ya se muestra. Android puede ignorar las solicitudes de orientación en los modos de pantalla grande o de varias ventanas.

En una aplicación web, llama a `desktop.ToggleFullScreen(cx)` desde un manejador de pulsación que abra el ámbito del reproductor. El navegador entra en pantalla completa a partir de la pulsación y luego NSGo aplica la solicitud de orientación del reproductor. Salir de la pantalla completa libera el bloqueo. La consola del navegador informa de las operaciones no admitidas y de los rechazos.

`nsgotest.App.Orientation` registra la última máscara solicitada, con cero para la política de orientación habitual.

## Gestos de borde del sistema

Un juego con controles táctiles en el borde de la pantalla puede llamar a `mobile.DeferSystemGestures` mientras los controles están activos. Usa la función devuelta para liberar la solicitud antes de tiempo. También termina cuando se limpia su ámbito. Las solicitudes de varios ámbitos en la misma ventana se combinan.

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

iOS usa los bordes físicos de la pantalla. Android 10 y posterior usan rectángulos en puntos de superficie medidos desde la esquina superior izquierda. Mantén los rectángulos alrededor de los controles que los necesitan. Android se reserva su gesto de inicio y limita el área que una aplicación puede excluir del gesto Atrás. `nsgotest.App.SystemGestures` da a las pruebas la solicitud combinada actual en su superficie principal. Usa `Surface.SystemGestures()` para otra ventana.

## Superposiciones en Android

`mobile.OpenOverlay` muestra una vista de la aplicación sobre otras aplicaciones en Android, un árbol propio que comparte las señales de la aplicación, y un servicio en primer plano mantiene la aplicación en ejecución mientras se muestra. La aplicación incluye `SYSTEM_ALERT_WINDOW` en `android.permissions`, y el usuario lo concede en los ajustes del sistema, que abre `mobile.RequestOverlayPermission`; sin él, la superposición termina de inmediato y `OnEnd` oye el motivo. Recibe toques, pero deja las teclas y los toques a su alrededor a la aplicación en primer plano, salvo que sea `Focusable` o `Passive`, y se mueve con `desktop.SetWindowFrame` desde su contenido. Las demás plataformas no abren ninguna.

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```

## Siguiente

- [Notificaciones](notifications.md): permiso, insignias y pulsaciones.
- [Formularios](forms.md): campos de texto y el teclado.
- [Integración](embedding.md): servicios que una aplicación anfitriona da a su aplicación integrada.
- [Compilar y distribuir](building/index.md): los permisos y archivos que necesita un paquete.
