---
title: Тестирование
description: Тестируйте приложение так, как им пользуется человек, без окна или в нативном окне.
group: Инструменты
order: 56
---

## Тест

`nsgotest` запускает приложение без окна. Тест находит элементы по тексту, роли или ID теста и пользуется ими как человек:

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestPress(t *testing.T) {
	app := nsgotest.Start(t, Root)
	before := app.Find("id:presses").Text
	app.Press("text:Press me")
	if after := app.Find("id:presses").Text; after == before {
		t.Fatalf("a press left the count at %q", after)
	}
}
```

`TestMain` должен вызывать `nsgotest.Main`, чтобы те же тесты могли работать на настоящих платформах. Для подготовки и очистки вокруг тестов используйте `MainFunc`:

```go
func TestMain(m *testing.M) {
	nsgotest.MainFunc(func() int {
		setup()
		defer teardown()
		return m.Run()
	})
}
```

Приложение, запущенное функцией `nsgo.Run(func(app *core.Scope) {...})`, тестируется через `nsgotest.StartApp`. Агент также может [записать тест](debugging.md#записать-тест) за вас.

## Поиск представлений

| Селектор | Находит |
| --- | --- |
| `text:Save` | Представление с этим текстом |
| `id:save` | `TestID` представления |
| `role:header Inbox` | Роль с именем |
| `label:Delete` | Доступную подпись |
| `id:list >> text:Milk` | Совпадение внутри другого |

`app.Find` возвращает единственное совпадение, `app.Exists` проверяет наличие, а `app.Texts` перечисляет текст.

## Шаги

- **Нажатия и ввод**: `Press`, `DoublePress`, `LongPress`, `Type`, `Clear`, `Key("mod+a")`.
- **Указатель**: `Hover`, `RightClick`, `Drag`, `DragTo`, `Pan`, `Pinch`, `Scroll`, `ScrollIntoView`.
- **Фокус**: `Focus`, затем `Key("Return")`.
- **Меню и оповещения**: `ChooseMenu`, `ChoosePopup`; `Alerts()` перечисляет оповещения, а `Answer` выбирает действие. Оповещение без ответа получает действие отмены.
- **Окна**: `Surfaces()` перечисляет окна, панели и значки в трее; `Surface("title:Settings")` действует на одно из них. `CloseWindow` и `RequestQuit` тестируют закрытие.
- **Система**: `OpenLinks`, `ReceiveShare`, `DropFiles`, `DragFilesOut` и запросы приложения, например `app.Shares`.
- **Геймпады**: `ConnectGamepad`, `SetGamepadButton` и `SetGamepadAxis`.
- **Со стороны приложения**: `app.Post(fn)` выполняет код в горутине приложения.

Каждый шаг ждёт, пока приложение успокоится и закончатся анимации.

### Подмены

- `nsgotest.NewHTTPTransport` отвечает на HTTP-запросы внутри процесса, без окна и в вебе.
- `nsgotest.Storage` запускает с сохранёнными данными; `nsgotest.Environment` задаёт платформу, вид, идиому и прочее; `nsgotest.Locale` и `nsgotest.Idiom` задают что-то одно.
- Запуски без окна используют идиому телефона; передайте `nsgotest.Idiom(core.IdiomDesktop)` для компьютерных раскладок.

## Время

Приложение работает на тестовых часах, которые начинаются с 2026-01-01 и идут, только когда их двигает тест. `app.Advance(d)` запускает таймеры по мере наступления срока. `app.FastForward(d)` перескакивает вперёд.

- Берите время в приложении через `cx.Now()` и `cx.WallTime()`, а не `time.Now()`, чтобы тесты могли его двигать.
- Ждите работу других горутин через `app.WaitFor`, `WaitForGone` или `WaitUntil`; их таймауты в реальном времени.
- `nsgotest.WallTime(t0)` задаёт сегодняшнюю дату для экранов, которые от неё зависят.
- `nsgotest.ManualFrames()` останавливает анимации, чтобы изучить их на полпути через `Advance`.

## Запуск тестов

```sh
nsgo test
```

- `-run` выбирает тесты; `-failfast` останавливается на первом провале.
- `-junit report.xml` пишет отчёт; `-trace` выводит обновления каждого шага.
- `-bench` запускает бенчмарки; `-json` пропускает вывод `go test`.
- `nsgo test . ./cmd/...` принимает шаблоны пакетов; без них тестирует всё ниже.
- Флаги после `--` передаются `go test`: `nsgo test ./pkg -- -count=3`.
- `-timeout 20m` перед путём задаёт ограничение времени Go для каждого пакета; `-timeout 0` отключает его. Если флаг не указан, используется значение Go по умолчанию. Указанное после пути `-- -timeout=30m` имеет приоритет.
- Фаззинг: `nsgo test ./pkg -fuzz FuzzX -fuzztime 3s`.

Трогайте сигналы и scope только из горутины приложения; из воркеров используйте `cx.Post`. Тесты ловят нарушения.

## Запуск на платформе

Те же тесты работают в настоящем окне, с собственным вводом платформы:

```sh
nsgo test -target macos
```

Цели: `macos`, `windows`, `linux`, `web`, `ios`, `ios_simulator`, `tvos_simulator`, `watchos_simulator`, `android` или `all`.

- `app.Screenshot("en/library")` сохраняет PNG в `.nsgo/test/screenshots/<target>/`. `app.Capture()` возвращает изображение.
- Тестовые окна не перехватывают фокус у приложения, в котором вы работаете. `-activate` разрешает это, если тесту нужно.
- На телефонах тесты устанавливаются рядом с вашим приложением и потом удаляются.
- `-timeout` задаёт срок каждого теста, по умолчанию три минуты.
- `-env KEY=VALUE` передаёт переменную тестам, даже на телефоне.
- `nsgotest.Measure()` работает на реальных часах для замеров скорости; `app.Mark` подписывает замеры, а `nsgotest.ProcessMemory()` читает память.
- Внутри веб-представления `page.SendInput(core.WebClick(...))` отправляет настоящие клики и клавиши; `Env.CanSendWebInput` сообщает, что поддерживает платформа.

Ставьте флаги NSGo перед папкой: `nsgo test -target web ./app`.

## Рисунки без окна

`nsgotest.Render` превращает записанный рисунок холста в изображение без окна, чтобы сравнивать пиксели:

```go
img, err := nsgotest.Render(app.Find("id:score").Drawing, core.Size{Width: 600, Height: 800}, 2)
```

- `nsgotest.PlatformTextEngine()` использует настоящие метрики текста системы на компьютерах.
- `GPUReadPixels` читает пиксели GPU-представления; программный GPU точен в пределах одной архитектуры, так что допускайте небольшой допуск между машинами.
- `nsgotest.NoGPU()` тестирует запасной вариант без GPU.
- `nsgotest.TranslateShader` проверяет, что шейдер компилируется для всех бэкендов.

## Виджеты и Live Activities

`nsgotest.Widgets(true)` записывает то, что публикует приложение; `app.Widgets()` читает временные шкалы. `nsgotest.LiveActivities(true)` записывает Live Activities; `app.LiveActivities()` читает их. `false` тестирует случай недоступности.

## Отчёты о медиа

`app.Play(selector, core.VideoInfo{Duration: time.Second})` сообщает о загруженном видео. `app.NowPlaying()` читает, что приложение опубликовало в системных медиа-элементах, а `app.MediaCommand` отправляет ему команду.

## Тесты TSX

Файлы `*.test.tsx` приложения NSGo TSX запускаются вместе с его тестами Go; см. [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).
