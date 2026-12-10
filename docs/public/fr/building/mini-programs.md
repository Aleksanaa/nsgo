---
title: Mini-programmes
description: Exécuter des applications Go en mini-programmes WeChat, QQ, Alipay et Douyin, et les téléverser.
group: Compilation et publication
order: 89
---

Expérimental. Une application Go, pas une application TSX, tourne en mini-programme. Pour les jeux en temps réel, compilez un [mini-jeu](mini-games.md).

## Lancer

```sh
nsgo dev -target miniprogram_wechat
```

Cela ouvre l'application dans l'outil de développement de la plateforme et la recompile à l'enregistrement.

| Cible | Outil de développement |
| --- | --- |
| `miniprogram_wechat` | [WeChat DevTools](https://developers.weixin.qq.com/miniprogram/dev/devtools/download.html), avec le port de service activé (Réglages → Sécurité) |
| `miniprogram_qq` | [Outil de QQ](https://q.qq.com/wiki/tools/devtool/), macOS |
| `miniprogram_alipay` | [Mini Program Studio](https://opendocs.alipay.com/mini/ide/download), macOS |
| `miniprogram_douyin` | [Outil de Douyin](https://developer.open-douyin.com/docs/resource/zh-CN/mini-app/develop/developer-instrument/download/developer-instrument-update-and-download), macOS |

Indiquez l'AppID de chaque plateforme dans `nsgo.yaml`. Sans lui, WeChat prévisualise avec un AppID invité.

```yaml
miniprogram:
  appid: { wechat: wx0123456789abcdef, douyin: tt0123456789abcdef }
  subpackages:                # ressources gardées hors du paquet principal de 2 Mo
    - name: shared
      resources: [sprites/ui, fonts]
      preload: true
    - name: chapter1
      resources: [sprites/chapter1]
```

## Limites

- **2 Mo par paquet.** Le paquet principal et chaque sous-paquet doivent chacun tenir dans 2 Mo. Lorsqu'un module dépasse 2 Mo une fois compressé, `nsgo build` le découpe automatiquement après l'édition de liens en sous-paquets (`nsgo-app`, `nsgo-app-1`, … et d'éventuels blocs `nsgo-data-0`), sauf si `wasm.split: off` est défini dans `nsgo.yaml`. Utilisez `wasm.mode` (`shared` par défaut, `memregs` lorsqu'un hôte ne peut pas importer de globales WebAssembly mutables entre instances, ou `data` pour garder un seul `.wasm` avec des sous-paquets de données externalisés) et `core.Deferred` / `wasm.chunks` pour différer les écrans lourds dans des sous-paquets chargés à la demande (éventuellement regroupés avec `miniprogram.subpackages` via `subpackage:`). Déplacez les grosses ressources dans `miniprogram.subpackages` par fichier, dossier ou motif `path.Match` sous `resources/` : un sous-paquet se charge la première fois que l'application lit l'un de ses fichiers (`Scope.ReadAsset`, images, vidéos ou polices intégrées), ou avant le démarrage de l'application avec `preload: true`.
- **Indisponibles** : vues web, composants natifs personnalisés, shaders et `gpu`.
- **Canevas** : QQ, Alipay et Douyin envoient un canevas sous forme d'image à chaque changement, donc l'animation saccade. WeChat dessine les canevas animés en direct.
- **Testé seulement sur WeChat.** Sur Alipay, le retour arrière, les images clés et la hauteur du clavier ne fonctionnent pas encore.

## Bon à savoir

- La barre de navigation de la plateforme affiche le titre de l'application. `miniprogram.custom_navigation: true` laisse l'application occuper la page.
- Alipay et les anciennes versions de Douyin n'ont pas de source aléatoire sûre, donc `Env.HasSecureRandom()` y vaut false. Générez clés et jetons sur votre serveur.
- Pour `Speak` sur WeChat, activez le plugin WechatSI (`wx069ba97219f66d99`) dans la console MP et fixez `miniprogram.wechat_speech_plugin: "0.3.5"`.

## Aperçu et téléversement

WeChat et Douyin seulement, pour les mini-programmes et les [mini-jeux](mini-games.md). Compilez d'abord :

```sh
nsgo build -target miniprogram_wechat
nsgo publish miniprogram -target miniprogram_wechat -check           # can this machine upload?
nsgo publish miniprogram -target miniprogram_wechat -preview qr.png  # a preview QR code
nsgo publish miniprogram -target miniprogram_wechat -version 1.2.0 -desc "New screens"  # upload for review
```

Installez l'outil de la plateforme et connectez-vous une fois :

| Plateforme | Installer | Se connecter |
| --- | --- | --- |
| WeChat | `npm i -g miniprogram-ci` | Mettez dans `NSGO_MINIPROGRAM_UPLOAD_KEY` la clé de téléversement de code (console MP → Réglages de développement) |
| WeChat, sans clé | — | Connectez-vous à WeChat DevTools |
| Mini-programmes Douyin | `npm i -g tt-ide-cli` | `tma login` |
| Mini-jeux Douyin | `npm i -g tt-minigame-ide-cli` | `tmg login` |

L'AppID vient de `nsgo.yaml` ; `NSGO_MINIPROGRAM_APP_ID` le remplace. Si WeChat refuse l'IP de cette machine, l'erreur indique l'adresse à ajouter à la liste autorisée de la clé.

## API hôte des mini-programmes et mini-jeux

Le package `miniprogram` atteint ce qu'offrent WeChat et Douyin pour le partage, les publicités, les paiements, les messages d'abonnement, le classement entre amis et le bouton du club de jeu. Ailleurs, ses appels renvoient `miniprogram.ErrUnsupported`.

```go
miniprogram.OnShareRequest(cx, func() miniprogram.ShareCard {
	return miniprogram.ShareCard{Title: "Beat level " + level.Get(), Query: "level=" + level.Get()}
})

ad := miniprogram.NewRewardedAd(cx, "adunit-0123456789")
ad.OnClose(func(completed bool) {
	if completed {
		coins.Set(coins.Get() + 10)
	}
})
ad.Show(nil)
```

| API | Mini-jeu WeChat | Mini-programme WeChat | Mini-jeu Douyin | Mini-programme Douyin |
| --- | --- | --- | --- | --- |
| `LaunchOptions`, `OnShow`, `OnShareRequest`, `ShowShareMenu` | ✓ | ✓ | ✓ | ✓ |
| `Share` | ✓ | | ✓ | |
| `ShareTicketInfo` | ✓ | ✓ | | |
| `SetCloudStorage`, `ShowRanking` | ✓ | | ✓ | |
| `NewRewardedAd`, `NewInterstitialAd` | ✓ | ✓ | ✓ | |
| `NewBannerAd` | ✓ | | ✓ | |
| `RequestPayment`, `RequestSubscribeMessage` | ✓ | ✓ | ✓ | |
| `NewGameClubButton` | ✓ | | | |

- **Partage** : le menu de partage partage la carte que renvoie `OnShareRequest`, et la carte ouvre l'application avec sa `Query`, que lisent `LaunchOptions` et `OnShow`.
- **Paiements** : le serveur de l'application signe les champs de `RequestPayment`. Confirmez chaque commande sur le serveur avant de la livrer.
- **Classement entre amis** : voir les [mini-jeux](mini-games.md#classement-entre-amis).
- **Détecter la plateforme** : `miniprogram.Current()` dit si l'application tourne en mini-programme ou mini-jeu, et sur quelle plateforme. Utilisez-le pour cacher ce que la revue refuse, comme les liens hors de l'application.
