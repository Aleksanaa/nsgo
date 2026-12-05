---
title: Widget
description: Mostra le viste dell'app nella schermata Home, nella schermata di blocco, sulla scrivania del Mac e nel launcher di Android.
group: Funzionalità di piattaforma
order: 74
---

I widget mostrano uno sguardo sull'app, che sia in esecuzione o no, su iPhone, iPad, Mac e Android.

## Un tipo di widget

Dichiara ogni tipo in `nsgo.yaml`:

```yaml
widgets:
  - kind: counter
    name: Counter                 # shown in the system's gallery of widgets
    description: Shows the count.
    families: [small, medium, circular]  # also large, extra_large, rectangular and inline
# apple: { app_group: group.dev.example.hello }  # the shared App Group, group.<id> by default
```

`build` compila l'estensione widget di Apple con il compilatore Swift di Xcode; Android disegna lo stesso contenuto come App Widget. `name` e `description` possono essere chiavi di catalogo, per tradurli.

Una build per il Mac App Store richiede `apple.app_group` e i profili `sign.macos_profile` e `sign.widgets_profile` ([store](building/stores.md)).

## Una timeline

`widget.Update` imposta cosa mostra un tipo, come voci tra cui il sistema passa alle loro date, senza l'app:

```go
err := widget.Update("counter", widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Count", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Text{Content: strconv.Itoa(n), Style: widget.Style{FontSize: 44, FontWeight: core.FontWeightBold}},
	}},
})
```

- Una `Date` zero significa adesso.
- `Entry.Families` dà a una famiglia la propria vista; `Entry.URL` apre l'app al tocco.
- In background, iOS permette qualche decina di aggiornamenti al giorno.
- `widget.Available` dice se i widget funzionano; può essere eseguito prima di `nsgo.Run`.

## Viste

Le viste dei widget si dispongono come in SwiftUI: `Text`, `Symbol`, `Image`, `Column`, `Row`, `Stack`, `Spacer`, `Divider`, `Rectangle`, `Progress`, `Gauge` e `Date`, i cui formati `Timer` e `Relative` contano da sé:

```go
widget.Entry{
	View: widget.Column{Style: widget.Style{Gap: 4}, Children: []widget.View{
		widget.Text{Content: "Next hour in", Style: widget.Style{TextStyle: widget.Caption, Color: widget.Secondary}},
		widget.Date{Time: hour, Format: widget.Timer, Style: widget.Style{TextStyle: widget.Title2, FontVariant: core.FontTabularNums}},
		widget.Progress{Value: 0.4, Style: widget.Style{Color: widget.Accent}},
	}},
}
```

`widget.Primary`, `Secondary` e `Accent` seguono l'aspetto.

## Pulsanti

`widget.Button` esegue `widget.OnAction` senza aprire l'app, su iOS 17 e macOS 14 e successivi. Registra il gestore in `main`, prima di `nsgo.Run`, e chiama `widget.Update` prima che ritorni:

```go
widget.Button{Action: "refresh", Children: []widget.View{
    widget.Text{Content: "Refresh"},
}}
```

## Android

Il launcher sceglie una famiglia in base alla dimensione del widget. I link aprono l'app tramite uno schema in `url_schemes`. Le voci future possono arrivare in ritardo in background. Usa `Image` per le illustrazioni, perché vengono disegnati solo i simboli comuni. Gli host incorporati non hanno widget.
