---
title: Accessibilità
description: Etichette, ruoli, valori, azioni e focus per screen reader e tastiere.
group: Concetti chiave
order: 32
---

I componenti di `ui` sono già accessibili. Questa pagina riguarda le viste che costruisci tu.

## Cosa legge uno screen reader

- `Label`: cosa dice. Un testo senza etichetta legge il suo contenuto.
- `Role`: cos'è, come `core.RoleButton`, `RoleHeader`, `RoleCheckbox` o `RoleAdjustable`.
- `Hint`: cosa fa attivarlo.
- `LabelFunc` e `HintFunc` seguono i segnali, come un cambio di lingua.

```go
core.View{
	Role:  core.RoleButton,
	Label: "Add to cart",
	Hint:  "Adds the item and opens the cart",
	OnPress: add,
	Children: []core.Node{core.Icon{SVG: lucide.ShoppingCart}},
}
```

`Accessible` legge un gruppo come un solo elemento, così nome e prezzo di una scheda arrivano insieme:

```go
core.View{Accessible: true, Label: "Apples, $1.20 a kilo", Children: []core.Node{
	core.Text{Content: "Apples"},
	core.Text{Content: "$1.20 a kilo"},
}}
```

- `AccessibilityElementsHidden` nasconde le decorazioni, come una freccia.
- `AccessibilityValue` dà un valore, come il numero di un cursore.
- `Checked`, `Selected`, `Expanded`, `Busy` e `Invalid` riportano lo stato di un controllo.

## Etichette visibili

`LabelFor` lega un testo a un controllo: premere il testo dà il focus al controllo, e il testo gli dà il nome.

```go
field := new(core.Ref)
return core.View{Children: []core.Node{
	core.Text{Content: "Email", LabelFor: field},
	base.Input{Ref: field},
}}
```

`LabelledBy` dà un nome a un controllo da più elementi.

## Azioni

`AccessibilityActions` elenca cosa può fare uno screen reader su un elemento, come aumentare e diminuire; `OnAccessibilityAction` le gestisce.

```go
core.View{
	Role: core.RoleAdjustable,
	Label: "Quantity",
	AccessibilityValue: func() core.AccessibilityValue {
		return core.AccessibilityValue{Max: 10, Now: float32(n.Get()), Text: fmt.Sprintf("%d items", n.Get())}
	},
	AccessibilityActions: []core.AccessibilityAction{{Name: core.ActionIncrement}, {Name: core.ActionDecrement}},
	OnAccessibilityAction: func(name string) {
		if name == core.ActionIncrement {
			n.Update(func(v int) int { return v + 1 })
		} else {
			n.Update(func(v int) int { return v - 1 })
		}
	},
	Children: quantityControls,
}
```

## Cambiamenti dal vivo

`LiveRegion` annuncia il testo di una vista quando cambia. `core.LiveRegionPolite` aspetta; `LiveRegionAssertive` interrompe. `cx.Announce` pronuncia un messaggio.

```go
core.Text{ContentFunc: func() string { return fmt.Sprintf("%d items in the basket", count.Get()) },
	LiveRegion: core.LiveRegionPolite}
```

## Focus e tastiera

Su desktop, web e Apple TV, le viste che accettano pressioni sono fermate del Tab. Invio e Spazio premono la vista con il focus, e le frecce si muovono tra schede, gruppi radio e menu.

- `NoFocus` toglie una fermata; `Focusable` ne aggiunge una.
- `Style.FocusVisible` disegna un anello di focus solo per il focus da tastiera.
- `Ref.Focus()` sposta il focus; `core.FocusedRef(cx)` ricorda dov'era, per ripristinarlo dopo.
- Anche i telefoni con tastiera fisica possono dare il focus agli elementi premibili.

## Le impostazioni dell'utente

`cx.Env()` riporta `ScreenReader()`, `ReduceMotion()`, `IncreaseContrast()`, `FontScale()` e `RTL()`. Il testo segue la dimensione del testo dell'utente, salvo `NoFontScaling`.
