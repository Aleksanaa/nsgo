---
title: Введение
description: Что такое NSGo, где он работает и с чего начать.
order: 1
---

NSGo — кроссплатформенный фреймворк нативного интерфейса на Go. Вы пишете приложение один раз, на Go, и каждая платформа рисует его своими собственными представлениями.

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

Приложение — это пакет main на Go. Компоненты возвращают элементы: представления, текст и элементы управления из `ui`. Состояние хранится в сигналах, и при изменении сигнала обновляется только то, что его читает. То же приложение можно написать на TSX с классами Tailwind с помощью [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Где работает

| Платформа | Чем рисует |
| --- | --- |
| iOS и App Clips | UIKit и Core Text |
| tvOS | UIKit, с управлением фокусом пульта |
| watchOS | SwiftUI и Core Graphics |
| Android | Представления Android |
| macOS | AppKit и Core Text |
| Windows | Direct2D и DirectWrite |
| Linux | GTK 4, Pango и Cairo |
| Web | Элементы DOM из WebAssembly |
| HarmonyOS, экспериментально | ArkUI |
| [Мини-программы](building/mini-programs.md), экспериментально | Представления WeChat, QQ, Alipay и Douyin |
| [Мини-игры](building/mini-games.md), экспериментально | Холст, на котором Go рисует свои представления |

Любая цель собирается на Mac с Go; цели Apple дополнительно требуют Xcode. Инструмент `nsgo` создаёт, запускает, тестирует и упаковывает приложения. Для мини-программ `nsgo build` автоматически разбивает крупные модули WebAssembly на подпакеты, чтобы уложиться в лимит 2 МБ основного пакета.

Для 2D- и 3D-игр [NSGo Game](https://nsgo.dev/game/) собирает мультиплатформенные игры на Go для macOS, iOS, Windows, Linux, Android, веба, а также [мини-игр](building/mini-games.md) WeChat и Douyin.

Движок на Go владеет приложением: его состоянием, стилями, раскладкой и текстом. Каждое обновление даёт пакет изменений, который тонкий бэкенд применяет к представлениям платформы.

## Статус

Дальнейшие планы перечислены в [дорожной карте](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md). NSGo переносит на Go дизайн [Native Shell](https://github.com/longbridge/nsh).

## С чего начать

Читайте в таком порядке; каждый шаг опирается только на предыдущие.

1. **[Установка](getting-started.md)**: установите `nsgo`, создайте приложение и запустите его.
2. **[Приложение задач](tutorials/todo.md)**: состояние, список и тест примерно за десять минут. Затем [приложение заметок](tutorials/notes.md) и [список, загружаемый из сети](tutorials/repos.md).
3. **Основные концепции**: сначала [компоненты и состояние](components.md), [раскладка](layout.md) и [стили](styles.md), остальное — по мере надобности.
4. **[Компоненты](ui.md)**: элементы управления `ui` с живыми демо. В `base` те же элементы без оформления, для авторов компонентов.
5. **[Запуск и отладка](debugging.md)** и **[тестирование](testing.md)**.
6. **Возможности платформ**, например [файлы](files.md), [сеть](networking.md) и [уведомления](notifications.md), когда они нужны приложению.
7. **[Сборка и выпуск](building/index.md)**: пакеты, подпись, магазины и веб.

Как писать компоненты для чужих приложений — в разделе [Написание компонентов](authoring/index.md), а работа над самим NSGo — в разделе [Участие в разработке](contributing.md). [Живое демо](https://nsgo.dev/gallery/) показывает каждый компонент в браузере.

В примерах кода `cx` — это `*core.Scope`, который получает компонент, а блок — фрагмент компонента, если на странице не сказано иное.
