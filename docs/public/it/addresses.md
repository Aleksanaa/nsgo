---
title: Indirizzi dell'app
description: Leggi e aggiorna l'indirizzo di un'app web tramite la cronologia del browser.
group: Concetti chiave
order: 34
---

## Leggere e impostare l'indirizzo

`cx.AppURL()` legge l'indirizzo dell'app, come `/films/42`. Sul web è l'URL della pagina, così un ricaricamento o un link condiviso può aprire la stessa schermata. È l'app a decidere quale schermata mostra un indirizzo.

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

- `SetAppURL` sostituisce la voce corrente del browser; `HistoryPush` ne aggiunge una.
- `cx.OnAppURLChange` ascolta indietro, avanti e modifiche dell'indirizzo.
- Il pulsante indietro del browser continua a chiudere i modali e a togliere pagine dalle pile.

Sulle altre piattaforme, `AppURL` conserva l'ultimo link con cui è stata aperta l'app.

## Servire i deep link

Per percorsi come `/films/42`, indica dove è pubblicata l'app e fai rispondere il server alle rotte dell'app con `index.html`:

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
