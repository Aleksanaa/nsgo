---
title: Localization
description: Translate an app's messages and follow the language it shows.
group: Core concepts
order: 33
---

## Messages

Put a YAML file per language in `locales/` beside `nsgo.yaml`, in ICU MessageFormat:

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build` and `test` turn each message into a Go function, such as `locales.Greeting(cx, "Ada")`, which follows the app's language as it changes. `nsgo i18n` does only that step.

- Messages format plurals, numbers and dates: `{d, date, medium}`.
- A `description` helps translators.
- `appName` names the app in each language; a key such as `NSCameraUsageDescription` translates that permission text ([permissions](permissions.md#usage-descriptions)).

## The language

`cx.SetLocale("de")` picks a language, and right-to-left languages flip the layout. `cx.SetLocale("")` follows the system again.

To find untranslated or cut-off text, run a pseudo-locale:

```sh
nsgo dev -lang en-XA
```

Any build takes `--nsgo-lang=en-XA` too.

## Weeks, times and measures

`i18n.Regional(cx)` gives the user's first day of the week, 12- or 24-hour clock, and units. Date pickers and time fields follow it. `i18n.RegionalOf(lang)` gives a language's defaults, with month and weekday names for building calendars.

## NSGo's own words

NSGo's own catalogs ship English (`en`), Japanese (`ja`) and Simplified Chinese (`zh-Hans`). For another language, add a key naming the package, such as `github.com/nsgo-dev/nsgo/base/locales`, with its messages in your file. `nsgo` warns when a dependency lacks one of your languages; `i18n: { coverage: off }` in `nsgo.yaml` turns that off.
