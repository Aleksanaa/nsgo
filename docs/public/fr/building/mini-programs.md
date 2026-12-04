---
title: Mini-programmes et mini-jeux
description: Compiler des apps Go en mini-programmes et mini-jeux WeChat, QQ, Alipay et Douyin, les prévisualiser, les téléverser et utiliser les API de leurs hôtes.
group: Compilation et publication
order: 39
---

```sh
go tool nsgo build -target miniprogram_wechat -run
go tool nsgo dev -target miniprogram_alipay
```

Chaque cible écrit un projet pour l'outil de développement de sa plateforme, également dans `dist/releases/miniprogram/<platform>`, que `-run` et `dev` ouvrent ; `dev` recompile à chaque sauvegarde et l'outil recharge :

| Cible | Plateforme | Outil |
| --- | --- | --- |
| `miniprogram_wechat` | WeChat | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), avec son port de service activé (Paramètres, Sécurité) |
| `miniprogram_qq` | QQ | [Outil de développement QQ](https://q.qq.com/wiki/tools/devtool/), sous macOS |
| `miniprogram_alipay` | Alipay | [Mini Program Studio d'Alipay](https://opendocs.alipay.com/mini/ide/download), sous macOS |
| `miniprogram_douyin` | Douyin et autres applications ByteDance | [Outil de développement Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), sous macOS |

`miniprogram.appid` indique l'AppID du mini-programme sur chaque plateforme (`wechat`, `qq`, `alipay`, `douyin`) ; sans cela, WeChat DevTools l'aperçoit avec son AppID touriste et les autres outils en demandent un. Sous WeChat, `-run` et chaque recompilation `dev` ferment puis rouvrent automatiquement le projet via la CLI, afin que DevTools compile les fichiers frais. Cela a été vérifié avec DevTools 2.01.2510290. La barre de navigation de la plateforme affiche le titre de l'application ; avec `custom_navigation`, l'application remplit la page et sa zone sûre la maintient à l'écart du bouton de menu. L'application lit le système du téléphone avec `Env.Simulated` à `true`, comme sur le web avec `--nsgo-os` : les pages d'une pile affichent leur propre `Header`, puisqu'aucun en-tête système ne le remplace. QQ, Alipay et Douyin n'ont pas encore été testés dans leurs outils, et Alipay ne transmet pas encore le retour à l'application, les images clés ni la hauteur du clavier.

Les mini-programmes sont expérimentaux. Un mini-programme n'exécute que les applications Go, et les plateformes limitent le module compressé de l'application à 2 Mo : une application de quelques écrans avec `base` tient dans cette limite, comme `examples/gallery-miniprogram`, ce qui n'est pas encore le cas d'une application utilisant les contrôles `ui`, et `build` signale les dépassements. Les shaders n'y dessinent rien, et les vues web, vidéos, composants natifs ainsi que les fichiers de polices de l'application ne sont pas encore affichés.
