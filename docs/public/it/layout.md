---
title: Layout
description: Flexbox, grid, dimensioni e posizioni, con l'area sicura e la tastiera.
group: Concetti chiave
order: 21
---

## Riquadri

Ogni elemento è un riquadro in un flexbox, in colonna per impostazione predefinita, come in React Native.

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "One"},
		core.Text{Content: "Two"},
	},
}
```

- `Direction`: `Column`, `Row` o le loro forme `Reverse`; `Wrap` distribuisce i figli su più righe.
- `JustifyContent` posiziona i figli lungo l'asse, `AlignItems` di traverso, `AlignSelf` per un solo figlio.
- `Gap` li separa. `Padding` e `Margin` accettano `core.All`, `core.Symmetric` o `core.Edges`.

## Dimensioni

`Width`, `Height` e i loro `Min` e `Max` accettano `core.Pt` per i punti o `core.Pct` per una percentuale del genitore. `FlexGrow` prende lo spazio libero.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- Senza dimensioni, un riquadro prende quelle del contenuto.
- Un riquadro che cresce si restringe anche, come le viste scorrevoli e i riquadri attorno, così una lista scorre a qualunque profondità si trovi.
- Perché un testo in una riga vada a capo, dagli `FlexGrow: 1` o `FlexShrink: core.Shrink(1)`.
- `AspectRatio` è larghezza su altezza. `AutoMargin` spinge un riquadro da un lato.
- Uno schermo che riempie la finestra usa `FlexGrow: 1`.

## Grid

`DisplayGrid` usa la griglia CSS, con la sintassi delle tracce CSS:

```go
core.View{Style: core.Style{
	Display: core.DisplayGrid,
	GridTemplateColumns: "repeat(3, 1fr)",
	GridAutoRows: "44px",
	Gap: 12,
}, Children: []core.Node{
	core.View{Style: core.Style{GridColumn: core.GridLines{Start: core.GridSpan(2)}}},
}}
```

`repeat(auto-fill, minmax(160px, 1fr))` crea tante colonne quante ne entrano.

## Posizione

`Absolute` toglie un riquadro dal flusso e lo posiziona con `Top`, `Right`, `Bottom` e `Left` nell'antenato posizionato più vicino. `Fixed` lo posiziona nella finestra, qualunque cosa scorra; `Sticky` lo fissa nella vista scorrevole più vicina.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` impila i fratelli. `Overflow` ritaglia i figli. `DisplayNone` toglie un riquadro dal layout.

## Area sicura e tastiera

`PaddingEnv` aggiunge a un lato l'area sicura o la tastiera, così il contenuto evita le tacche e resta sopra la tastiera mentre si muove.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` copre tutti i lati. `cx.Env().SafeArea()` e `cx.Env().KeyboardHeight()` leggono i valori nel codice.

Sui pieghevoli, `cx.Env().Geometry()` elenca le regioni in cui una piega divide la finestra, e quanto è aperto il dispositivo. Nulla cambia da sé: l'app sceglie i suoi pannelli.

## Da destra a sinistra

`LayoutDirection` dispone un sottoalbero da destra a sinistra. Sinistra e destra in spaziature e posizioni significano inizio e fine, quindi si scambiano; `PhysicalEdges` le mantiene fisse.

## Classi Tailwind

`Class` accetta classi Tailwind, con breakpoint che seguono la finestra:

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

Da `sm:` a `2xl:` valgono da 40 a 96 rem di larghezza. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` e altre seguono l'ambiente. Le classi si fondono sotto `Style`.
