---
title: Red
description: Haz peticiones, sigue el estado de la red, descubre servicios locales y descarga en segundo plano.
group: Funciones de plataforma
order: 66
---

## Peticiones

`net/http` de Go funciona en todos los objetivos. Las señales pertenecen a la goroutine del motor, así que devuelve los resultados con `cx.Post`:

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

`core.NewResource` lo hace por ti: carga en su propia goroutine, vuelve a cargar cuando cambia su origen y cancela una petición obsoleta:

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

- `items.Get()`, `items.Err()` e `items.Loading()` siguen la carga.
- `items.Refetch()` reintenta; `items.Mutate` fija un valor al momento, para actualizaciones optimistas.

`core.Suspense` muestra una alternativa hasta que los recursos de dentro se han cargado:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Estado de la red

`cx.Env().Network()` dice si el dispositivo está `Online` y si la conexión es `Expensive`. `cx.OnNetworkChange` recibe los cambios. Estar en línea no significa que responda un servidor concreto.

## Descubrir servicios locales

`cx.AdvertiseService` publica un servicio en la red local, y `cx.BrowseServices` los encuentra, con Bonjour, NSD de Android o Avahi. `cx.Env().CanDiscoverServices()` dice si funciona.

En plataformas Apple, declara los tipos de servicio y explica el acceso a la red local:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Descargas en segundo plano

`cx.Download` sigue descargando mientras la app está en segundo plano, en iOS, macOS y Android. Iníciala desde una acción del usuario; Android también necesita `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` informa del progreso; regístralo de nuevo al arrancar para ver las transferencias que continuaron.
- `task.Pause()`, `Resume()` y `Cancel()` la controlan.
- `CertificatePEM` fija el certificado de un servidor, como el de un NAS doméstico. Un certificado autofirmado también necesita una excepción de App Transport Security en plataformas Apple:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Mantener vivo con dataSync en Android

Una app con su propio código de transferencia puede evitar que Android la detenga en segundo plano con `mobile.StartDataSync`. Activa antes `android.data_sync: true`.

```go
ds, err := mobile.StartDataSync(mobile.DataSyncOptions{
	Notification: mobile.DataSyncNotification{
		Title:         "Syncing files",
		Body:          "Preparing transfer...",
		Indeterminate: true,
	},
	OnTimeout: func() {
		flushTransferCheckpoints()
	},
})
if err != nil {
	// mobile.ErrDataSyncNotAllowed when started outside an eligible foreground state;
	// mobile.ErrDataSyncUnavailable when android.data_sync is not enabled.
	return err
}
defer ds.Stop()
ds.Update(mobile.DataSyncNotification{
	Title:   "Syncing files",
	Body:    "archive.zip",
	Current: sentBytes,
	Total:   totalBytes,
})
```

Cada transferencia puede iniciar su propia sesión; comparten una notificación hasta que la última se detiene. En otros sitios no hace nada.
