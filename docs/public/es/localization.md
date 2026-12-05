---
title: Localización
description: Traduce los mensajes de una app y sigue el idioma que muestra.
group: Conceptos básicos
order: 33
---

## Mensajes

Pon un archivo YAML por idioma en `locales/`, junto a `nsgo.yaml`, en ICU MessageFormat:

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build` y `test` convierten cada mensaje en una función Go, como `locales.Greeting(cx, "Ada")`, que sigue el idioma de la app cuando cambia. `nsgo i18n` hace solo ese paso.

- Los mensajes dan formato a plurales, números y fechas: `{d, date, medium}`.
- Una `description` ayuda a los traductores.
- `appName` nombra la app en cada idioma; una clave como `NSCameraUsageDescription` traduce ese texto de permiso ([permisos](permissions.md#descripciones-de-uso)).

## El idioma

`cx.SetLocale("de")` elige un idioma, y los idiomas de derecha a izquierda invierten el diseño. `cx.SetLocale("")` vuelve a seguir al sistema.

Para encontrar texto sin traducir o cortado, ejecuta un pseudoidioma:

```sh
nsgo dev -lang en-XA
```

Cualquier compilación también acepta `--nsgo-lang=en-XA`.

## Semanas, horas y medidas

`i18n.Regional(cx)` da el primer día de la semana del usuario, el reloj de 12 o 24 horas y las unidades. Los selectores de fecha y los campos de hora lo siguen. `i18n.RegionalOf(lang)` da los valores por defecto de un idioma, con nombres de meses y días para construir calendarios.

## Las palabras de NSGo

Los componentes de NSGo ya están traducidos. Para otro idioma, añade a tu archivo una clave con el nombre del paquete, como `github.com/nsgo-dev/nsgo/base/locales`, con sus mensajes. `nsgo` avisa cuando a una dependencia le falta uno de tus idiomas; `i18n: { coverage: off }` en `nsgo.yaml` lo desactiva.
