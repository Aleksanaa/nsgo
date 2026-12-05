---
title: Netzwerk
description: Anfragen stellen, dem Netzwerkzustand folgen, lokale Dienste finden und im Hintergrund herunterladen.
group: Plattformfunktionen
order: 66
---

## Anfragen

Das `net/http` von Go funktioniert auf jedem Ziel. Signale gehören zur Goroutine der Engine, gib Ergebnisse also mit `cx.Post` zurück:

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

`core.NewResource` erledigt das für dich: Es lädt auf einer eigenen Goroutine, lädt neu, wenn sich seine Quelle ändert, und bricht eine veraltete Anfrage ab:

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

- `items.Get()`, `items.Err()` und `items.Loading()` verfolgen das Laden.
- `items.Refetch()` versucht es erneut; `items.Mutate` setzt sofort einen Wert, für optimistische Updates.

`core.Suspense` zeigt einen Ersatz, bis die Ressourcen darin geladen sind:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Netzwerkzustand

`cx.Env().Network()` sagt, ob das Gerät `Online` ist und ob die Verbindung `Expensive` ist. `cx.OnNetworkChange` hört Änderungen. Online zu sein heißt nicht, dass ein bestimmter Server antwortet.

## Lokale Dienste finden

`cx.AdvertiseService` veröffentlicht einen Dienst im lokalen Netzwerk, und `cx.BrowseServices` findet sie, mit Bonjour, Androids NSD oder Avahi. `cx.Env().CanDiscoverServices()` sagt, ob es funktioniert.

Auf Apple-Plattformen deklariere die Diensttypen und erkläre den Zugriff aufs lokale Netzwerk:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Downloads im Hintergrund

`cx.Download` lädt weiter, während die App im Hintergrund ist, auf iOS, macOS und Android. Starte es aus einer Nutzeraktion; Android braucht zusätzlich `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` meldet den Fortschritt; registriere es beim Start erneut, um weitergelaufene Übertragungen zu sehen.
- `task.Pause()`, `Resume()` und `Cancel()` steuern es.
- `CertificatePEM` pinnt das Zertifikat eines Servers, etwa eines NAS zu Hause. Ein selbstsigniertes Zertifikat braucht auf Apple-Plattformen zusätzlich eine Ausnahme für App Transport Security:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## dataSync-Keep-alive auf Android

Eine App mit eigenem Übertragungscode kann mit `mobile.StartDataSync` verhindern, dass Android sie im Hintergrund stoppt. Aktiviere zuerst `android.data_sync: true`.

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

Jede Übertragung kann eine eigene Sitzung starten; sie teilen sich eine Benachrichtigung, bis die letzte endet. Anderswo tut es nichts.
