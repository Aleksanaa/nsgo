---
title: Bibliothèques
description: Ajouter et retirer des bibliothèques Go avec nsgo add et nsgo remove, utiliser des registres personnalisés et livrer le code natif des bibliothèques.
group: Chaîne d’outils
order: 22
---

## Ajouter des bibliothèques

Ajoutez une bibliothèque, c'est-à-dire un module Go, avec `nsgo add`, un `go get` qui montre d'abord son plan :

```sh
nsgo add github.com/acme/chart           # sa version publiée la plus récente, sauf si go.mod l'a déjà
nsgo add github.com/acme/chart@v1.3.0    # cette version, même inférieure à celle de go.mod
nsgo add -dry-run github.com/acme/chart  # affiche le plan et n'écrit rien
```

```text
github.com/acme/chart
  module     github.com/acme/chart v1.3.0, published 2026-11-20
  owner      github.com/acme, the first module from it in go.mod
  next       import "github.com/acme/chart"

example.com/hello
  go.mod     + require github.com/acme/chart v1.3.0 // indirect
             + require example.com/units v1.0.0 // indirect
             ~ require github.com/nsgo-dev/nsgo v0.4.0 => v0.4.2, a release
  go.sum     + 6 lines
  tools      go tool nsgo then runs v0.4.2, and so does an installed nsgo here
Apply these changes? [y/N]
```

Pour chaque module, le plan indique sa version et sa date de publication, ainsi que son propriétaire : l'hôte et, sur un hébergeur de code comme github.com, le compte, signalé quand `go.mod` n'a encore aucun module de lui. Les avis de retrait (retract) et d'obsolescence, une version sans tag de publication, un `replace` du module et la ligne d'import de son paquet racine suivent le cas échéant. Viennent ensuite les lignes de `go.mod` qui changent, `go` et `toolchain` compris, les commandes `go tool` qui exécuteraient une autre version, les modules récupérés depuis leurs propres hôtes et ceux dont `go.sum` accepte les sommes sans vérification par la base de données de sommes de contrôle. `go get` marque `// indirect` un module qu'aucun paquet n'importe encore, et `go mod tidy` retire la marque dès qu'un paquet l'importe.

Dans un terminal, `add` demande avant d'écrire, et `-y` applique le plan sans demander ; sans terminal et sans `-y`, il n'écrit rien et se termine avec le statut 1. Une interruption, comme Ctrl+C, laisse `go.mod` et `go.sum` tels qu'ils étaient et se termine avec le statut 130. Un module que `go.mod` requiert déjà est laissé tel quel et sa version affichée, sauf si une version est saisie.

La planification n'exécute rien d'autre que la commande go, sur des copies de `go.mod` et `go.sum` :

- avec la chaîne d'outils que le module utilise déjà et `GOTOOLCHAIN=local`, si bien qu'aucune autre chaîne d'outils n'est téléchargée ni exécutée ;
- par les proxys de modules que `GOPROXY` liste avant son premier `direct`, qui devient `off`, si bien que seuls les modules marqués par `GOPRIVATE` ou `GONOPROXY` sont récupérés depuis leurs propres hôtes, `GONOSUMDB` et `GOAUTH` restant tels quels ;
- avec `GOWORK=off`, si bien que dans un espace de travail il planifie `go.mod` pour le module seul, comme l'écrit `GOWORK=off go get`, et le signale.

Avec ou sans `-y`, `add` refuse :

- de déplacer l'exigence de NSGo vers une pseudo-version ou une préversion, comme le ferait une bibliothèque qui requiert un commit de NSGo ; `go get github.com/nsgo-dev/nsgo@<version>` l'y déplace d'abord délibérément ;
- un module qui demande un Go plus récent que la chaîne d'outils du module ; `go get go@<version>` relève d'abord celle du module ;
- d'abaisser un module par une requête comme `@latest` ; saisir la version l'abaisse, et le plan parle de rétrogradation.

Il n'écrit `go.mod` et `go.sum` que si aucun des deux n'a changé depuis la planification, chacun par un fichier temporaire renommé par-dessus, et les rétablit tous deux en cas d'erreur ou d'interruption. Dans un module doté d'un répertoire `vendor`, le plan indique `go mod vendor` comme étape suivante.

`add` est apparu après NSGo 0.3.4. Dans un module qui fixe la 0.3.4 ou une version antérieure, un `nsgo` installé n'exécute pas pour lui le `nsgo` du module mais affiche le `go get github.com/nsgo-dev/nsgo@<version>` qui apporte `add` ; là, `go tool nsgo add` exécute le `nsgo` fixé, qui ne connaît pas `add`.

## Bibliothèques issues de paquets Go

Les applications qui importent `base/terminal` embarquent également `libghostty-vt` : les paquets Windows et Linux placent la bibliothèque à côté de l'exécutable ; les paquets macOS et iOS la signent dans leurs frameworks. [Intégration](embedding.md) explique le XCFramework compagnon pour les hôtes iOS.

Une dépendance peut déclarer des bibliothèques partagées de bureau précompilées dans `nsgo-natives.yaml`, et depuis sa version 2 des frameworks pour iOS et tvOS. NSGo vérifie leur SHA-256, les copie dans l'application avant la signature et les inclut dans les installateurs ; l'auteur de l'application n'exécute aucune étape supplémentaire. Depuis la version 2, elle peut aussi nommer des paquets Linux, dont le `.deb` et le paquet Arch dépendent alors ou qu'ils recommandent, après `linux.depends` et `linux.recommends` de l'application elle-même. [Bibliothèques natives](native-libraries.md) décrit le format destiné à l'auteur du paquet et les chemins de chargement.
