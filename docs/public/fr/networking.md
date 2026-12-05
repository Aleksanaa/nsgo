---
title: Réseau
description: Faire des requêtes, suivre l'état du réseau, découvrir des services locaux et télécharger en arrière-plan.
group: Fonctionnalités plateforme
order: 66
---

## Requêtes

Le `net/http` de Go fonctionne sur chaque cible. Les signaux appartiennent à la goroutine du moteur, rendez donc les résultats avec `cx.Post` :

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

`core.NewResource` le fait pour vous : il charge sur sa propre goroutine, recharge quand sa source change et annule une requête périmée :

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

- `items.Get()`, `items.Err()` et `items.Loading()` suivent le chargement.
- `items.Refetch()` réessaie ; `items.Mutate` fixe une valeur tout de suite, pour les mises à jour optimistes.

`core.Suspense` affiche un repli jusqu'à ce que les ressources à l'intérieur soient chargées :

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## État du réseau

`cx.Env().Network()` dit si l'appareil est `Online` et si la connexion est `Expensive`. `cx.OnNetworkChange` entend les changements. Être en ligne ne garantit pas qu'un serveur donné réponde.

## Découvrir des services locaux

`cx.AdvertiseService` publie un service sur le réseau local, et `cx.BrowseServices` les trouve, avec Bonjour, le NSD d'Android ou Avahi. `cx.Env().CanDiscoverServices()` dit si cela fonctionne.

Sur les plateformes Apple, déclarez les types de service et expliquez l'accès au réseau local :

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Téléchargements en arrière-plan

`cx.Download` continue de télécharger quand l'application est en arrière-plan, sur iOS, macOS et Android. Lancez-le depuis une action de l'utilisateur ; Android demande aussi `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` rapporte la progression ; réenregistrez-le au lancement pour voir les transferts qui ont continué.
- `task.Pause()`, `Resume()` et `Cancel()` le contrôlent.
- `CertificatePEM` épingle le certificat d'un serveur, comme celui d'un NAS domestique. Un certificat autosigné demande aussi une exception App Transport Security sur les plateformes Apple :

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Maintien dataSync sur Android

Une application avec son propre code de transfert peut empêcher Android de l'arrêter en arrière-plan avec `mobile.StartDataSync`. Activez d'abord `android.data_sync: true`.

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

Chaque transfert peut démarrer sa propre session ; elles partagent une notification jusqu'à l'arrêt de la dernière. Ailleurs, cela ne fait rien.
