---
title: Ventanas y paneles
description: Ajusta el tamaño, la posición y el nivel de las ventanas de escritorio, abre paneles e iconos de bandeja, registra atajos globales y lee el puntero, las pantallas y la pantalla completa.
group: Funciones de plataforma
order: 65
---

## Tamaño y posición

`desktop.SetWindowConstraints` limita el tamaño del contenido y controla el cambio de tamaño, la minimización y la maximización; establece `WindowOptions.Constraints` al abrir una ventana o usa `nsgo.WindowConstraints` para la ventana principal. Linux aplica máximos no fijos en X11 y elimina los botones de minimizar y maximizar prohibidos de la barra de título nativa de GTK en X11 y Wayland. Wayland actualmente solo admite tamaños fijos como límite superior.

Los cambios de tamaño en el escritorio en macOS, Windows y Linux esperan hasta 16 ms al nuevo diseño antes de dibujar. Mantén rápidos los cálculos reactivos y los manejadores de eventos para que el diseño pueda cumplir ese plazo; realiza la E/S lenta en una goroutine y publica los resultados mediante `cx.Post`. Una aplicación ocupada sigue cambiando de tamaño y muestra su diseño cuando se pone al día.

`desktop.SetWindowFrame` mueve una ventana cuando `WindowFrame.Move` es true, usando `X` e `Y` en puntos desde la esquina superior izquierda de la pantalla principal. Las dimensiones sin establecer conservan su tamaño actual. Comprueba `desktop.CanPlaceWindows`: macOS, Windows y Linux en X11 admiten el posicionamiento; una ventana de nivel superior ordinaria de Wayland conserva la posición que le da el compositor. `desktop.Frame` sigue la posición de la ventana nativa en estos escritorios.

En macOS y Windows, `WindowFrame{Animated: true}` lleva suavemente un panel visible a su nuevo marco, incluido el tamaño de un panel acoplado. Los paneles ocultos y el movimiento reducido aplican el nuevo marco de inmediato. Las ventanas ordinarias de macOS usan la animación de AppKit.

`desktop.SetWindowLevel` hace flotar una ventana por encima de las demás, y `desktop.SetWindowWorkspaces(cx, desktop.WindowWorkspacesAll)` o `WindowOptions.Workspaces` la mantiene en todos los espacios de trabajo, como una mascota de escritorio, un HUD o un temporizador: en macOS en todos los Spaces y sobre los espacios a pantalla completa de otras aplicaciones, fuera de Cmd-`, y en Linux en todos los escritorios virtuales de un gestor de ventanas X11. Windows y Wayland la dejan en el espacio en el que se abrió, y `desktop.CanSetWindowWorkspaces` indica si tiene efecto: true en macOS y con un gestor de ventanas X11 que admita `_NET_WM_DESKTOP`. Una ventana principal pasa a todos los espacios de trabajo llamando a `desktop.SetWindowWorkspaces` desde su contenido. En las pruebas, `nsgotest.App.Window` enumera las solicitudes, y `nsgotest.Environment` establece `CanSetWindowWorkspaces`.

Establece `desktop.WindowOptions.Parent` en una ventana abierta de la aplicación para cerrar ambas cuando se cierre la ventana padre. En los escritorios, la ventana hija permanece por encima de su ventana padre y la sigue cuando se oculta o se minimiza; una ventana hija ocultada explícitamente permanece oculta cuando la ventana padre vuelve. En macOS también se centra sobre su ventana padre cuando `Frame` no está establecido y la sigue a pantalla completa.

`WindowOptions.NoShadow` y `desktop.SetWindowShadow(cx, false)` también quitan la sombra a una ventana de Windows con la barra de título oculta, que dibuja su propio marco; una ventana con la barra de título del sistema conserva su marco y su sombra, igual que una ventana de Linux que decora su gestor de ventanas, donde `NoShadow` solo elimina la sombra de las decoraciones propias de GTK.

## Barras de título

Con `desktop.TitleBarHidden`, Windows y Linux ofrecen el menú de la aplicación como menú emergente al pulsar y soltar Alt sola o con F10. Alt con la primera letra o dígito de la etiqueta de un nivel superior abre ese submenú o elige ese comando, en la escritura de la etiqueta. Los vínculos de la aplicación conservan sus teclas; Mayús+F10 sigue siendo la tecla del menú contextual, y las demás combinaciones con Alt quedan para el sistema. Escape cierra el menú emergente y restaura el foco del teclado.

## Ventanas que dejan pasar el puntero

`desktop.SetWindowPointerEvents` deja pasar el puntero a través de una ventana hacia las ventanas que hay debajo, de cualquier aplicación: `WindowPointerNone` en todas partes, como hace una pantalla de visualización frontal, y `WindowPointerPainted` allí donde ninguna vista dibuja algo ni escucha al puntero, como alrededor de una mascota de escritorio que sigue recibiendo pulsaciones, arrastres y clics derechos sobre sí misma; la barra de título que dibuja el sistema cuenta como nada dibujado. `WindowOptions.PointerEvents` y `PanelOptions.PointerEvents` abren así una ventana. Una región `Desktop.WindowDrag` sigue arrastrando dentro de un ancestro pulsable; un control pulsable o de edición más cercano conserva su propia entrada en lugar de arrastrar la ventana. Una ventana que no recibe el puntero no oye pulsaciones, así que la aplicación lo devuelve desde un atajo, un icono de la bandeja u otra ventana. El código que tiene un `Access` necesita `core.AccessOverlay`.

```go
desktop.OpenPanel(cx, desktop.PanelOptions{Width: 600, Height: 400, PointerEvents: desktop.WindowPointerPainted}, Pet)
```

En macOS y Windows, una imagen en una ventana pintada puede establecer `Image.HitTestAlpha` en un valor mayor que 0 y como máximo 1. Por ejemplo, 0.5 recibe el puntero en los píxeles de la imagen que son al menos medio opacos. El umbral también se aplica al `OnPress` de la imagen. Un fondo o un borde de vista sigue contando como pintado. Cero usa toda la vista de imagen, como hacen las imágenes en Linux.

En una ventana pintada de macOS, `Video.HitTestAlpha` aplica el mismo umbral a los fotogramas de vídeo decodificados. Funciona con `Controls` desactivado y una pista de vídeo sin transformar, como HEVC con alfa para una mascota de escritorio. Cero, un fotograma no disponible y los demás anfitriones de escritorio usan los límites de la vista de vídeo.

## Paneles

`desktop.OpenPanel` abre un panel como los que muestra un atajo así o un icono de la bandeja: una ventana sin bordes por encima de las demás. Al igual que `desktop.OpenWindow`, `desktop.NewTray`, `mobile.OpenOverlay`, `audio.NewPlayer`, `audio.LoadSound` y `core.NewHolder`, pertenece directamente al `cx` que pasas y no al propietario del manejador en ejecución, de modo que pasar el ámbito de la aplicación desde el `OnPress` de un botón mantiene viva la ventana, el panel o el reproductor después de que desaparezca el ámbito de ese botón; las primitivas reactivas (`Effect`, `Cleanup`, `AfterFunc`, `OnKey`) pertenecen en cambio al propietario en ejecución, que `cx.Run` cambia. Una tarjeta emergente se dibuja a sí misma en un panel con `Transparent`, que no tiene fondo, marco ni sombra propios, de modo que solo se ven las esquinas redondeadas y la `BoxShadow` de la tarjeta, con espacio para la sombra dentro del panel; `FitContent` ajusta el tamaño del panel a su contenido, hasta `Width` y `Height`, antes de mostrarse por primera vez y a medida que cambia el contenido. `desktop.Transparent` indica si el panel no dibuja ahora nada propio, como ocurre con una ventana transparente, mientras que `desktop.CanMakeWindowsTransparent` solo indica si una ventana podría serlo: donde es false, como en Linux sin compositor, da un fondo al contenido.

En macOS, un panel sin `Transparent` usa esquinas rectas cuando alguna de sus dimensiones es inferior a 24 puntos y recupera sus esquinas redondeadas en tamaños normales.

```go
lookup := desktop.OpenPanel(cx, desktop.PanelOptions{Width: 380, Height: 520, Transparent: true, FitContent: true, HideOnBlur: true}, Card)
desktop.RegisterHotKey(cx, "alt+space", lookup.Toggle)
```

`PanelOptions.Dock` mantiene un panel centrado a lo largo del borde utilizable de una pantalla a través de `Show`, `Focus`, `Toggle` y los cambios de tamaño del contenido. Establece `Edge` en `core.PlaceTop`, `PlaceBottom`, `PlaceLeft` o `PlaceRight`, `Display` en un ID de `Env.Displays` (vacío para la pantalla principal) y `Margin` en la distancia a ese borde en puntos. Un panel acoplado no puede usar `ShowAt` ni `MoveTo`; `SetWindowFrame` solo cambia su tamaño. Un icono de la bandeja lo muestra en su posición acoplada en lugar de bajo el icono.

```go
panel := desktop.OpenPanel(cx, desktop.PanelOptions{
	Width: 320, Height: 80, NoActivate: true,
	Dock: desktop.PanelDock{Edge: core.PlaceBottom, Margin: 12},
}, Candidates)
panel.OnPlacementError(cx, func(err error) { /* offer another presentation */ })
panel.Show()
```

`desktop.CanDockPanels(cx)` informa de la compatibilidad con el acoplamiento por separado del posicionamiento arbitrario de ventanas. macOS, Windows y X11 lo admiten; Wayland necesita la biblioteca opcional en tiempo de ejecución `libgtk4-layer-shell.so.0` y un compositor que implemente `zwlr_layer_shell_v1`. NSGo carga esa biblioteca antes que GTK; un anfitrión de integración que ya haya cargado Wayland debe precargar gtk4-layer-shell antes de iniciar el anfitrión. Si falta la biblioteca, el protocolo o la pantalla seleccionada, el panel queda oculto y se llama a `OnPlacementError`. Un panel acoplado en Wayland usa la capa superior sin reservar espacio de trabajo: `NoActivate` deja el teclado a la ventana actual, mientras que un panel sin él toma el foco del teclado en exclusiva hasta que se oculta. Las ventanas ordinarias de Wayland conservan su posicionamiento habitual por parte del compositor.

## Iconos de bandeja

`desktop.NewTray` puede dibujar un icono dinámico con `TrayOptions.View` en macOS, Windows y Linux. Windows ajusta la representación transparente de la vista al tamaño de icono del área de notificación, y Linux la dibuja en los tamaños de icono de los hosts de StatusNotifierItem, como KDE Plasma y la extensión AppIndicator de GNOME; ambos la actualizan cuando la vista cambia o una imagen termina de cargarse. Usa `TrayOptions.OnClick`, `Panel` y `Menu` para sus acciones.

`desktop.NewTray` muestra `TrayOptions.Title` junto a su imagen o su vista dibujada en macOS. Para un menú emergente personalizado, lee `tray.ClickBounds()` dentro de `OnClick` o `Menu` y pasa el rectángulo disponible a `panel.ShowAt(bounds, core.PlaceBottom)`. Usa los mismos puntos de pantalla que `Env.Displays` e incluye el título. Los límites no están disponibles antes del primer clic, después de la eliminación, en Linux y cuando el shell de Windows no puede proporcionarlos. Cada clic sustituye los límites anteriores, de modo que un resultado no disponible nunca reutiliza un rectángulo antiguo. Establecer `TrayOptions.Panel` mantiene en cambio el comportamiento integrado de alternar al hacer clic.

## Atajos globales

`desktop.RegisterHotKey` vincula un atajo global, que funciona mientras cualquier aplicación está en primer plano, en macOS, en Linux y en una aplicación de Windows ejecutada con `nsgo.Run(App)`. El `State` de su manejador indica si el sistema lo aceptó: `HotKeyPending` hasta que responde, luego `HotKeyRegistered`, `HotKeyTaken` cuando otro registro ocupa la combinación, o `HotKeyUnsupported` para una tecla o una plataforma sin atajos globales, de modo que un grabador de atajos puede pedir otra combinación. En macOS una combinación cuenta como ocupada solo cuando la aplicación ya la tiene o cuando otra aplicación la registró en exclusiva. En Wayland el compositor pide al usuario que vincule el atajo: queda registrado una vez que lo ha hecho, y ocupado cuando él o el compositor lo omiten. En las pruebas, `nsgotest.HotKeyTaken` y `nsgotest.HotKeyUnsupported` hacen que las combinaciones respondan así.

```go
shortcut := desktop.RegisterHotKey(cx, "alt+space", launcher.Toggle)
warning := core.Text{ContentFunc: func() string {
	if shortcut.State() == desktop.HotKeyTaken {
		return "Another app uses Alt+Space"
	}
	return ""
}}
```

## El puntero y el tiempo de inactividad

`desktop.CursorPoint(cx, func(p core.Point, available bool) { ... })` lee el puntero incluso fuera de las ventanas de la aplicación en macOS, Windows y X11. Toma una muestra por llamada. El punto está en las mismas coordenadas de pantalla que `desktop.Monitors(cx)` y `Window.ShowAt`. En Wayland y otros destinos no compatibles, o si el ámbito carece de `core.AccessCursorPoint`, `available` es false.

## Pantalla completa

`desktop.SetFullScreen(cx, true, displayID)` ocupa la pantalla nombrada por `cx.Env().Displays()` en macOS, Windows y Linux. Omite el ID para usar la pantalla actual de la ventana. Un ID desconocido deja la ventana donde está. Repetir la misma solicitud no tiene efecto. `desktop.SetFullScreen(cx, false)` sale de la pantalla completa y restaura el marco anterior de la ventana. En la web, entra desde un manejador de pulsación. El navegador elige la pantalla, y `cx.Env().FullScreen()` sigue la entrada y la salida, incluida Esc.

## Pantallas

`cx.Env().Display()` devuelve el `core.DisplayInfo` actual de la ventana y actualiza los enlaces cuando la ventana se mueve a otra pantalla. `cx.Env().Displays()` enumera las pantallas que informa la plataforma. `RefreshRate` y `MaxRefreshRate` están en Hz, con cero para una frecuencia no disponible. iOS informa del máximo del panel. HarmonyOS informa de la pantalla de la ventana, su frecuencia actual y su frecuencia máxima admitida. La web informa de la pantalla actual y marca la medición de su función de retorno de fotograma con `RefreshRateEstimated`. En las pruebas, establece `Displays` y `DisplayID` mediante `nsgotest.Environment`.
