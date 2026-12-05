---
title: Lokalisierung
description: Die Meldungen einer App übersetzen und der angezeigten Sprache folgen.
group: Kernkonzepte
order: 33
---

## Meldungen

Lege pro Sprache eine YAML-Datei in `locales/` neben `nsgo.yaml`, im ICU MessageFormat:

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build` und `test` machen aus jeder Meldung eine Go-Funktion, etwa `locales.Greeting(cx, "Ada")`, die der Sprache der App folgt, wenn sie sich ändert. `nsgo i18n` erledigt nur diesen Schritt.

- Meldungen formatieren Plurale, Zahlen und Daten: `{d, date, medium}`.
- Eine `description` hilft Übersetzern.
- `appName` benennt die App in jeder Sprache; ein Schlüssel wie `NSCameraUsageDescription` übersetzt diesen Berechtigungstext ([Berechtigungen](permissions.md#nutzungsbeschreibungen)).

## Die Sprache

`cx.SetLocale("de")` wählt eine Sprache, und Sprachen von rechts nach links spiegeln das Layout. `cx.SetLocale("")` folgt wieder dem System.

Um unübersetzten oder abgeschnittenen Text zu finden, starte eine Pseudo-Locale:

```sh
nsgo dev -lang en-XA
```

Jeder Build nimmt auch `--nsgo-lang=en-XA`.

## Wochen, Uhrzeiten und Maße

`i18n.Regional(cx)` liefert den ersten Wochentag des Nutzers, 12- oder 24-Stunden-Uhr und Einheiten. Datumsauswahl und Zeitfelder folgen ihm. `i18n.RegionalOf(lang)` liefert die Vorgaben einer Sprache, mit Monats- und Wochentagsnamen zum Bauen von Kalendern.

## NSGos eigene Wörter

Die Komponenten von NSGo sind bereits übersetzt. Für eine weitere Sprache füge einen Schlüssel mit dem Paketnamen hinzu, etwa `github.com/nsgo-dev/nsgo/base/locales`, mit seinen Meldungen in deiner Datei. `nsgo` warnt, wenn einer Abhängigkeit eine deiner Sprachen fehlt; `i18n: { coverage: off }` in `nsgo.yaml` schaltet das ab.
