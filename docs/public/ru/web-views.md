---
title: Веб-представления, видео и камера
description: Показывайте веб-страницы, воспроизводите видео и выводите камеру внутри приложения.
group: Основные концепции
order: 25
---

## Веб-представления

`core.WebView` показывает веб-страницу или HTML.

```go
core.WebView{Source: core.WebSource{Src: "https://nsgo.dev"}, Style: core.Style{FlexGrow: 1}}
```

- Привяжите `core.Ref`, чтобы вызывать `Load`, `Reload`, `GoBack`, `GoForward` и `Evaluate`.
- `OnNavigationStateChange` сообщает URL, заголовок и историю.
- `UserAgent` заменяет user agent; `UserAgentSuffix` дописывает к нему.
- `InjectedJavaScriptBeforeContent` выполняет скрипт до скриптов страницы.

У tvOS и мини-программ нет веб-представления: там `cx.Env().HasWebView()` равно false, и представление сообщает ошибку через `OnError`. Показывайте на этих целях что-то другое.

### Разрешения и ограничения

- **Камера и микрофон**: задайте `Media` как `core.WebCamera`, `core.WebMicrophone` или оба и объявите разрешения в `nsgo.yaml` ([разрешения](permissions.md)).
- **Что странице можно загружать**: `Subresources` ограничивает скрипты, изображения и запросы, например `&core.WebSubresources{Schemes: []string{"data"}}` для HTML, который писали не вы.
- **Всплывающие окна**: `OnOpenWindow` получает запросы новых окон; откройте URL сами или проигнорируйте.
- **Загрузки**: `OnDownload` сохраняет файлы в папку данных приложения; без него загрузки отменяются.
- **Звук**: `Muted` выключает звук страницы.
- **Мобильная раскладка**: `Mobile` показывает страницу на компьютере так, как её показал бы телефон.

## Видео

`core.Video` воспроизводит файл или URL в плеере платформы.

```go
core.Video{Source: "https://video.example/clip.mp4", Controls: true}
```

- `Paused`, `Rate` и `Muted` управляют воспроизведением; их формы `Func` следуют сигналам. `OnPlay` и `OnPause` сообщают о встроенных элементах управления, поэтому держите своё состояние синхронным.
- `OnLoad` даёт `VideoInfo`, например можно ли менять скорость.
- `Headers` отправляет HTTP-заголовки, например `Referer`, на Android, платформах Apple и Linux.
- `AudioSource` воспроизводит звук из отдельного файла на платформах Apple.
- Прозрачное видео работает с HEVC alpha на платформах Apple, WebM VP9 alpha на Linux и в поддерживающих браузерах. Где альфу сохранить нельзя, `OnError` получает `*core.MediaError` с `core.MediaErrorAlphaUnsupported`.

На Linux видео нужны плагины GStreamer, включая `scaletempo` для смены скорости и `souphttpsrc` для HTTP.

## Предпросмотр камеры

`core.CameraPreview` показывает живое изображение камеры в вашей раскладке, на macOS.

```go
core.CameraPreview{
    Mirrored: true,
    Style:    core.Style{Width: core.Pt(160), Height: core.Pt(160), CornerRadius: 80},
    OnError:  func(err error) { log.Print(err) },
}
```

- `Device` выбирает одну из `cx.Env().Cameras()`; пусто — камера по умолчанию.
- При первом использовании он запрашивает доступ к камере, для чего нужен `NSCameraUsageDescription` в `apple.info`. Отказ приходит в `OnError` с `core.CodeDenied`.
- `cx.Env().CanPreviewCamera()` сообщает, поддерживает ли это платформа.
