---
title: Библиотеки
description: Добавляйте и удаляйте библиотеки Go через nsgo add и nsgo remove.
group: Инструменты
order: 57
---

## Добавление библиотек

`nsgo add` — это `go get`, который сначала показывает план:

```sh
nsgo add -list                           # list libraries and components in NSGo's built-in index
nsgo add -list icons flags               # filter case-insensitively by words across name, description and tags
nsgo add media                           # resolve a short name in NSGo's built-in index
nsgo add github.com/acme/chart           # its newest release, unless go.mod has it already
nsgo add github.com/acme/chart@v1.3.0    # this version, even one below go.mod's
nsgo add -dry-run github.com/acme/chart  # print the plan and write nothing
```

План показывает версию, владельца и лицензии каждого модуля, его нативные библиотеки и строки, которые получат `go.mod` и `go.sum`:

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  licenses   github.com/acme/chart: MIT
             example.com/units: MIT
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

- Он спрашивает перед записью; `-y` применяет без вопросов.
- Короткие имена, такие как `media`, берутся из встроенного индекса NSGo.
- Он отклоняет библиотеку, чья лицензия нарушает политику `licenses` приложения, библиотеку, которой нужен более новый Go, и уход NSGo с выпущенных версий.
- При прерывании он ничего не пишет.

### Свои реестры

Назовите библиотеки своей команды в `nsgo.yaml`:

```yaml
registries:
  "@acme": https://nsgo.acme.example/registry.yaml
  "@team": tools/registry.yaml
```

```sh
nsgo add @acme/chart                 # resolve chart in @acme; bare names never check custom registries
nsgo add @acme/chart@v1.3.0          # pin a specific version
nsgo add -list                       # list NSGo's index and every configured registry's items (with their @prefix)
nsgo add -list @acme charts          # filter one registry by words across name, description and tags
```

Реестр — это YAML-файл с `items`, у каждого из которых есть `name`, `module`, `description` и `license`. Удалённые реестры кэшируются для работы офлайн.

## Удаление библиотек

Когда библиотеку больше никто не импортирует, удалите её:

```sh
nsgo remove media                           # resolve a bare name in NSGo's built-in index
nsgo remove @acme/chart                     # resolve a name in a configured custom registry
nsgo remove github.com/acme/chart           # show what go mod tidy drops and ask before writing
nsgo remove -dry-run github.com/acme/chart  # print the plan and write nothing
nsgo remove -y github.com/acme/chart        # apply without asking
```

Он показывает результат `go mod tidy` заранее и отказывается, пока библиотеку ещё импортирует хоть один пакет.

## Библиотеки из пакетов Go

Приложения собираются без cgo. Библиотека, которой нужна нативная библиотека, поставляет её собранной через `nsgo-natives.yaml`, а NSGo копирует, подписывает и упаковывает её без лишних шагов для автора приложения ([Нативные библиотеки](native-libraries.md)).
