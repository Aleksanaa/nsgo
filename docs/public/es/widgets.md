---
title: Widgets
description: Muestra las vistas de la app en la pantalla de inicio, la pantalla bloqueada, el escritorio del Mac y el lanzador de Android.
group: Funciones de plataforma
order: 74
---

Los widgets muestran un vistazo de la app, esté o no en marcha, en iPhone, iPad, Mac y Android.

## Un tipo de widget

Declara cada tipo en `nsgo.yaml`:

```yaml
widgets:
  - kind: counter
    name: Counter                 # shown in the system's gallery of widgets
    description: Shows the count.
    families: [small, medium, circular]  # also large, extra_large, rectangular and inline
# apple: { app_group: group.dev.example.hello }  # the shared App Group, group.<id> by default
```

`build` compila la extensión de widgets de Apple con el compilador Swift de Xcode; Android dibuja el mismo contenido como App Widgets. `name` y `description` pueden ser claves de catálogo, para traducirlos.

Una compilación para la Mac App Store necesita `apple.app_group` y los perfiles `sign.macos_profile` y `sign.widgets_profile` ([tiendas](building/stores.md)).

## Una línea de tiempo

`widget.Update` fija lo que muestra un tipo, como entradas que el sistema alterna en sus fechas, sin la app:

```go
err := widget.Update("counter", widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Count", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Text{Content: strconv.Itoa(n), Style: widget.Style{FontSize: 44, FontWeight: core.FontWeightBold}},
	}},
})
```

- Una `Date` cero significa ahora.
- `Entry.Families` da a un tamaño su propia vista; `Entry.URL` abre la app al pulsarlo.
- En segundo plano, iOS permite unas pocas decenas de actualizaciones al día.
- `widget.Available` dice si los widgets funcionan; puede ejecutarse antes de `nsgo.Run`.

## Vistas

Las vistas de widget se colocan como en SwiftUI: `Text`, `Symbol`, `Image`, `Column`, `Row`, `Stack`, `Spacer`, `Divider`, `Rectangle`, `Progress`, `Gauge` y `Date`, cuyos formatos `Timer` y `Relative` cuentan solos:

```go
widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Next hour in", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Date{Time: hour, Format: widget.Timer, Style: widget.Style{TextStyle: widget.Title2, FontVariant: core.FontTabularNums}},
		widget.Progress{Value: 0.4, Style: widget.Style{Color: widget.Accent}},
	}},
}
```

`widget.Primary`, `Secondary` y `Accent` siguen la apariencia.

## Botones

`widget.Button` ejecuta `widget.OnAction` sin abrir la app, en iOS 17 y macOS 14 o posteriores. Registra el manejador en `main`, antes de `nsgo.Run`, y llama a `widget.Update` antes de que termine:

```go
widget.Button{Action: "refresh", Children: []widget.View{
    widget.Text{Content: "Refresh"},
}}
```

## Android

El lanzador elige un tamaño a partir de las dimensiones del widget. Los enlaces abren la app mediante un esquema de `url_schemes`. Las entradas futuras pueden llegar tarde en segundo plano. Usa `Image` para las ilustraciones, ya que solo se dibujan los símbolos habituales. Los anfitriones integrados no tienen widgets.
