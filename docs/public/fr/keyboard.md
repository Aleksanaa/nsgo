---
title: Clavier et pointeur
description: Raccourcis clavier, enregistreurs de raccourcis, interrogation des touches, boutons de souris et verrouillage du pointeur.
group: Fonctionnalités plateforme
order: 64
---

## Raccourcis

`cx.OnKey` lie un raccourci tant que son propriétaire s'affiche. Les séquences de frappes fonctionnent aussi :

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
stop := cx.OnKeySequence([]string{"ctrl+k", "ctrl+c"}, commentLine)
```

- `mod` est Cmd sur les plateformes Apple et Ctrl ailleurs.
- `cx.OnKeyWith` prend des options, comme un `Title` qui liste le raccourci dans le menu clavier de l'iPad.
- `cx.KeyLabel` écrit un raccourci à la façon de la plateforme, comme `⌘K` ou `Ctrl+K`.
- Les éléments Édition du menu de l'application agissent sur le champ focalisé.

## Enregistrer un raccourci

Le `OnKeyDown` d'une vue `Focusable` entend chaque touche en premier ; renvoyer `true` la soustrait aux liaisons de l'application. `KeyEvent.Shortcut()` écrit la frappe comme `OnKey` l'accepte :

```go
core.View{
	Focusable: func() bool { return true },
	OnKeyDown: func(e core.KeyEvent) bool {
		if s := e.Shortcut(); s != "" {
			shortcut.Set(s)
		}
		return true
	},
	OnKeyUp: func(core.KeyEvent) { recording.Set(false) },
	Children: []core.Node{core.Text{ContentFunc: shortcut.Get}},
}
```

## Touches et boutons de souris

Les jeux interrogent plutôt les touches : `core.KeyHeld(cx, "left")` et `core.KeysDown(cx)` lisent ce qui est maintenu, dans une boucle d'images :

```go
var loop func(time.Time)
loop = func(time.Time) {
	if core.KeyHeld(cx, "left") {
		x.Update(func(x float32) float32 { return x - 4 })
	}
	if core.KeyHeld(cx, "right") {
		x.Update(func(x float32) float32 { return x + 4 })
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

- `core.KeyCodeHeld(cx, "KeyW")` lit une position physique, quelle que soit la disposition ; `core.KeyCodeLabel` donne son libellé sur le clavier de l'utilisateur.
- `View.OnMouseDown` et `OnMouseUp` rapportent chaque bouton de souris sur ordinateur et le web ; `core.MouseButtonHeld` les interroge.

## Verrouillage du pointeur

Pour une caméra de jeu, appelez `ref.LockPointer()` depuis un appui. Le pointeur se cache et reste en place, et `OnPointerDelta(dx, dy)` rapporte les mouvements. Appelez la fonction renvoyée pour le libérer ; Échap le libère aussi, en appelant `OnPointerUnlock`. `cx.Env().CanLockPointer()` dit s'il est pris en charge.
