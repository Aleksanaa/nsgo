---
title: Référence des composants
description: Les composants les plus utilisés, leurs variantes, états et accessibilité.
group: Composants
order: 40
---

Voici les composants de `ui` : stylés, thématisés et accessibles. Chaque page commence par l'exemple le plus court. La [galerie](https://nsgo.dev/gallery/) montre chaque composant dans le navigateur.

## Tailles et formes tactiles

Les composants ont la même taille et la même forme sur chaque appareil. `ui.SetAdapt` à la racine donne aux appareils tactiles des contrôles plus grands et des feuilles :

```go
func Root(cx *core.Scope) core.Node {
	ui.SetAdapt(cx, ui.AdaptAuto)
	// ...
}
```

- `ui.AdaptNone`, la valeur par défaut, garde partout la forme de bureau ; `ui.AdaptAuto` prend la forme tactile sur les téléphones et les tablettes, dans un navigateur aussi ; `ui.AdaptTouch` la prend sur chaque appareil.
- La forme tactile donne aux boutons 40, 44 et 48 points de haut, aux champs la hauteur d'un bouton par défaut et aux lignes de formulaire au moins 48 points, et ouvre les dialogues, menus et sélecteurs dans des feuilles depuis le bas.
- Un `SetAdapt` plus profond vaut pour son propre sous-arbre.

## Actions

- [Button](ui/button.md) : boutons, boutons icônes et liens.

## Texte et saisie

- [Text](ui/text.md) : paragraphes, segments et liens.
- [Input](ui/input.md) : champs de texte.
- [Checkbox](ui/checkbox.md), [Switch](ui/switch.md), [Select](ui/select.md) et [Slider](ui/slider.md).

## Collections

- [List](ui/list.md) : n'importe quel nombre de lignes, avec sélection.
- [Scroll](ui/scroll.md) : vues défilantes avec pagination, accrochage, zoom et actualisation.

## Navigation

- [Tabs](ui/tabs.md) : listes d'onglets, contrôles segmentés et barre d'onglets du système.

## Superpositions

- [Dialog](ui/dialog.md) : modales, feuilles et alertes.
- [Menu](ui/menu.md) : menus et menus contextuels.

## Toasts

`ui.Toaster` affiche de courts messages qui partent d'eux-mêmes. `Limit` les met en file, `ToastContent.Action` ajoute un bouton, et `Toasts.Style` les restyle tous.

## Plus dans la galerie

Tableaux, graphiques, éditeur de code, texte enrichi, terminal, dock, palette de commandes, et sélecteurs de couleur, de date et d'emoji.

Certains grands composants peuvent être copiés dans votre application pour les modifier : chat, éditeur de code, graphe de commits, vue de diff, sélecteur de fichiers, diagramme de flux, éditeur enrichi et terminal. Voir [Copier des composants](copying-components.md).
