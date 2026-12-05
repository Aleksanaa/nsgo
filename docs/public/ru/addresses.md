---
title: Адреса приложения
description: Читайте и обновляйте адрес веб-приложения через историю браузера.
group: Основные концепции
order: 34
---

## Прочитать и задать адрес

`cx.AppURL()` читает адрес приложения, например `/films/42`. В вебе это URL страницы, поэтому перезагрузка или присланная ссылка открывают тот же экран. Какой экран показывает адрес, решает приложение.

```go
func Root(cx *core.Scope) core.Node {
    return core.View{Children: []core.Node{
        core.Text{ContentFunc: cx.AppURL},
        base.Button{Label: "Open film", OnPress: func(core.PressEvent) {
            if err := cx.SetAppURL("/films/42", core.AppURLOptions{
                History: core.HistoryPush,
            }); err != nil {
                // Show the error in the app's usual way.
            }
        }},
    }}
}
```

- `SetAppURL` заменяет текущую запись браузера; `HistoryPush` добавляет новую.
- `cx.OnAppURLChange` слышит «назад», «вперёд» и правки адреса.
- Кнопка «назад» браузера по-прежнему закрывает модальные окна и снимает страницы со стека.

На других платформах `AppURL` хранит последнюю ссылку, которой было открыто приложение.

## Обслуживание глубоких ссылок

Для путей вроде `/films/42` укажите, где развёрнуто приложение, и пусть сервер отвечает на маршруты приложения файлом `index.html`:

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
