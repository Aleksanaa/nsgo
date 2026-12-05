---
title: Mise en page
description: Flexbox, grid, tailles et positions, avec la zone sûre et le clavier.
group: Concepts clés
order: 21
---

## Boîtes

Chaque élément est une boîte dans un flexbox, en colonne par défaut, comme dans React Native.

```go
core.View{
	Style: core.Style{Direction: core.Row, Gap: 12, Padding: core.All(16), AlignItems: core.AlignCenter},
	Children: []core.Node{
		core.Text{Content: "One"},
		core.Text{Content: "Two"},
	},
}
```

- `Direction` : `Column`, `Row` ou leurs formes `Reverse` ; `Wrap` répartit les enfants sur plusieurs lignes.
- `JustifyContent` place les enfants le long de l'axe, `AlignItems` en travers, `AlignSelf` pour un seul enfant.
- `Gap` les espace. `Padding` et `Margin` prennent `core.All`, `core.Symmetric` ou `core.Edges`.

## Tailles

`Width`, `Height` et leurs `Min` et `Max` prennent `core.Pt` pour des points ou `core.Pct` pour un pourcentage du parent. `FlexGrow` prend l'espace libre.

```go
core.View{Style: core.Style{Direction: core.Row, Gap: 16}, Children: []core.Node{
	core.View{Style: core.Style{Width: core.Pt(220)}},
	core.View{Style: core.Style{FlexGrow: 1}},
}}
```

- Sans taille, une boîte prend celle de son contenu.
- Une boîte qui grandit rétrécit aussi, de même que les vues défilantes et les boîtes autour, donc une liste défile quelle que soit sa profondeur.
- Pour qu'un texte dans une ligne passe à la ligne, donnez-lui `FlexGrow: 1` ou `FlexShrink: core.Shrink(1)`.
- `AspectRatio` est la largeur sur la hauteur. `AutoMargin` pousse une boîte d'un côté.
- Un écran qui remplit la fenêtre prend `FlexGrow: 1`.

## Grid

`DisplayGrid` utilise la grille CSS, avec la syntaxe de pistes CSS :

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

`repeat(auto-fill, minmax(160px, 1fr))` crée autant de colonnes qu'il en tient.

## Position

`Absolute` sort une boîte du flux et la place avec `Top`, `Right`, `Bottom` et `Left` dans son plus proche ancêtre positionné. `Fixed` la place dans la fenêtre, quoi qui défile ; `Sticky` l'épingle dans la vue défilante la plus proche.

```go
core.View{Style: core.Style{Position: core.Absolute, Top: core.Pt(8), Right: core.Pt(8)}}
```

`ZIndex` empile les frères. `Overflow` rogne les enfants. `DisplayNone` retire une boîte de la mise en page.

## Zone sûre et clavier

`PaddingEnv` ajoute la zone sûre ou le clavier à un côté, pour que le contenu évite les encoches et reste au-dessus du clavier quand il bouge.

```go
core.View{Style: core.Style{
	Padding: core.All(16),
	PaddingEnv: core.EnvEdges{Top: core.EnvSafeArea, Bottom: core.EnvSafeArea},
}}
```

`core.EnvAll(core.EnvSafeArea)` couvre tous les côtés. `cx.Env().SafeArea()` et `cx.Env().KeyboardHeight()` lisent les valeurs dans le code.

Sur les pliables, `cx.Env().Geometry()` liste les régions en lesquelles un pli divise la fenêtre, et l'ouverture de l'appareil. Rien ne change tout seul : l'application choisit ses panneaux.

## De droite à gauche

`LayoutDirection` dispose un sous-arbre de droite à gauche. Gauche et droite dans les marges et positions signifient début et fin, et s'inversent donc ; `PhysicalEdges` les garde fixes.

## Classes Tailwind

`Class` prend des classes Tailwind, avec des points de rupture qui suivent la fenêtre :

```go
core.View{Class: "flex flex-col gap-3 p-4 md:flex-row md:gap-6 dark:bg-zinc-900 rtl:flex-row-reverse"}
```

`sm:` à `2xl:` s'appliquent de 40 à 96 rems de large. `dark:`, `rtl:`, `portrait:`, `ios:`, `android:`, `web:` et d'autres suivent l'environnement. Les classes fusionnent sous `Style`.
