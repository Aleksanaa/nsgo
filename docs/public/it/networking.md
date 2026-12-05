---
title: Rete
description: Fai richieste, segui lo stato della rete, scopri servizi locali e scarica in background.
group: Funzionalità di piattaforma
order: 66
---

## Richieste

Il `net/http` di Go funziona su ogni target. I segnali appartengono alla goroutine del motore, quindi restituisci i risultati con `cx.Post`:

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

`core.NewResource` lo fa per te: carica sulla propria goroutine, ricarica quando cambia la sua sorgente e annulla una richiesta superata:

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

- `items.Get()`, `items.Err()` e `items.Loading()` seguono il caricamento.
- `items.Refetch()` riprova; `items.Mutate` imposta subito un valore, per gli aggiornamenti ottimistici.

`core.Suspense` mostra un sostituto finché le risorse al suo interno non sono caricate:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Stato della rete

`cx.Env().Network()` dice se il dispositivo è `Online` e se la connessione è `Expensive`. `cx.OnNetworkChange` ascolta i cambiamenti. Essere online non significa che un dato server risponda.

## Scoprire servizi locali

`cx.AdvertiseService` pubblica un servizio sulla rete locale, e `cx.BrowseServices` li trova, con Bonjour, l'NSD di Android o Avahi. `cx.Env().CanDiscoverServices()` dice se funziona.

Sulle piattaforme Apple, dichiara i tipi di servizio e spiega l'accesso alla rete locale:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Download in background

`cx.Download` continua a scaricare mentre l'app è in background, su iOS, macOS e Android. Avvialo da un'azione dell'utente; Android richiede anche `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` riporta l'avanzamento; registralo di nuovo all'avvio per vedere i trasferimenti proseguiti.
- `task.Pause()`, `Resume()` e `Cancel()` lo controllano.
- `CertificatePEM` fissa il certificato di un server, come quello di un NAS domestico. Un certificato autofirmato richiede anche un'eccezione App Transport Security sulle piattaforme Apple:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Mantenimento dataSync su Android

Un'app con un proprio codice di trasferimento può impedire ad Android di fermarla in background con `mobile.StartDataSync`. Abilita prima `android.data_sync: true`.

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

Ogni trasferimento può avviare la propria sessione; condividono una notifica finché l'ultima non si ferma. Altrove non fa nulla.
