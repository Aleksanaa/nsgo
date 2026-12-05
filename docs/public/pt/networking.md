---
title: Rede
description: Faça requisições, acompanhe o estado da rede, descubra serviços locais e baixe em segundo plano.
group: Recursos de plataforma
order: 66
---

## Requisições

O `net/http` do Go funciona em todo alvo. Os sinais pertencem à goroutine do motor, então devolva os resultados com `cx.Post`:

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

`core.NewResource` faz isso por você: carrega em sua própria goroutine, recarrega quando sua fonte muda e cancela uma requisição obsoleta:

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

- `items.Get()`, `items.Err()` e `items.Loading()` acompanham o carregamento.
- `items.Refetch()` tenta de novo; `items.Mutate` define um valor na hora, para atualizações otimistas.

`core.Suspense` mostra um substituto até os recursos dentro dele carregarem:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Estado da rede

`cx.Env().Network()` diz se o dispositivo está `Online` e se a conexão é `Expensive`. `cx.OnNetworkChange` ouve as mudanças. Estar online não significa que um servidor específico responda.

## Descobrir serviços locais

`cx.AdvertiseService` publica um serviço na rede local, e `cx.BrowseServices` os encontra, com Bonjour, o NSD do Android ou Avahi. `cx.Env().CanDiscoverServices()` diz se funciona.

Nas plataformas Apple, declare os tipos de serviço e explique o acesso à rede local:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Downloads em segundo plano

`cx.Download` continua baixando enquanto o app está em segundo plano, no iOS, macOS e Android. Inicie-o a partir de uma ação do usuário; o Android também precisa de `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` informa o progresso; registre-o de novo ao iniciar para ver transferências que continuaram.
- `task.Pause()`, `Resume()` e `Cancel()` o controlam.
- `CertificatePEM` fixa o certificado de um servidor, como o de um NAS doméstico. Um certificado autoassinado também precisa de uma exceção do App Transport Security nas plataformas Apple:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Keep-alive dataSync no Android

Um app com seu próprio código de transferência pode impedir que o Android o pare em segundo plano com `mobile.StartDataSync`. Ative `android.data_sync: true` antes.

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

Cada transferência pode iniciar sua própria sessão; elas compartilham uma notificação até a última parar. Nos demais, não faz nada.
