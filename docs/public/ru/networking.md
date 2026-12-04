---
title: Сеть
description: Состояние сети, загрузка данных вне главной горутины, обнаружение локальных служб и загрузки в фоне.
group: Возможности платформ
order: 68
---

`cx.Env().Network()` сообщает, есть ли у системы пригодный маршрут (`Online`) и считает ли она этот маршрут лимитным или дорогим (`Expensive`). Привязки следуют за ним, как за любым другим значением окружения. `cx.OnNetworkChange(func(core.Network))` вызывает обработчик в горутине движка при каждом изменении, пока жива его область видимости. Маршрут системы ничего не говорит о том, ответит ли конкретный сервер. Цель, которая не может сообщить о подключении, по умолчанию считается подключённой, а неизвестная стоимость по умолчанию равна false.

Задайте `core.Environment{Network: &core.Network{Online: false}}` через `nsgotest.Environment` или `App.SetEnvironment`, чтобы проверить поведение без сети.

Собственный пакет Go `net/http` выполняет запросы на любой цели с системными настройками TLS и прокси. Сигналы принадлежат горутине движка, поэтому ответ из другой горутины попадает к ним через `cx.Post`.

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

`cx.Post` выполняет свою функцию в горутине графа, где можно устанавливать сигналы. На Android манифест запрашивает разрешение на доступ в интернет, а загружаемые изображения кэшируются на диске.

`core.NewResource` делает то же самое для значения, загружаемого из источника. Его функция загрузки выполняется в собственной горутине и загружает данные заново, когда источник меняется:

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

`items.Get()`, `items.Err()` и `items.Loading()` — это сигналы, за которыми следуют привязки. Новый запрос отменяет ещё выполняющийся запрос через `ctx`, поэтому запоздавший ответ никогда не заменит более новый. `items.Refetch()` повторяет запрос, сохраняя последний список во время загрузки, а `items.Mutate` сразу устанавливает значение для оптимистичного обновления.

`core.Suspense` показывает запасное содержимое, пока ресурсы, которые читает его содержимое, загружают своё первое значение, поэтому экрану не нужен собственный флаг загрузки:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

Содержимое остаётся смонтированным, но скрытым во время ожидания, поэтому появляется сразу, как только приходят значения. Повторная загрузка оставляет его видимым с последним значением.

## Обнаружение локальных служб

На macOS, iOS, Android, Windows и Linux `cx.AdvertiseService` публикует прослушиваемый порт и атрибуты TXT. `cx.BrowseServices` сообщает о найденных службах с их хостом, портом и атрибутами TXT. `Host` может быть DNS-именем хоста или IP-адресом. Когда служба исчезает, функция обратного вызова снова получает её с установленным `Removed`. Проверяйте поддержку платформой с помощью `cx.Env().CanDiscoverServices()`. Оба вызова возвращают функцию остановки и завершаются, когда освобождается их область видимости. Об ошибке платформы сообщается асинхронно в горутине движка. Linux использует Avahi и сообщает об ошибке, если демон недоступен.

Для Bonjour на платформах Apple объявите типы служб и объясните доступ к локальной сети в `nsgo.yaml`. Система управляет запросом разрешения и запоминает выбор пользователя.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android использует `NsdManager`. Android 12 и более ранние версии, а также Android 13 до T Extensions 7 требуют `CHANGE_WIFI_MULTICAST_STATE` для обнаружения через Wi-Fi. Автономные сборки объявляют это разрешение. Если вы встраиваете NSGo в хост Android, добавьте его в манифест хоста для таких устройств. Объявляемые значения TXT должны быть корректным UTF-8 на устройствах без API необработанных TXT в Android (API 37 или T Extensions 22). При обзоре необработанные значения TXT сохраняются. Если хост Android нацелен на API 37 или выше, он должен объявлять и запрашивать `ACCESS_LOCAL_NETWORK` на Android 17 и новее.

Используйте `nsgotest.LocalServices`, чтобы предоставить результаты обзора в тесте без интерфейса.

## Фоновые загрузки

Используйте `cx.Download` и `cx.OnDownloadUpdate` в автономных приложениях iOS и macOS, а также на Android. У встроенных представлений Apple нет хоста передачи. Приложения Android включают `android.background_downloads: true` в `nsgo.yaml`. Начинайте загрузку по действию пользователя, пока приложение видимо. Используйте абсолютный путь назначения с существующим родительским каталогом, в который приложение может писать.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

Передача использует GET и принимает необязательные заголовки запроса. Она использует обычное хранилище доверенных сертификатов HTTPS, если только `CertificatePEM` не закрепляет конечный сертификат сервера. Закрепление также требует совпадающего имени хоста и действительного сертификата. Используйте конечный URL, поскольку служба требует успешного ответа именно от этого URL.

На платформах Apple самоподписанному сертификату на публичном имени хоста нужно исключение App Transport Security для этого хоста в `apple.info`. Передача всё равно проверяет точное закрепление сертификата, имя хоста и срок действия. Подключению к локальному NAS также нужен `NSLocalNetworkUsageDescription` с объяснением доступа, а для неполных имён хостов или хостов `.local` используется `NSAllowsLocalNetworking`. [Настройки ATS от Apple](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Приоритетная служба Android продолжает работу после того, как активность уходит с экрана. Она публикует уведомление о ходе выполнения с учётом разрешения Android на уведомления. Ход выполнения измеряется в байтах, а `Total` равен -1, пока размер неизвестен. При успехе файл назначения атомарно заменяется. `task.Pause()` сохраняет частично загруженный файл, `task.Resume()` использует диапазон HTTP, если сервер предоставляет валидатор, а `task.Cancel()` удаляет частично загруженный файл.

iOS использует системный фоновый URLSession, который продолжает передачи, пока приложение приостановлено. Приложение заново подключает свой сеанс при запуске и публикует файлы, прежде чем подтвердить завершение фоновой работы. На macOS передачи выполняются внутри процесса. Платформы Apple используют нативные данные возобновления для приостановленных загрузок и хранят метаданные запроса в закрытом хранилище приложения, пока не будет сохранён окончательный результат. Если сервер не может возобновить передачу, она начинается заново.

Зарегистрируйте `OnDownloadUpdate` снова при запуске приложения, чтобы увидеть активные задачи и сохранённые результаты. Используйте `p.Task.Forget()` после обработки окончательного результата. Android может остановить службу, например когда истекает время её приоритетной передачи. Тогда приложение получает `DownloadInterrupted`. На Windows, Linux, tvOS, watchOS и в вебе `Download` возвращает `ErrDownloadUnavailable`.
