---
title: Картинка в картинке
description: Воспроизводите видео в режиме «картинка в картинке» на платформах Apple, Android и в вебе или показывайте своё представление на iOS.
group: Возможности платформ
order: 72
---

## Видео

На iOS сначала объявите фоновое воспроизведение:

```yaml
apple:
  info:
    UIBackgroundModes: [audio]
```

Включите `PictureInPicture`, держите `Ref` и запускайте режим своей кнопкой, когда `Possible` станет true:

```go
ref := &core.Ref{}
state := core.NewSignal(cx, core.PictureInPictureState{})
video := core.Video{
    Source: "asset:clip.mp4", Ref: ref,
    PictureInPicture: true, AutoPictureInPicture: true,
    OnPictureInPicture: state.Set,
}
start := ui.Button{
    Text: "Picture in Picture", OnPress: ref.StartPictureInPicture,
    Disabled: func() bool { return !state.Get().Possible },
}
```

- `AutoPictureInPicture` включает режим, когда приложение iOS или Android уходит в фон.
- `OnPictureInPictureRestore` возвращает плеер, когда пользователь возвращается.
- Держите видео смонтированным, пока оно играет в окне.
- Обрабатывайте `Error`: система может отказать, даже когда `Possible` было true.

Работает на iOS, tvOS, macOS, Android и в браузерах со стандартным API; в других местах `Supported: false`. В вебе запускайте по нажатию.

Хост Android, встраивающий NSGo, объявляет `android:supportsPictureInPicture="true"` и передаёт `onPictureInPictureModeChanged` и `onUserLeaveHint` в `NsgoView`.

## Своё представление на iOS

`mobile.PictureInPicture` показывает в окне ваше собственное дерево, по умолчанию 320 × 180 точек, например видео с субтитрами, которые рисует приложение. Его `Ref` запускает и останавливает режим; `OnPlay`, `OnPause` и `OnSkip` передают кнопки окна, а `PausedFunc`, `PositionFunc` и `DurationFunc` описывают воспроизведение. Веб-представления и шейдеры там не показываются. Проверка App Store может отклонить использование, не связанное с видео.

Попробуйте оба варианта через `nsgo dev -target ios examples/pip`.

## Тестирование

`nsgotest.PictureInPictureSupport(supported, possible)` задаёт, что предлагает система; `app.ReportPictureInPicture` и `app.PictureInPictureControl` действуют от имени системы.
