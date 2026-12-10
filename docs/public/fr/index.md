---
title: Introduction
description: Ce qu'est NSGo, où il tourne et par où commencer.
order: 1
---

NSGo est un framework d'interface native multiplateforme écrit en Go. Vous écrivez une application une seule fois, en Go, et chaque plateforme la dessine avec ses propres vues.

```go
func Root(cx *core.Scope) core.Node {
	count := core.NewSignal(cx, 0)
	return core.View{Style: core.Style{Padding: core.All(24), Gap: 12}, Children: []core.Node{
		core.Text{TestID: "presses", ContentFunc: func() string {
			n := count.Get()
			if n == 1 {
				return "Pressed 1 time"
			}
			return fmt.Sprintf("Pressed %d times", n)
		}},
		ui.Button{Text: "Press me", OnPress: func() { count.Update(func(n int) int { return n + 1 }) }},
	}}
}
```

Une application est un package main Go. Les composants renvoient des éléments, comme des vues, du texte et les contrôles de `ui`. L'état vit dans des signaux, et seul ce qui lit un signal se met à jour quand il change. La même application peut aussi s'écrire en TSX avec des classes Tailwind, grâce à [NSGo TSX](https://github.com/nsgo-dev/nsgo-tsx).

## Où il tourne

| Plateforme | Dessine avec |
| --- | --- |
| iOS et App Clips | UIKit et Core Text |
| tvOS | UIKit, piloté par le focus de la télécommande |
| watchOS | SwiftUI et Core Graphics |
| Android | Les vues Android |
| macOS | AppKit et Core Text |
| Windows | Direct2D et DirectWrite |
| Linux | GTK 4, Pango et Cairo |
| Web | Des éléments DOM, depuis WebAssembly |
| HarmonyOS, expérimental | ArkUI |
| [Mini-programmes](building/mini-programs.md), expérimental | Les vues de WeChat, QQ, Alipay et Douyin |
| [Mini-jeux](building/mini-games.md), expérimental | Un canevas sur lequel Go peint ses vues |

Chaque cible se compile sur un Mac avec Go ; celles d'Apple demandent aussi Xcode. L'outil `nsgo` crée, lance, teste et empaquette les applications. Pour les mini-programmes, `nsgo build` découpe automatiquement les gros modules WebAssembly en sous-paquets pour respecter la limite de 2 Mo du paquet principal.

Pour les jeux 2D et 3D, [NSGo Game](https://nsgo.dev/game/) développe des jeux multiplateformes en Go pour macOS, iOS, Windows, Linux, Android, le web, ainsi que les [mini-jeux](building/mini-games.md) WeChat et Douyin.

Un moteur Go possède l'application : son état, ses styles, sa mise en page et son texte. Chaque mise à jour produit un lot de changements, qu'un backend léger applique aux vues de la plateforme.

## Statut

Les prochaines étapes figurent dans la [feuille de route](https://github.com/nsgo-dev/nsgo/blob/main/docs/roadmap.md). NSGo porte en Go la conception de [Native Shell](https://github.com/longbridge/nsh).

## Par où commencer

Lisez dans cet ordre ; chaque étape ne demande que les précédentes.

1. **[Installation](getting-started.md)** : installer `nsgo`, créer une application et la lancer.
2. **[Une application de tâches](tutorials/todo.md)** : état, liste et test, en une dizaine de minutes. Ensuite [une application de notes](tutorials/notes.md) et [une liste chargée depuis le réseau](tutorials/repos.md).
3. **Concepts clés** : d'abord [composants et état](components.md), [mise en page](layout.md) et [styles](styles.md), puis le reste selon vos besoins.
4. **[Composants](ui.md)** : les contrôles de `ui`, avec démos en direct. `base` contient les mêmes contrôles sans apparence, pour les auteurs de composants.
5. **[Exécution et débogage](debugging.md)** et **[tests](testing.md)**.
6. **Fonctionnalités plateforme**, comme les [fichiers](files.md), le [réseau](networking.md) et les [notifications](notifications.md), quand votre application en a besoin.
7. **[Compilation et publication](building/index.md)** : paquets, signature, stores et web.

Écrire des composants pour les applications des autres se trouve dans [Écrire des composants](authoring/index.md), et travailler sur NSGo lui-même dans [Contribuer](contributing.md). La [démo en direct](https://nsgo.dev/gallery/) montre chaque composant dans votre navigateur.

Dans les exemples, `cx` est le `*core.Scope` que reçoit un composant, et un bloc est un fragment de composant sauf mention contraire de sa page.
