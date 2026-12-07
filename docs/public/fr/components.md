---
title: Composants et état
description: Éléments, composants, signaux et styles.
group: Concepts clés
order: 20
---

## Éléments

L'écran est un arbre d'éléments, qui sont de simples structs Go. `core` a les primitives, comme `View`, `Text`, `Image`, `Scroll` et `Input`. `ui` a les contrôles stylés, comme `Button` et `Select`.

```go
core.View{
	Style: core.Style{Padding: core.All(24), Gap: 12},
	Children: []core.Node{
		core.Text{Content: "Hello"},
	},
}
```

D'autres éléments affichent [pages web, vidéo et caméra](web-views.md).

## Composants

Un composant est une fonction qui prend un scope et renvoie un élément. Il s'exécute **une seule fois** ; les signaux pilotent ce qui change ensuite.

```go
func Greeting(cx *core.Scope) core.Node {
	return core.Text{Content: "Hello from NSGo"}
}
```

Un composant avec des props est un type avec une méthode `Render` :

```go
type Badge struct{ Text string }

func (b Badge) Render(*core.Scope) core.Node {
	return core.Text{Content: b.Text}
}
```

## Signaux

Un signal contient une valeur. Une fonction qui le lit, comme `ContentFunc`, se réexécute quand il change, et seule cette partie de l'écran se met à jour.

```go
count := core.NewSignal(cx, 0)

core.Text{ContentFunc: func() string {
	n := count.Get()
	if n == 1 {
		return "Pressed 1 time"
	}
	return fmt.Sprintf("Pressed %d times", n)
}}

ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }}
```

Pour une liste, `core.NewCollection` garde chaque élément dans son propre signal, donc changer un élément met à jour une seule ligne :

```go
todos := core.NewCollection(cx, func(t Todo) int { return t.ID }, nil)

core.List{Count: todos.Len, Key: func(i int) any { return todos.KeyAt(i) },
	Row: func(cx *core.Scope, row core.ListRow) core.Node {
		return core.Text{ContentFunc: func() string { t, _ := todos.At(row.Index()); return t.Title }}
	}}

todos.Update(id, func(t Todo) Todo { t.Done = true; return t })
```

D'autres états bâtis sur les signaux :

- `core.NewSelector` : quelle clé est sélectionnée, en ne mettant à jour que les lignes qui changent.
- `core.NewHistory` : une valeur avec annuler et rétablir.
- `core.NewPersisted` : une valeur enregistrée dans le stockage de l'application.
- `core.From` : une valeur venue de l'extérieur, comme un abonnement sur une autre goroutine.

## Lire une valeur de contexte

`core.NewKey` crée une clé de contexte. `key.Provide(cx, value)` donne la valeur au scope en cours d'exécution et à tout ce qui est en dessous ; `key.Use(cx)` renvoie la valeur la plus proche au-dessus du scope en cours, ou au-dessus de `cx` si aucun ne s'exécute, sinon la valeur par défaut de la clé.

Une fonction qui reçoit un autre scope, comme celui d'une extension, peut s'exécuter pendant le rendu d'une autre partie de l'arbre. Pour lire depuis ce scope, appelez `Use` dans son `Run` :

```go
var sessionKey = core.NewKey("session", "")

func session(owner *core.Scope) string {
	var s string
	owner.Run(func() { s = sessionKey.Use(owner) })
	return s
}
```

`Run` ne suit aucune lecture : si la clé contient un signal, appelez son `Get` après le retour de `Run` pour que l'appelant se mette à jour quand il change.

## Styles

`core.Style` suit CSS : flexbox et grid, marges intérieures, coins, bordures, ombres et plus. Les éléments acceptent aussi des classes Tailwind :

```go
core.Text{Content: "Done", Class: "self-start rounded-full bg-zinc-100 px-3 py-1 text-sm"}
```

Voir [Mise en page](layout.md) et [Styles et thèmes](styles.md).

## Applications de bureau

`nsgo.Run(Root)` affiche une fenêtre. Une application de bureau qui ouvre ses propres fenêtres, panneaux et icônes de barre d'état passe plutôt une fonction de l'application : voir [Fenêtres et panneaux](windows.md).

## Terminal

`base/terminal` exécute un terminal : voir [Terminal](terminal.md).
