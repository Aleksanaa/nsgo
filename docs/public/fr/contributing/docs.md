---
title: Documentation et site web
description: Écrire une page de cette documentation, la traduire, lancer le site web et tenir à jour la skill des agents.
group: Contribuer
order: 113
---

## Une page

Cette documentation est le Markdown de `docs/public/`, lisible tel quel sur GitHub. Le dossier de chaque langue reflète `en/` chemin pour chemin ; une page absente dans une langue affiche l'anglaise avec un avis. Chaque page commence par un front matter :

```yaml
---
title: Testing
description: Test an app the way a user uses it, headless or in a native window.
group: Toolchain
order: 56
---
```

- `group` est le groupe de la page dans la barre latérale, dans la langue de la page, et `order` la place. Les groupes suivent le parcours du lecteur : tutoriels, concepts clés, composants, chaîne d'outils, fonctionnalités plateforme, compilation et publication, puis écrire des composants et contribuer. Une page sans groupe, comme l'introduction, vient avant.
- La mise en page affiche le titre et la description, donc le corps commence à `##`.

Liez les pages par des liens `.md` relatifs (`[Tests](testing.md#lancer-sur-une-plateforme)`) ; le site les transforme en ses URL. Chaque page répond à une question ; le fonctionnement interne de NSGo reste dans `docs/architecture/`.

## Écrire une page

Les lecteurs parcourent pour trouver leur tâche du moment, donc une page commence par ce dont la plupart ont besoin et laisse le reste pour plus tard :

1. **Le cas courant d'abord.** Ouvrez avec la commande ou le code le plus court qui fonctionne, en une ou deux phrases de contexte ; ce qui est expérimental ou obligatoire le dit ici.
2. **Une tâche par section.** Nommez chaque `##` d'après ce que veut faire le lecteur (« Aperçu et téléversement »), avec une phrase sur ce qu'elle fait, son code, puis de courtes puces.
3. **Tableaux et listes plutôt que prose** pour les options, plateformes, limites et ce qui fonctionne où. Un paragraphe contient une idée, en quelques phrases.
4. **Court et simple.** Des phrases courtes en mots de tous les jours ; coupez ce qui ne manquerait pas au lecteur. Comment l'outil décide, les délais et les cas limites rares restent dans `docs/architecture/`, les commentaires du code et la skill.

Divisez une page qui couvre deux choses que le lecteur cherche séparément, comme les mini-programmes et les mini-jeux. Gardez les titres vers lesquels pointent d'autres pages, la skill ou les README.

## Le site web

Le code source de nsgo.dev se trouve dans [nsgo-website](https://github.com/nsgo-dev/nsgo-website), dont la construction lit `docs/public/`, `benchmark/results/`, `examples/gallery` et `examples/previews` dans ce dépôt. Fusionner un changement ici ne le publie pas : un mainteneur lance le [Website workflow](https://github.com/nsgo-dev/nsgo-website/actions/workflows/website.yml) à la main. Pour lancer le site vous-même, avec [Bun](https://bun.com) 1.4 ou plus récent :

```sh
git clone https://github.com/nsgo-dev/nsgo-website
cd nsgo-website/source
bun install
bun run dev    # at http://localhost:4321/
bun run build  # type-check and build, as the deployment does
```

Donnez à `NSGO_WEBSITE_REPOS` un dossier qui contient votre copie sous `<folder>/nsgo-dev/nsgo` pour voir vos propres changements au lieu de `main`. Le [README](https://github.com/nsgo-dev/nsgo-website#readme) du site explique comment il est construit et publié.

## Pour les agents

Le site publie aussi les pages anglaises pour les modèles de langage : `/llms.txt` les liste, `/llms-full.txt` les contient toutes et `/docs/<page>.md` en contient une, avec des liens absolus et sans les marques des blocs de code ([`llms.ts`](https://github.com/nsgo-dev/nsgo-website/blob/main/source/src/lib/llms.ts)). Elles suivent les pages sans étape propre.

`skills/nsgo/` est la skill qu'installent les agents avec `bunx skills add nsgo-dev/nsgo` : `SKILL.md` avec les règles que suit une application, et `references/` lues quand une tâche en a besoin. Modifiez-la dans le même changement que la documentation quand ce qu'écrit une application, les commandes de l'outil, les tests ou l'empaquetage changent ; limitez-la à ce qu'un agent doit suivre et liez la documentation pour le reste. `go tool nsgo test -run TestSkills .` vérifie son front matter, ses liens et chaque nom de NSGo qu'elle mentionne.
