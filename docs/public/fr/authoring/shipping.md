---
title: Mots, tests et publication
description: Traduire ce que dit un composant, le tester comme un utilisateur et le proposer à d'autres applications.
group: Écrire des composants
order: 104
---

## Mots

Un composant dit ses mots, comme les étiquettes pour lecteurs d'écran, via les catalogues de son package, jamais avec des chaînes littérales :

```yaml
# locales/en.yaml
clear:
  message: Clear
  description: What screen readers say of the button that empties a chip input.
```

```go
// Package locales says the chips' words in the language the app shows.
package locales

//go:generate go tool nsgo i18n
```

`go generate ./locales` écrit une fonction par message : `locales.Clear(cx)` le dit dans la langue de l'application. Commitez `catalog_gen.go`, pour que les applications se compilent avec Go seul, et ajoutez un fichier par langue traduite. Les applications peuvent fournir d'autres langues ([Les mots de NSGo](../localization.md#les-mots-de-nsgo)).

## Tests

Montez le composant dans une petite racine et utilisez-le par rôle et texte :

```go
func TestMain(m *testing.M) { nsgotest.Main(m) }

func TestToggle(t *testing.T) {
	app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
		on := core.NewSignal(cx, false)
		return chips.Toggle{On: on.Get, OnChange: on.Set, Label: "Bold"}
	})
	app.Press("role:switch Bold")
	if !app.Find("role:switch Bold").Props.Checked {
		t.Fatal("the toggle did not turn on")
	}
}
```

`nsgo test` depuis la racine de la bibliothèque teste chaque package ; `-target macos` fait de même dans une fenêtre. Testez les deux apparences et `-lang en-XA` pour repérer couleurs et mots codés en dur.

## Publication

Une bibliothèque est un module Go ; les applications l'ajoutent avec `nsgo add <module>`. Gardez les formes sans style et stylées dans des packages séparés, pour que les applications à l'apparence propre n'importent aucun style.

Pour la lister dans l'index de NSGo, afin que `nsgo add <name>` la trouve, ouvrez une pull request qui l'ajoute à [`cmd/nsgo/registry.yaml`](https://github.com/nsgo-dev/nsgo/blob/main/cmd/nsgo/registry.yaml). Il lui faut une version étiquetée, un chemin de module sans redirection, des dépendances qui gardent les applications sur un NSGo publié, et une licence SPDX. Un workflow hebdomadaire vérifie chaque entrée. Les équipes peuvent tenir leur propre [registre](../libraries.md#registres-personnalisés).

### Manifeste du module

Un `nsgo-module.yaml` facultatif à côté de `go.mod` dit à `nsgo add` et `nsgo check` ce que les applications doivent savoir :

```yaml
version: 1
import: [player]
targets: [macos, windows_x64, linux_x64, ios, ios_simulator]
notes: |
  FFmpeg's libraries are LGPL 2.1: offer their source beside your downloads,
  credit FFmpeg and allow replacing them.
components:
  chat: ui/chat
  file-picker: ui/filepicker
```

- `import` : les packages qu'importent les applications ; `nsgo add` affiche leurs lignes d'import.
- `targets` : où la bibliothèque fonctionne ; `nsgo check` avertit pour les autres cibles.
- `notes` : texte brut qu'affiche `nsgo add`, comme les obligations de licence.
- `components` : les packages que les applications peuvent [copier](../copying-components.md).

### Composants copiables

`nsgo check` soumet chaque composant déclaré aux règles avec lesquelles copie `nsgo add` :

- **Fichiers** : Go à la racine et dans `locales/`, catalogues, images, polices, sons, licences et un README. Pas d'assembleur, de C, de WebAssembly ni de modules imbriqués.
- **Limites** : 256 fichiers, 1 Mio chacun, 4 Mio au total, texte UTF-8.
- **Go** : pas de cgo, pas d'imports `internal` qu'une copie ne pourrait atteindre, et aucun `//go:generate` sauf `go tool nsgo i18n` dans `locales/`.
- **Signalés**, que `nsgo add -y` refuse : caractères de contrôle invisibles, identifiants non ASCII et imports de `unsafe`, `syscall`, `purego`, `os/exec` ou `plugin`.
