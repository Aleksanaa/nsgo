---
title: Mini-jeux
description: Exécuter des jeux Go en mini-jeux WeChat et Douyin.
group: Compilation et publication
order: 90
---

Expérimental. Un mini-jeu n'a pas de pages : Go peint toute l'application sur un canevas, ce qui convient aux jeux en temps réel. Aucun outil de plateforme n'en a encore exécuté.

## Lancer

```sh
nsgo dev -target minigame_wechat
```

Utilisez `minigame_douyin` pour Douyin, ou `minigame` pour compiler les deux. Cela ouvre le jeu dans l'outil de développement de la plateforme. Téléversez-le comme [un mini-programme](mini-programs.md#aperçu-et-téléversement).

## Configurer

```yaml
minigame:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  orientation: landscape      # ou portrait, la valeur par défaut
  subpackages:                # ressources hors du paquet principal de 4 Mo
    - name: level1
      resources: [sprites/level1, audio/level1.mp3]
```

Un mini-jeu a son propre AppID, pas celui de son mini-programme. L'outil de WeChat n'ouvre pas de jeu sans AppID ; en attendant, un AppID de test du [bac à sable](https://developers.weixin.qq.com/sandbox) convient.

## Ce qui fonctionne

- Touchers, appuis longs et défilement avec inertie et rebond
- Canevas, images, champs de texte avec le clavier de la plateforme, son, polices, haptique, presse-papiers et liens
- `net/http`, `fetch` et `WebSocket`

Pas encore : les transitions, qui basculent instantanément ; masques et filtres ; le bouton retour ; les changements de thème ; `core.Download` ; et `Scope.Secrets` sur Douyin.

## Éviter la capsule

Les boutons menu et fermer de l'hôte couvrent le coin supérieur droit et reçoivent ses touchers. Gardez vos boutons hors de `miniprogram.MenuButton(cx)`, leur cadre.

## Taille

Le paquet principal admet au plus 4 Mo, et le jeu entier 30 Mo sur WeChat ou 20 Mo sur Douyin. `build` dit ce qui est trop gros.

Déplacez les grosses ressources dans `subpackages`, par fichier, dossier ou motif sous `resources/`. Un sous-paquet se charge la première fois que le jeu lit l'un de ses fichiers, ou avant le début avec `preload: true`.

## Shaders

Un jeu qui compile des shaders ou utilise `gpu` dessine avec WebGL 2. Les autres dessinent en 2D et pèsent environ 0,5 Mo de moins. Fixez `webgl: false` ou `true` pour choisir vous-même.

- WeChat sur iOS n'a WebGL 2 qu'en mode haute performance : activez-le pour le jeu dans la console MP, fixez `ios_high_performance: true` et testez sur un iPhone.
- Là où WebGL 2 échoue, les shaders ne dessinent rien et `Env.SupportsGPU()` vaut false.

## Réseau

`net/http`, `fetch` et `WebSocket` fonctionnent sans changement. Ajoutez vos domaines `https` et `wss` à la liste autorisée du jeu dans la console MP. WeChat n'envoie pas `PATCH` et garde au plus 5 sockets ouverts.

## Classement entre amis

Fixez `minigame.friend_ranking: true`. Enregistrez le score de chaque joueur avec `SetCloudStorage` et dessinez ceux de ses amis dans une image avec `ShowRanking` :

```go
miniprogram.SetCloudStorage(cx, map[string]string{"best": fmt.Sprintf(`{"wxgame":{"score":%d,"update_time":%d}}`, best, time.Now().Unix())}, nil)
miniprogram.ShowRanking(cx, miniprogram.Ranking{Key: "best", Width: 300, Height: 400})
core.Image{Source: miniprogram.RankingImage, Style: core.Style{Width: core.Pt(300), Height: core.Pt(400)}}
```

Il est désactivé par défaut, car il empêche le jeu de lire ses propres canevas. Douyin utilise `ttgame` au lieu de `wxgame`. Les autres API hôte, comme les publicités et les paiements, sont dans [Mini-programmes](mini-programs.md#api-hôte-des-mini-programmes-et-mini-jeux).
