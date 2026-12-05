---
title: Сеть
description: Делайте запросы, следите за состоянием сети, находите локальные сервисы и загружайте в фоне.
group: Возможности платформ
order: 66
---

## Запросы

`net/http` из Go работает на любой цели. Сигналы принадлежат горутине движка, поэтому возвращайте результаты через `cx.Post`:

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

`core.NewResource` делает это за вас: загружает в своей горутине, перезагружает при смене источника и отменяет устаревший запрос:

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

- `items.Get()`, `items.Err()` и `items.Loading()` следят за загрузкой.
- `items.Refetch()` повторяет; `items.Mutate` сразу задаёт значение для оптимистичных обновлений.

`core.Suspense` показывает заглушку, пока ресурсы внутри не загрузятся:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

## Состояние сети

`cx.Env().Network()` сообщает, `Online` ли устройство и `Expensive` ли соединение. `cx.OnNetworkChange` слышит изменения. Быть в сети не значит, что конкретный сервер ответит.

## Поиск локальных сервисов

`cx.AdvertiseService` публикует сервис в локальной сети, а `cx.BrowseServices` находит их через Bonjour, NSD в Android или Avahi. `cx.Env().CanDiscoverServices()` сообщает, работает ли это.

На платформах Apple объявите типы сервисов и объясните доступ к локальной сети:

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

## Фоновые загрузки

`cx.Download` продолжает загрузку, пока приложение в фоне, на iOS, macOS и Android. Запускайте её по действию пользователя; Android дополнительно нужен `android.background_downloads: true`.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

- `OnDownloadUpdate` сообщает прогресс; зарегистрируйте его снова при запуске, чтобы увидеть продолжившиеся передачи.
- `task.Pause()`, `Resume()` и `Cancel()` управляют загрузкой.
- `CertificatePEM` закрепляет сертификат сервера, например домашнего NAS. Самоподписанному сертификату на платформах Apple также нужно исключение App Transport Security:

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

## Удержание dataSync на Android

Приложение со своим кодом передачи может не дать Android остановить себя в фоне через `mobile.StartDataSync`. Сначала включите `android.data_sync: true`.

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

Каждая передача может начать свою сессию; они делят одно уведомление, пока не остановится последняя. В других местах ничего не делает.
