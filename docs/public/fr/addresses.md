---
title: Adresses de l'application
description: Lire et mettre à jour l'adresse d'une application web via l'historique du navigateur.
group: Concepts clés
order: 34
---

## Lire et fixer l'adresse

`cx.AppURL()` lit l'adresse de l'application, comme `/films/42`. Sur le web, c'est l'URL de la page, donc un rechargement ou un lien partagé peut ouvrir la même vue. L'application décide quelle vue montre une adresse.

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

- `SetAppURL` remplace l'entrée courante du navigateur ; `HistoryPush` en ajoute une.
- `cx.OnAppURLChange` entend précédent, suivant et les modifications de l'adresse.
- Le bouton retour du navigateur ferme toujours les modales et dépile les piles.

Sur les autres plateformes, `AppURL` garde le dernier lien avec lequel l'application a été ouverte.

## Servir les liens profonds

Pour des chemins comme `/films/42`, indiquez où l'application est déployée, et faites répondre le serveur aux routes de l'application avec `index.html` :

```yaml
web:
  base: /        # /my-app/ when deployed below that directory
```
