---
title: Localisation
description: Traduire les messages d'une application et suivre la langue qu'elle affiche.
group: Concepts clés
order: 33
---

## Messages

Placez un fichier YAML par langue dans `locales/` à côté de `nsgo.yaml`, en ICU MessageFormat :

```yaml
greeting: Hello, {name}!
appName:
  message: Hello
  description: The app's name, for translators.
```

`dev`, `build` et `test` transforment chaque message en fonction Go, comme `locales.Greeting(cx, "Ada")`, qui suit la langue de l'application quand elle change. `nsgo i18n` ne fait que cette étape.

- Les messages formatent pluriels, nombres et dates : `{d, date, medium}`.
- Une `description` aide les traducteurs.
- `appName` nomme l'application dans chaque langue ; une clé comme `NSCameraUsageDescription` traduit ce texte d'autorisation ([autorisations](permissions.md#descriptions-dusage)).

## La langue

`cx.SetLocale("de")` choisit une langue, et les langues de droite à gauche inversent la mise en page. `cx.SetLocale("")` suit de nouveau le système.

Pour trouver du texte non traduit ou tronqué, lancez une pseudo-locale :

```sh
nsgo dev -lang en-XA
```

Toute compilation accepte aussi `--nsgo-lang=en-XA`.

## Semaines, heures et mesures

`i18n.Regional(cx)` donne le premier jour de la semaine de l'utilisateur, l'horloge 12 ou 24 heures, et les unités. Les sélecteurs de date et champs d'heure le suivent. `i18n.RegionalOf(lang)` donne les valeurs par défaut d'une langue, avec les noms des mois et des jours pour construire des calendriers.

## Les mots de NSGo

Les composants de NSGo sont déjà traduits. Pour une autre langue, ajoutez une clé nommant le package, comme `github.com/nsgo-dev/nsgo/base/locales`, avec ses messages dans votre fichier. `nsgo` avertit quand une dépendance manque l'une de vos langues ; `i18n: { coverage: off }` dans `nsgo.yaml` désactive cela.
