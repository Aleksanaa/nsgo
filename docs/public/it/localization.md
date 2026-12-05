---
title: Localizzazione
description: Traduci i messaggi di un'app e segui la lingua che mostra.
group: Concetti chiave
order: 33
---

## Messaggi

Metti un file YAML per lingua in `locales/` accanto a `nsgo.yaml`, in ICU MessageFormat:

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build` e `test` trasformano ogni messaggio in una funzione Go, come `locales.Greeting(cx, "Ada")`, che segue la lingua dell'app quando cambia. `nsgo i18n` esegue solo questo passo.

- I messaggi formattano plurali, numeri e date: `{d, date, medium}`.
- Una `description` aiuta i traduttori.
- `appName` dà il nome all'app in ogni lingua; una chiave come `NSCameraUsageDescription` traduce quel testo di permesso ([permessi](permissions.md#descrizioni-duso)).

## La lingua

`cx.SetLocale("de")` sceglie una lingua, e le lingue da destra a sinistra specchiano il layout. `cx.SetLocale("")` torna a seguire il sistema.

Per trovare testo non tradotto o tagliato, esegui una pseudo-locale:

```sh
nsgo dev -lang en-XA
```

Qualsiasi build accetta anche `--nsgo-lang=en-XA`.

## Settimane, orari e misure

`i18n.Regional(cx)` dà il primo giorno della settimana dell'utente, l'orologio a 12 o 24 ore e le unità. Selettori di data e campi orario lo seguono. `i18n.RegionalOf(lang)` dà i valori predefiniti di una lingua, con i nomi di mesi e giorni per costruire calendari.

## Le parole di NSGo

I componenti di NSGo sono già tradotti. Per un'altra lingua, aggiungi una chiave con il nome del package, come `github.com/nsgo-dev/nsgo/base/locales`, con i suoi messaggi nel tuo file. `nsgo` avvisa quando a una dipendenza manca una delle tue lingue; `i18n: { coverage: off }` in `nsgo.yaml` lo disattiva.
