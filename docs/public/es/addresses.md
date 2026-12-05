---
title: Direcciones de la app
description: Lee y actualiza la dirección de una app web mediante el historial del navegador.
group: Conceptos básicos
order: 34
---

## Leer y establecer la dirección

`cx.AppURL()` lee la dirección de la app, como `/films/42`. En la web es la URL de la página, así que una recarga o un enlace compartido abren la misma vista. La app decide qué vista muestra cada dirección.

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

- `SetAppURL` sustituye la entrada actual del navegador; `HistoryPush` añade una.
- `cx.OnAppURLChange` recibe atrás, adelante y ediciones de la dirección.
- El botón atrás del navegador sigue cerrando modales y retrocediendo en pilas.

En otras plataformas, `AppURL` guarda el último enlace con el que se abrió la app.

## Servir enlaces profundos

Para rutas como `/films/42`, indica dónde está desplegada la app y haz que el servidor responda a las rutas de la app con `index.html`:

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
