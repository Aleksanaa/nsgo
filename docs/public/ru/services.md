---
title: Сервисы платформы
description: Оповещения, буфер обмена, ссылки и файлы, меню, жизненный цикл приложения, батарея, ориентация и жесты.
group: Возможности платформ
order: 62
---

## Оповещения и буфер обмена

`cx.ShowAlert` показывает системное оповещение или лист действий и отвечает индексом нажатого действия:

```go
cx.ShowAlert(core.AlertConfig{
	Title:   "Delete the file?",
	Message: "This cannot be undone.",
	Actions: []core.AlertAction{
		{Label: "Cancel", Role: core.AlertCancel},
		{Label: "Delete", Role: core.AlertDestructive},
	},
}, func(index int) {
	if index == 1 {
		remove()
	}
})
```

Читайте и пишите буфер обмена; чтение отвечает асинхронно:

```go
cx.ReadClipboard(func(text string) { pasted.Set(text) })
cx.SetClipboard("Hello")
```

- `SetClipboardImage` и `ReadClipboardImage` работают с изображениями.
- На компьютерах `WriteClipboardFiles` копирует файлы, как файловый менеджер:

```go
cx.WriteClipboardFiles([]string{exported}, func(err error) {
	if err != nil {
		status.Set(err.Error())
	}
})
```

- На macOS и Windows `ReadClipboardItems` и `WriteClipboardItems` сохраняют и восстанавливают все форматы буфера; `ClipboardChangeCount` замечает новое копирование.

## Открытие ссылок и файлов

`cx.OpenURL` открывает ссылку в браузере или в подходящем приложении. `core.CheckURL` сообщает, допустим ли URL:

```go
if err := core.CheckURL(url); err == nil {
	cx.OpenURL(url, func(opened bool) {
		if !opened {
			status.Set("No app opens that link.")
		}
	})
}
```

- `cx.OpenFile` открывает файл в приложении по умолчанию.
- `cx.Share` показывает лист «Поделиться» для файлов или текста:

```go
cx.Share(core.ShareOptions{
	Files: []core.SharedFile{{Path: path, Name: "Notes.txt"}},
	Text:  "A note from NSGo",
}, func(shown bool, err error) {})
```

- `mobile.OnShared` получает то, чем другие приложения делятся с вашим ([приём данных](building/integration.md#приём-данных-на-ios)).
- На компьютерах `desktop.RevealFile` показывает файл в Finder или Проводнике, а `desktop.TrashFile` перемещает его в корзину.
- `desktop.QuickLook` показывает предпросмотр файлов на macOS, Windows и GNOME:

```go
if desktop.CanQuickLook(cx) {
	desktop.QuickLook(cx, []string{reportPath, sourcePath}, 0)
}
```

- `desktop.LookUp` показывает словарь macOS для выделенного текста:

```go
var area core.Ref
var selected core.TextSelection
core.View{Ref: &area, Selectable: true, OnTextSelection: func(s core.TextSelection) { selected = s }, Children: subtitles}
// From a menu item or a shortcut:
if desktop.CanLookUp(cx) {
	desktop.LookUp(cx, selected.Text, &area, selected.Bounds)
}
```

## Иконки в нативных меню

`desktop.MenuItem.Icon` показывает иконку в меню приложения, Dock, трея и всплывающих меню. Одноцветный SVG следует цвету текста меню.

```go
desktop.SetApplicationMenu(cx, []desktop.MenuItem{{
	Label: "File",
	Items: []desktop.MenuItem{
		{Label: "Open Folder…", Icon: desktop.MenuIcon{SVG: lucide.Folder()}, OnSelect: openFolder},
		{Label: "Export", Icon: desktop.MenuIcon{Data: exportPNG, Template: true}, OnSelect: exportFile},
	},
}})
```

## Жизненный цикл и устройство

- `cx.Env().Lifecycle()` сообщает, активно ли приложение, неактивно или в фоне.
- `cx.OnQuit` сохраняет работу при выходе из приложения, давая 200 мс на завершение:

```go
cx.OnQuit(func(ctx context.Context) { saveDraft(ctx) })
```

- `desktop.OnQuitRequest` может отменить или отложить выход, например чтобы спросить о несохранённых изменениях. `Forced()` равно true при выходе из системы и когда установщик или деинсталлятор Windows закрывает приложение, когда ждать нельзя.
- `cx.OnKey` привязывает сочетание клавиш; `core.KeyOptions` задаёт, где оно работает.
- `cx.OnOpenFiles` получает документы, открытые приложением.
- `desktop.FrontmostApp` сообщает, какое приложение на переднем плане, — для настольных питомцев и трекеров времени.
- `cx.Env().DeviceName()` и `DeviceModel()` определяют устройство.
- `cx.Env().ThermalState()` и `LowPowerMode()` помогают приложению снизить нагрузку.

## Батарея

`cx.Env().Battery()` даёт заряд от 0 до 1 и признак зарядки; `cx.OnBatteryChange` слышит изменения.

```go
battery := cx.Env().Battery()
if battery.State == core.BatteryUnplugged && battery.Level >= 0 && battery.Level <= 0.2 {
	// Offer to wait for a charger.
}
cx.OnBatteryChange(func(b core.Battery) { log.Printf("battery %v %v", b.Level, b.State) })
```

## Не давать экрану гаснуть

`cx.KeepAwake("Playing video", core.KeepAwakeOptions{Display: true})` держит экран включённым, пока вы не вызовете возвращённую функцию освобождения или не закончится scope.

## Ориентация интерфейса

`cx.RequestOrientation(core.OrientationLandscape)` запрашивает альбомную ориентацию, например для полноэкранного плеера, до конца своего scope. В браузере сначала войдите в полноэкранный режим через `desktop.ToggleFullScreen(cx)` по нажатию.

## Системные жесты у краёв

Игра с элементами управления у края экрана может попросить систему откладывать свои жесты у краёв, пока они активны:

```go
release := mobile.DeferSystemGestures(cx, mobile.SystemGestureOptions{
	IOSEdges: mobile.GestureEdgeBottom,
	AndroidRects: []core.Bounds{{
		Origin: core.Point{Y: 120},
		Size:   core.Size{Width: 24, Height: 96},
	}},
})
```

## Наложения на Android

`mobile.OpenOverlay` показывает представление поверх других приложений на Android, например плавающий счёт. Нужно `SYSTEM_ALERT_WINDOW` в `android.permissions`, выданное в системных настройках:

```go
mobile.RequestOverlayPermission(cx, func(p core.OverlayPermission) {
	if p == mobile.OverlayGranted {
		mobile.OpenOverlay(cx, mobile.OverlayOptions{Width: 200, Height: 80}, Score)
	}
})
```
