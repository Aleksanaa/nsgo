---
title: Слова, тесты и публикация
description: Переводите то, что говорит компонент, тестируйте его как пользователь и предлагайте другим приложениям.
group: Написание компонентов
order: 104
---

## Слова

Компонент произносит свои слова, например подписи для экранных дикторов, через каталоги своего пакета, а не через строковые литералы:

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` пишет по функции на сообщение: `locales.Clear(cx)` говорит его на языке приложения. Закоммитьте `catalog_gen.go`, чтобы приложения собирались одним Go, и добавьте по файлу на каждый перевод. Приложения могут добавить другие языки ([Слова NSGo](../localization.md#слова-nsgo)).

## Тесты

Смонтируйте компонент в маленьком корне и пользуйтесь им по роли и тексту:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

`nsgo test` из корня библиотеки тестирует все пакеты; `-target macos` делает то же в окне. Тестируйте оба вида и `-lang en-XA`, чтобы ловить жёстко заданные цвета и слова.

## Публикация

Библиотека — это модуль Go; приложения добавляют её через `nsgo add <module>`. Держите варианты без стиля и со стилем в разных пакетах, чтобы приложения со своим оформлением не импортировали стили.

Чтобы попасть в индекс NSGo и находиться через `nsgo add <name>`, откройте pull request, добавляющий библиотеку в [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml). Нужны выпуск с тегом, путь модуля без перенаправлений, зависимости, оставляющие приложения на выпущенном NSGo, и лицензия SPDX. Еженедельный workflow проверяет каждую запись. Команды могут вести свой [реестр](../libraries.md#свои-реестры).

### Манифест модуля

Необязательный `nsgo-module.yaml` рядом с `go.mod` сообщает `nsgo add` и `nsgo check`, что нужно знать приложениям:

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import`: пакеты, которые импортируют приложения; `nsgo add` выводит их строки импорта.
- `targets`: где работает библиотека; `nsgo check` предупреждает для других целей.
- `notes`: простой текст, который показывает `nsgo add`, например обязательства по лицензии.
- `components`: пакеты, которые приложения могут [скопировать](../copying-components.md).

### Копируемые компоненты

`nsgo check` проверяет каждый объявленный компонент по правилам, по которым копирует `nsgo add`:

- **Файлы**: Go в корне и в `locales/`, каталоги, изображения, шрифты, звуки, лицензии и README. Никакого ассемблера, C, WebAssembly и вложенных модулей.
- **Пределы**: 256 файлов, по 1 МиБ каждый, всего 4 МиБ, текст в UTF-8.
- **Go**: без cgo, без импортов `internal`, недоступных копии, и без `//go:generate`, кроме `go tool nsgo i18n` в `locales/`.
- **Помечается**, и `nsgo add -y` отказывает: невидимые управляющие символы, идентификаторы не в ASCII и импорты `unsafe`, `syscall`, `purego`, `os/exec` или `plugin`.
