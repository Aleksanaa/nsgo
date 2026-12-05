---
title: Мини-программы
description: Запускайте приложения Go как мини-программы WeChat, QQ, Alipay и Douyin и загружайте их.
group: Сборка и выпуск
order: 89
---

Экспериментально. Как мини-программа работает приложение Go, а не TSX. Для игр в реальном времени собирайте [мини-игру](mini-games.md).

## Запуск

```sh
nsgo dev -target miniprogram_wechat
```

Это открывает приложение в инструменте разработчика платформы и пересобирает его при сохранении.

| Цель | Инструмент разработчика |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html) с включённым сервисным портом (Настройки → Безопасность) |
| `miniprogram_qq` | [Инструмент QQ](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Инструмент Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Укажите AppID каждой платформы в `nsgo.yaml`. Без него WeChat показывает предпросмотр с гостевым AppID.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
```

## Ограничения

- **2 МБ.** Сжатое приложение должно уложиться в 2 МБ. Несколько экранов на `base` укладываются, как [`examples/gallery-miniprogram`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery-miniprogram); приложения на `ui` пока нет. `build` предупредит.
- **Недоступно**: веб-представления, свои нативные компоненты, шейдеры и `gpu`.
- **Холсты**: QQ, Alipay и Douyin передают холст картинкой при каждом изменении, поэтому анимация дёргается. WeChat рисует анимированные холсты вживую.
- **Проверено только в WeChat.** В Alipay пока не работают возврат назад, ключевые кадры и высота клавиатуры.

## Полезно знать

- Панель навигации платформы показывает заголовок приложения. `miniprogram.custom_navigation: true` отдаёт приложению всю страницу.
- В Alipay и старых версиях Douyin нет безопасного источника случайности, поэтому там `Env.HasSecureRandom()` равно false. Генерируйте ключи и токены на своём сервере.
- Для `Speak` в WeChat включите плагин WechatSI (`wx069ba97219f66d99`) в консоли MP и задайте `miniprogram.wechat_speech_plugin: "0.3.5"`.

## Предпросмотр и загрузка

Только WeChat и Douyin, для мини-программ и [мини-игр](mini-games.md). Сначала соберите:

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Установите инструмент платформы и один раз войдите:

| Платформа | Установка | Вход |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | Задайте в `NSGO_MINIPROGRAM_UPLOAD_KEY` ключ загрузки кода (консоль MP → Настройки разработки) |
| WeChat, без ключа | — | Войдите в WeChat DevTools |
| Мини-программы Douyin | `npm i -g tt-ide-cli` | `tma login` |
| Мини-игры Douyin | `npm i -g tt-minigame-ide-cli` | `tmg login` |

AppID берётся из `nsgo.yaml`; `NSGO_MINIPROGRAM_APP_ID` его переопределяет. Если WeChat отклоняет IP этой машины, ошибка называет адрес, который нужно добавить в список разрешённых для ключа.

## API хоста для мини-программ и мини-игр

Пакет `miniprogram` даёт доступ к тому, что WeChat и Douyin предлагают для шаринга, рекламы, платежей, сообщений по подписке, рейтинга друзей и кнопки игрового клуба. В других местах его вызовы возвращают `miniprogram.ErrUnsupported`.

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "Beat level " + level.Get(), Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| API | Мини-игра WeChat | Мини-программа WeChat | Мини-игра Douyin | Мини-программа Douyin |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Шаринг**: меню «Поделиться» отправляет карточку, которую возвращает `OnShareRequest`, а карточка открывает приложение со своим `Query`, который читают `LaunchOptions` и `OnShow`.
- **Платежи**: сервер приложения подписывает поля `RequestPayment`. Подтверждайте каждый заказ на сервере перед выдачей.
- **Рейтинг друзей**: см. [мини-игры](mini-games.md#рейтинг-друзей).
- **Проверка платформы**: `miniprogram.Current()` сообщает, работает ли приложение как мини-программа или мини-игра и на какой платформе. Используйте это, чтобы скрывать то, что отклоняет проверка, например ссылки за пределы приложения.
