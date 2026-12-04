---
title: Нативный код
description: Вызывайте системные API, поставляйте библиотеки и показывайте собственные представления на каждой платформе, от чистого Go до Objective-C, Win32, GTK, Java и DOM, или поместите приложение в собственный нативный проект.
group: Инструменты
order: 23
---

У NSGo нет собственного формата плагинов. Прежде чем писать платформенный код, поищите нужный сервис среди API NSGo ([Сервисы платформы](services.md)), а затем библиотеку на чистом Go, которая это делает. Остальное размещается в файлах, собираемых для каждой цели, и реализуется тем, до чего дотягивается Go-программа этой цели:

| Цель | Системные вызовы | Собственная библиотека | Собственное представление (`core.Native`) |
| --- | --- | --- | --- |
| macOS, iOS, tvOS | purego и его пакет `objc` | dylib или фреймворк в [`nsgo-natives.yaml`](native-libraries.md) | `NSView` или `UIView` |
| Windows | `syscall`, COM | DLL в `nsgo-natives.yaml` | Дочернее окно |
| Linux | purego | `.so` в `nsgo-natives.yaml` | `GtkWidget` |
| Android | Через класс Java | Java в [`android.classes`](building/configuration.md#нативные-классы-android) | Класс `View` |
| Веб | `syscall/js`; хост-модуль страницы | JavaScript, который импортирует хост-модуль | Элемент DOM |
| HarmonyOS, watchOS, мини-программы, терминал | Только чистый Go | — | — |

То, чего не может ни один из этих путей, например запись в манифесте Android помимо разрешения или entitlement Apple, который NSGo не записывает, относится к собственному нативному проекту, [встраивающему](embedding.md) приложение.

## Чистый Go

Go-программа работает в процессе приложения на каждой цели, а на Android — в собственном процессе рядом со средой выполнения Java, в обоих случаях с сетевым разрешением приложения. Библиотека Go, использующая только стандартную библиотеку и пакеты на чистом Go, собирается для каждой цели без ведома NSGo, поэтому предпочитайте её везде, где работа — это протокол, формат файла или кодек.

Например, DLNA-контроллер — это чистый Go: он находит рендереры, отправляя `M-SEARCH` протокола SSDP через UDP-мультикаст и читая ответы, управляет ими запросами SOAP по HTTP и может раздавать воспроизводимые ими медиафайлы через `net/http`. Тем не менее действуют два правила платформ:

- В iOS и в macOS начиная с 15 пользователь должен разрешить приложению доступ к локальной сети: запросите [`core.PermissionLocalNetwork`](permissions.md) перед первым поиском и объясните это в `NSLocalNetworkUsageDescription` в `apple.info`. Для отправки мультикаста из приложения iOS нужен также entitlement Apple `com.apple.developer.networking.multicast`, который самостоятельная сборка пока не записывает; встраивающий хост добавляет его в собственный таргет.
- Android доставляет мультикаст приложению, только пока оно удерживает блокировку мультикаста Wi-Fi, которую процесс Go получить не может. Ответы на `M-SEARCH` приходят по юникасту и в ней не нуждаются; собственным объявлениям рендерера она нужна, и её может взять класс Java ([Android](#android)).

## Платформенный код

Помещайте код каждой цели в файлы, которые выбирают её теги сборки, например `cast_darwin.go`, `cast_windows.go` и `cast_android.go`, за единым Go API, который вызывает приложение. Код приложения не может использовать cgo ни на одной цели.

Собственный код приложения выполняется в горутине движка, а не в главном потоке платформы, поэтому API, который можно вызывать только из главного потока, проходит через нативный компонент, чья фабрика и методы выполняются в главном потоке. Зарегистрируйте его через `nsgo.Run(root, nsgo.Component(name, factory))` и покажите через `core.Native`: его `Props` доходят до `SetProp`, когда меняются, `Ref.Command` доходит до `Command`, а то, что компонент отправляет через `NativeContext.Emit`, доходит до `OnEvent`. Компоненту, которому нечего показывать, задайте нулевой размер. Между целями различается только то, что возвращает `View`, и [`components_*.go`](https://github.com/nsgo-dev/nsgo/tree/main/examples/gallery) галереи строят по одному ползунку на каждой.

```go
core.Native{
	Component: "cast",
	Ref:       ref, // ref.Command("search", nil)
	Props:     map[string]any{"renderer": url},
	OnEvent:   func(name string, data any) { /* "found", … */ },
	Style:     core.Style{Width: core.Pt(0), Height: core.Pt(0)},
}
```

### macOS, iOS и tvOS

Обращайтесь к классам Objective-C через пакет `objc` из purego; Go-программа и есть процесс приложения.

```go
//go:build darwin

import "github.com/ebitengine/purego/objc"

var sel = objc.RegisterName

func newLabel(cx *core.NativeContext) core.NativeComponent {
	view := objc.ID(objc.GetClass("UILabel")).Send(sel("new")) // NSTextField on macOS
	cx.SetSize(core.Size{Width: 220, Height: 28})
	return &label{view: view, cx: cx} // View returns view
}
```

`objc.RegisterClass` создаёт цели и делегаты, нужные обратным вызовам. Для того, что доступно только из Swift, соберите в Xcode динамический фреймворк, экспортирующий функции C через `@_cdecl`, объявите его двоичный файл в разделах `ios` и `ios_simulator` (или как dylib в `macos_arm64`) в `nsgo-natives.yaml` пакета Go и загрузите его через `purego.Dlopen` из каталога `Frameworks` приложения рядом с исполняемым файлом ([Нативные библиотеки](native-libraries.md#упаковка-и-загрузка)).

### Windows

Вызывайте Win32 через `syscall.NewLazyDLL`, а COM — через таблицы виртуальных методов его интерфейсов. Представление компонента — дочернее окно, созданное через `CreateWindowExW` с собственным классом окна, которое следует за своим элементом. Собственная DLL размещается в разделах `windows_x64` и `windows_arm64` в `nsgo-natives.yaml` и загружается рядом с исполняемым файлом.

```go
//go:build windows

var (
	user32         = syscall.NewLazyDLL("user32.dll")
	createWindowEx = user32.NewProc("CreateWindowExW")
)
```

### Linux

Загружайте системные библиотеки через `purego.Dlopen` и связывайте их функции через `purego.RegisterLibFunc`; NSGo уже загружает так GTK 4, а представление компонента — указатель на `GtkWidget`. Собственная библиотека размещается в разделах `linux_x64` и `linux_arm64` в `nsgo-natives.yaml`, чей раздел `linux` называет нужные ей пакеты дистрибутива ([Пакеты Linux](native-libraries.md#пакеты-linux)).

```go
//go:build linux && !android

gtk, err := purego.Dlopen("libgtk-4.so.1", purego.RTLD_NOW|purego.RTLD_GLOBAL)
purego.RegisterLibFunc(&gtkScaleNewWithRange, gtk, "gtk_scale_new_with_range")
```

### Android

Go-программа не может вызывать Java напрямую: код Java доходит до неё как подкласс `View`, который среда выполнения Java создаёт через рефлексию. `View` его Go-компонента возвращает имя класса.

```java
package com.example.cast;

public final class CastView extends android.view.View {
	public interface OnFoundListener { void onFound(String location); }

	public CastView(android.content.Context context) { super(context); }

	public void setOnFoundListener(OnFoundListener l) { /* keep it, call it */ }
	public void setRenderer(String location) { /* a prop */ }
	public void search(double seconds) { /* a command */ }
}
```

```go
//go:build android

type castView struct{}

func (castView) View() any           { return "com.example.cast.CastView" }
func (castView) SetProp(string, any) {}
func (castView) Command(string, any) {}
func (castView) Close()              {}
```

- Проп вызывает одноимённый метод `set` класса с одним аргументом: `renderer` вызывает `setRenderer`. Значения передаются так же, как в JSON.
- `ref.Command("search", []any{5.0})` вызывает публичный метод `search`, параметры которого принимают эти аргументы.
- Каждый `setOn…Listener`, который объявляет класс, получает слушатель, чьи обратные вызовы доходят до `OnEvent` под именем своего метода, с аргументами в виде списка: `onFound` приносит `[]any{location}`.
- У класса есть публичный конструктор, принимающий `Context`, и он существует, только пока его элемент находится в дереве.

Скомпилируйте класс и используемые им библиотеки Java с помощью D8 (`--min-api 28`) в `.dex` или DEX JAR и перечислите его в `android.classes` в `nsgo.yaml`, а нужные ему разрешения манифеста сверх разрешений среды выполнения — в `android.permissions`. Среда выполнения уже объявляет `CHANGE_WIFI_MULTICAST_STATE`, нужное для блокировки мультикаста. Для подготовки DEX нужен инструментарий Android, для сборки приложения — нет.

```yaml
android:
  classes: [java/cast.jar]
```

[Нативный пример для Android](https://github.com/nsgo-dev/nsgo/tree/main/examples/android-native) показывает класс с пропом из Go.

### Веб

Приложение — это WebAssembly на странице, поэтому `syscall/js` дотягивается до API браузера, а представление компонента — элемент DOM. Собственный JavaScript размещается в модуле, который называет `web.host` в `nsgo.yaml`: его `createHost(player)` возвращает хост, отвечающий на `cx.CallHost` и `cx.PostHost`, как это делает страница, встраивающая приложение ([Встраивание](embedding.md#веб)).

```go
//go:build js && wasm && !nsgoharmony && !nsgominiprogram

el := js.Global().Get("document").Call("createElement", "input")
```

### HarmonyOS, watchOS, мини-программы и терминал

Эти цели не размещают собственные нативные компоненты приложения и не загружают объявленные им библиотеки: то, что не покрывают API NSGo, там пишется на чистом Go. `core.Native` в мини-программе сообщает `errors.ErrUnsupported` через `OnError`.

## Нативный проект вокруг приложения

Когда приложению нужно то, что самостоятельная сборка объявить не может, соберите его с `-embed` и поместите в собственный проект Xcode, Gradle или Go либо на веб-страницу. Хост пишет нативный код на своём языке, регистрирует нативные компоненты для каждого представления и отвечает приложению через [канал хоста](embedding.md#канал-хоста): `cx.CallHost` и `cx.PostHost` вызывают обработчики хоста, а `cx.OnHostEvent` получает то, что он отправляет. Каждый хост показан на странице [Встраивание](embedding.md).
