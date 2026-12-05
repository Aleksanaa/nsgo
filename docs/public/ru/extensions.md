---
title: Расширения и плагины
description: Добавляйте команды в nsgo, подключайтесь к его сборкам плагинами и запускайте nsgo, закреплённый модулем.
group: Инструменты
order: 60
---

## Расширения

`nsgo X` запускает расширение, если `X` не встроенная команда, как в git и cargo:

1. Инструмент с именем `X` или `nsgo-X` в `go.mod` модуля, в требуемой версии.
2. Иначе программа `nsgo-X` в `PATH`.

Библиотека поставляет расширение как пакет main на Go с именем команды. Приложения добавляют его через `go get -tool example.com/maps/cmd/maps@latest` и затем запускают `nsgo maps`. `nsgo help` перечисляет найденные расширения.

## Плагины

Плагин подключается к `nsgo build`, `dev`, `check` и `test`: он может добавлять файлы в сборки, перезагружать свои файлы и добавлять проверки и тесты. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx) — один из них. Добавьте его в модуль и включите в `nsgo.yaml`:

```sh
go get -tool github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx
```

```yaml
plugins:
  github.com/nsgo-dev/nsgo-tsx/cmd/nsgo-tsx:
    limits: default
```

`-plugin tsx.limits=default` задаёт настройку на один запуск. Пишите плагин с пакетом `toolplugin`, чей `Handle` отвечает на JSON-запросы `nsgo`.

## nsgo модуля

`go.mod` закрепляет NSGo проекта. Внутри проекта установленный `nsgo` другой версии запускает закреплённый, чтобы все собирали одинаково. `nsgo version` сообщает, какой запустился. `NSGO_NO_DELEGATE=1` запускает установленный.
