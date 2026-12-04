---
title: Clavier et pointeur
description: Raccourcis clavier et leur enregistrement, lecture des touches, boutons de souris et verrouillage du pointeur.
group: Fonctionnalités plateforme
order: 66
---

## Raccourcis

Un rôle d’édition dans le menu de l’application prend l’éditeur ayant le focus avant son `OnSelect` de repli. Sur macOS, Annuler et Rétablir suivent l’historique de cet éditeur, et Couper suit sa sélection, y compris lorsque l’application est inactive ; sans éditeur, le repli reste activé.

Sur iOS, donnez à `cx.OnKeyWith` une fonction `core.KeyOptions.Title` pour proposer le raccourci dans le menu clavier du système tant que la liaison peut se déclencher. `Group` nomme son menu sur iPadOS 26 et versions ultérieures. Les fonctions peuvent lire le catalogue de l’application, de sorte que les titres des raccourcis suivent la langue. Utilisez `app.KeyCommands()` dans les tests pour inspecter la liste actuelle.

```go
cx.OnKey("mod+k", func() { palette.Set(true) })
```

Un enregistreur de raccourcis permet à l’utilisateur de choisir une telle touche. L’`OnKeyDown` d’une vue `Focusable` reçoit chaque touche qui s’enfonce pendant qu’elle a le focus, avant les liaisons de l’application, avec les modificateurs maintenus, y compris un modificateur pressé seul ; renvoyer `true` soustrait la touche aux liaisons, de sorte qu’enregistrer Commande+S n’enregistre pas le document. `KeyEvent.Shortcut` écrit la pression comme la prennent `OnKey` et `RegisterHotKey`, chaque modificateur par son nom ("ctrl+shift+k", "alt+space", "shift+meta+k" pour Commande+Maj+K), et "" pour un modificateur seul. Son `OnKeyUp` reçoit la remontée de chacune de ces touches, même après que `OnKeyDown` l’a consommée ou que le focus s’est déplacé, avec les modificateurs encore maintenus. Les deux fonctionnent sur macOS, Windows, Linux, le web, où le navigateur conserve les raccourcis qu’il ne cède à aucune page, Apple TV et dans `nsgotest` ; Android livre les événements du clavier physique aux vues ayant le focus de manière asynchrone, de sorte que la valeur de retour de leur `OnKeyDown` ne peut pas consommer la touche. L’iPhone et l’iPad prennent en charge l’interrogation des touches physiques. Un raccourci que l’application a enregistré globalement prend sa touche avant la vue : un enregistreur le désenregistre donc pendant qu’il enregistre.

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

Un jeu ou un canevas interroge plutôt les touches. `core.KeysDown(cx)` liste les touches maintenues sur la fenêtre et `core.KeyHeld(cx, "left")` indique si l’une l’est : des lectures suivies, que lit aussi une boucle `RequestAnimationFrame`. La première lecture fait signaler par la plateforme chaque touche à partir de ce moment, de sorte qu’une touche déjà maintenue reste inconnue jusqu’à ce qu’elle soit pressée de nouveau ; les touches saisies dans un champ ou une vue web, ou pendant qu’une méthode de saisie compose, ne sont jamais maintenues, et une touche encore maintenue lorsque la fenêtre perd le focus remonte à ce moment-là. Elles fonctionnent là où fonctionne `OnKeyUp`, ainsi que sur iPhone et iPad avec un clavier physique.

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

Pour une commande liée à une position physique, lisez `KeyEvent.Code`, `core.KeyCodesDown(cx)` ou `core.KeyCodeHeld(cx, "KeyW")`. Le code utilise les noms de `KeyboardEvent.code` : sur AZERTY, la position W du QWERTY a `Code: "KeyW"` et `Key: "z"`. `core.KeyCodeLabel(cx, "KeyW")` donne le libellé d’affichage de la disposition active, pour une invite. Sur iOS, Android, HarmonyOS et les navigateurs sans table de disposition, il utilise le dernier nom de touche signalé à cette position et renvoie une chaîne vide tant qu’aucune touche n’a été vue. HarmonyOS nomme à la fois la position et la touche d’après le `KeyCode` d’InputKit, car ArkUI ne signale aucun code de balayage, de sorte que là, le nom de la touche ne suit pas encore une disposition autre que QWERTY.

Pour les boutons de la souris, `View.OnMouseDown` et `View.OnMouseUp` livrent un `core.MouseButtonEvent` pour chaque bouton (`core.MouseButtonLeft`, `core.MouseButtonRight`, `core.MouseButtonMiddle`, `core.MouseButtonBack`, `core.MouseButtonForward`) sur macOS, Windows, Linux, le web et `nsgotest`, sans faire de la vue un arrêt de focus clavier. `core.MouseButtonsDown(cx)` et `core.MouseButtonHeld(cx, core.MouseButtonRight)` sont des lectures suivies des boutons maintenus sur la fenêtre, qui s’effacent automatiquement lorsque la fenêtre perd le focus.

## Verrouillage du pointeur

Dans une caméra de jeu ou un glissement qui doit continuer au bord de l’écran, appelez `ref.LockPointer()` depuis un appui sur la vue qui détient la ref. Le pointeur reste en place et est masqué pendant que la vue reçoit un mouvement relatif dans `OnPointerDelta(dx, dy)`. Les valeurs positives vont vers la droite et vers le bas.

Appelez la fonction renvoyée pour libérer le verrou. Échap, la perte du focus par une fenêtre, ou le masquage ou la suppression de la vue le libèrent aussi. Vérifiez `cx.Env().CanLockPointer()` pour savoir si la surface le prend en charge. Le web exige un geste de l’utilisateur, comme un appui. Linux sur Wayland exige un compositeur qui prend en charge les contraintes de pointeur et le mouvement relatif.
