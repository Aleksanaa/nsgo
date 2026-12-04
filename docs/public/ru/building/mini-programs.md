---
title: Мини-программы и мини-игры
description: Сборка приложений на Go как мини-программ и мини-игр WeChat, QQ, Alipay и Douyin, предпросмотр, загрузка и API их платформ.
group: Сборка и выпуск
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

Каждая целевая платформа создаёт проект для инструмента разработки своей платформы (также в `dist/releases/miniprogram/<platform>`), который открывают флаги `-run` и `dev`; команда `dev` пересобирает проект при сохранении файлов, и инструмент автоматически перезагружает его:

| Цель | Платформа | Инструмент |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html) со включённым сервисным портом (Settings → Security) |
| `miniprogram_qq` | QQ | [Инструмент разработки QQ](https://q.qq.com/wiki/tools/devtool/) на macOS |
| `miniprogram_alipay` | Alipay | [Mini Program Studio от Alipay](https://opendocs.alipay.com/mini/ide/download) на macOS |
| `miniprogram_douyin` | Douyin и другие приложения ByteDance | [Инструмент разработки Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download) на macOS |

`miniprogram.appid` задаёт AppID мини-приложения для каждой платформы (`wechat`, `qq`, `alipay`, `douyin`); без него WeChat DevTools открывает предпросмотр с гостевым AppID, а остальные инструменты запрашивают его. В WeChat `-run` и каждая пересборка `dev` закрывают и заново открывают проект через CLI, чтобы DevTools скомпилировал свежие файлы. Это поведение проверено на DevTools 2.01.2510290. Навигационная панель платформы показывает заголовок приложения; с `custom_navigation` приложение занимает всю страницу, а его безопасная область удерживает интерфейс в стороне от кнопки меню. Приложение считывает ОС телефона с `Env.Simulated == true`, как и в вебе с `--nsgo-os`: страницы стека отображают собственный `Header`, так как системный заголовок их не заменяет. QQ, Alipay и Douyin пока не проверялись в своих инструментах, а Alipay ещё не передаёт приложению действие «Назад», ключевые кадры и высоту клавиатуры.

Мини-приложения находятся в экспериментальной стадии. Мини-приложение запускает только Go-приложения, а платформы ограничивают размер сжатого модуля приложения 2 МБ: приложение из нескольких экранов на `base` укладывается в лимит (как `examples/gallery-miniprogram`), а приложение с элементами управления `ui` — пока нет, и `build` сообщает о превышении. Шейдеры там ничего не рисуют, а веб-представления, видео, нативные компоненты и файлы шрифтов приложения пока не поддерживаются.
