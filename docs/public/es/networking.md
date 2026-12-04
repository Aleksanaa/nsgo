---
title: Red
description: Sigue el estado de la red, carga datos fuera de la goroutine principal, descubre servicios locales y descarga en segundo plano.
group: Funciones de plataforma
order: 68
---

`cx.Env().Network()` informa de si el sistema tiene una ruta utilizable (`Online`) y de si considera esa ruta de uso medido o costosa (`Expensive`). Los enlaces la siguen como cualquier otro valor del entorno. `cx.OnNetworkChange(func(core.Network))` llama al manejador en la goroutine del motor por cada cambio mientras su ámbito vive. La ruta del sistema no dice nada sobre si un servidor concreto responde. Un destino que no puede informar de la conectividad se considera en línea de forma predeterminada, y un coste desconocido se considera false.

Establece `core.Environment{Network: &core.Network{Online: false}}` mediante `nsgotest.Environment` o `App.SetEnvironment` para probar el comportamiento sin conexión.

El propio `net/http` de Go hace peticiones en todos los destinos, con la configuración de TLS y de proxy del sistema. Las señales pertenecen a la goroutine del motor, así que una respuesta desde otra goroutine les llega a través de `cx.Post`.

```go
go func() {
	resp, err := http.Get("https://api.example.com/items")
	if err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	defer resp.Body.Close()
	var items []Item
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	cx.Post(func() { list.Set(items) })
}()
```

`cx.Post` ejecuta su función en la goroutine del grafo, donde se pueden establecer señales. En Android el manifiesto solicita el permiso de internet, y las descargas de imágenes se guardan en caché en disco.

`core.NewResource` hace lo mismo para un valor cargado a partir de una fuente. Su función de obtención se ejecuta en una goroutine propia y vuelve a cargar cuando cambia la fuente:

```go
items := core.NewResource(cx, func() (string, bool) { return query.Get(), query.Get() != "" },
	func(ctx context.Context, q string, _ core.ResourceInfo) ([]Item, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/items?q="+url.QueryEscape(q), nil)
		if err != nil {
			return nil, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var list []Item
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return nil, err
		}
		return list, nil
	})
```

`items.Get()`, `items.Err()` y `items.Loading()` son señales que siguen los enlaces. Una nueva consulta cancela mediante `ctx` la petición que aún está en curso, de modo que una respuesta tardía nunca sustituye a una más reciente. `items.Refetch()` lo vuelve a intentar, conservando la última lista mientras carga, y `items.Mutate` establece un valor de inmediato para una actualización optimista.

`core.Suspense` muestra un contenido alternativo mientras los recursos que lee su contenido cargan su primer valor, de modo que una pantalla no necesita un indicador de carga propio:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

El contenido permanece montado pero oculto mientras espera, de modo que se muestra de inmediato cuando llegan los valores. Una nueva obtención lo mantiene visible con el último valor.

## Descubrir servicios locales

En macOS, iOS, Android, Windows y Linux, `cx.AdvertiseService` publica un puerto de escucha y atributos TXT. `cx.BrowseServices` informa de los servicios resueltos con su host, su puerto y sus atributos TXT. `Host` puede ser un nombre de host DNS o una dirección IP. Cuando un servicio desaparece, la función de retorno lo recibe de nuevo con `Removed` establecido. Comprueba `cx.Env().CanDiscoverServices()` para saber si la plataforma lo admite. Ambas llamadas devuelven una función de detención y terminan cuando su ámbito se desecha. Un error de la plataforma se notifica de forma asíncrona en la goroutine del motor. Linux usa Avahi e informa de un error si el daemon no está disponible.

Para Bonjour en las plataformas de Apple, declara los tipos de servicio y explica el acceso a la red local en `nsgo.yaml`. El sistema gestiona el aviso de permiso y recuerda la elección del usuario.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android usa `NsdManager`. Android 12 y anteriores, y Android 13 antes de T Extensions 7, requieren `CHANGE_WIFI_MULTICAST_STATE` para el descubrimiento por Wi-Fi. Las compilaciones independientes declaran ese permiso. Si integras NSGo en un anfitrión Android, añádelo al manifiesto del anfitrión para esos dispositivos. Los valores TXT anunciados deben ser UTF-8 válido en los dispositivos sin la API de TXT sin procesar de Android (API 37 o T Extensions 22). La exploración conserva los valores TXT sin procesar. Si un anfitrión Android tiene como destino la API 37 o superior, debe declarar y solicitar `ACCESS_LOCAL_NETWORK` en Android 17 o posterior.

Usa `nsgotest.LocalServices` para proporcionar resultados de exploración en una prueba sin interfaz gráfica.

## Descargas en segundo plano

Usa `cx.Download` y `cx.OnDownloadUpdate` en aplicaciones independientes de iOS y macOS, y en Android. Las vistas integradas de Apple no tienen un anfitrión de transferencias. Las aplicaciones Android activan `android.background_downloads: true` en `nsgo.yaml`. Inicia una descarga a partir de una acción del usuario mientras la aplicación es visible. Usa un destino absoluto con un directorio padre existente en el que la aplicación pueda escribir.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

La transferencia usa GET y acepta cabeceras de petición opcionales. Usa el almacén de confianza HTTPS normal salvo que `CertificatePEM` fije el certificado hoja del servidor. La fijación también requiere un nombre de host coincidente y un certificado válido. Usa la URL final, ya que el servicio requiere una respuesta correcta de esa URL.

En Apple, un certificado autofirmado en un nombre de host público necesita una excepción de App Transport Security para ese host en `apple.info`. La transferencia sigue comprobando la fijación exacta de su certificado, el nombre de host y la validez. Una conexión a un NAS local también necesita un `NSLocalNetworkUsageDescription` que explique el acceso, y los hosts sin calificar o `.local` usan `NSAllowsLocalNetworking`. [Ajustes de ATS de Apple](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

El servicio en primer plano de Android continúa después de que la actividad sale de la pantalla. Publica una notificación de progreso, sujeta al permiso de notificaciones de Android. El progreso usa recuentos de bytes y establece `Total` en -1 hasta que se conoce. Si tiene éxito, sustituye el destino de forma atómica. `task.Pause()` conserva el archivo parcial, `task.Resume()` usa un rango HTTP cuando el servidor proporciona un validador, y `task.Cancel()` elimina el archivo parcial.

iOS usa una URLSession del sistema en segundo plano que continúa las transferencias mientras la aplicación está suspendida. La aplicación vuelve a conectar su sesión al iniciarse y publica los archivos antes de confirmar la finalización en segundo plano. En macOS las transferencias se ejecutan dentro del proceso. Las plataformas de Apple usan los datos de reanudación nativos para las descargas en pausa y guardan los metadatos de la petición en el almacenamiento privado de la aplicación hasta que se guarda un resultado final. Un servidor que no puede reanudar empieza la transferencia de nuevo.

Registra `OnDownloadUpdate` de nuevo cuando se inicia la aplicación para ver las tareas activas y los resultados guardados. Usa `p.Task.Forget()` después de gestionar un resultado final. Android puede detener el servicio, por ejemplo cuando expira su tiempo de transferencia en primer plano. La aplicación recibe entonces `DownloadInterrupted`. En Windows, Linux, tvOS, watchOS y la web, `Download` devuelve `ErrDownloadUnavailable`.
