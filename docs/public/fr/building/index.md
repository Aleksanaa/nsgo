---
title: Compiler
description: Compiler les paquets de version d’une app pour chaque cible et trouver ce qu’il faut distribuer.
group: Compilation et publication
order: 30
---

```sh
go tool nsgo build
```

`build` écrit un paquet de version allégé (*stripped release package*) pour chaque cible répertoriée dans `nsgo.yaml`, dans `dist/<name>-<version>-<target>` : un `.app`, un `.ipa`, un `.apk`, les répertoires Windows et Linux, ou un site web. `-target` remplace la liste, et `all` désigne chaque cible qui ne nécessite que Go et Xcode ; ajoutez `android_x64` lorsqu'un NDK Android est installé, et `miniprogram`, ou `miniprogram_wechat`, `miniprogram_qq`, `miniprogram_alipay` ou `miniprogram_douyin` seul, pour les [mini-programmes](../extensions.md), `minigame`, ou `minigame_wechat` ou `minigame_douyin` seul, pour les [mini-jeux](../extensions.md), ainsi que `harmonyos` pour [HarmonyOS](../extensions.md), tous expérimentaux. `-run` lance le paquet compilé pour cette machine, ou l'installe sur l'iPhone, le simulateur ou l'appareil Android choisi par `-device`.

Tout ce qui est destiné à être distribué atterrit dans `dist/releases`, le seul répertoire à consulter :

| Dans `dist/releases` | Contenu |
| --- | --- |
| `*.dmg`, `*-setup.exe`, `*.deb`, `*.pkg.tar.gz`, `*.AppImage` | [Installateurs](installers.md) pour macOS, Windows et Linux |
| `*.AppImage.zsync` | Contrôles de mise à jour différentielle pour AppImageUpdate et les lanceurs compatibles |
| `*-ios.ipa`, `*-tvos.ipa`, `*.apk` | Les paquets iOS, tvOS et Android, pour les boutiques ou les appareils |
| `*.pkg`, `*.msix`, `*.aab`, `*.flatpak`, `*.tar.gz` et `flatpak/` | Les [paquets de boutique](stores.md) d'une compilation `store` |
| `install.sh`, `install.ps1` | Scripts installant l'application depuis les [publications GitHub](publishing.md#publier-sur-github) |
| `appcast-<target>.xml` | Les flux de [mise à jour](publishing.md#mises-à-jour) lus par les applications |
| `homebrew/<name>.rb`, `winget/` | [Cask Homebrew et manifestes winget](publishing.md#canaux) de distribution directe |
| `*-web.zip` | Le site, à décompresser et servir tel quel |
| `miniprogram/<platform>/` | Le projet de chaque mini-programme, à téléverser depuis son outil de développement |

Chaque fichier est nommé `<name>-<version>-<system>-<arch>`, tel que `hello-1.2.0-windows-x64-setup.exe`, afin que les utilisateurs trouvent celui de leur système sur une page de publication, et possède son `.sha256` à côté. Une compilation d'une autre version vide d'abord le répertoire ; des compilations de la même version, y compris sur d'autres machines, s'y ajoutent. Les paquets des simulateurs et de watchOS restent dans leurs répertoires `dist/<name>-<version>-<target>`.

Le site web inclut `.wasm.br` et `.wasm.gz` lorsqu'ils sont plus petits que le module d'origine. Activez les fichiers précompressés sur les hébergeurs qui les prennent en charge. Servez-les à l'URL `.wasm` d'origine avec `Content-Type: application/wasm`, le `Content-Encoding` correspondant et `Vary: Accept-Encoding`. Le module d'origine fonctionne sur n'importe quel hébergeur statique. [Publier sur le web](../web.md) couvre les titres sémantiques, les liens navigateur, les métadonnées par page et le chargement via CDN.

## Terminal

Exécutez l'application dans un terminal interactif avec `go tool nsgo dev -target tui`. `go tool nsgo test -target tui` y exécute ses tests via `nsgotest.Main`, à raison d'une application par processus de test. Le terminal contrôle la taille : une cellule représente 8 sur 16 points de mise en page. Choisissez explicitement les styles de votre application ; les composants conservent leurs formes et tailles ordinaires. `examples/tui` illustre les champs, boutons, raccourcis et le redimensionnement.

Compilez un exécutable console avec `go tool nsgo build -target tui_macos_arm64`, ou son équivalent `tui_macos_x64`, `tui_windows_arm64`, `tui_windows_x64`, `tui_linux_arm64` ou `tui_linux_x64`. Le groupe de compilation/vérification `tui` inclut les six, et `all` les inclut également. Chaque répertoire de paquet contient l'exécutable et les ressources ; il ne comporte pas d'installateur graphique. Les six compilent avec Go seul, à ceci près qu'une compilation de terminal pour macOS liant un paquet qui déclare des bibliothèques macOS les signe de façon ad hoc sur un Mac ; ailleurs, elle les livre telles que publiées et exige qu'une bibliothèque arm64 soit déjà signée.

Le moteur prend en charge le texte des cellules, les arrière-plans, les bordures pleines, le découpage, le défilement, le focus et l'édition de texte. Il utilise la police et les couleurs du terminal ; Contrôle sert de `mod`, y compris sur Mac. Ctrl+C copie dans un éditeur et quitte lorsqu'aucun raccourci ni éditeur ne l'intercepte. Le collage entre crochets (*bracketed paste*) insère le texte sans déclencher de raccourcis, et le presse-papiers est local au processus. Le canevas, les images, les médias, les composants natifs hébergés, les menus/alertes système, les animations, le zoom, la mise en forme bidirectionnelle, l'ellipse en début/milieu et un pont vers le presse-papiers système ne sont pas encore implémentés. `base/terminal` reste le contrôle de terminal intégré dans une application graphique.

Tant que `nsgo dev` contrôle le terminal, les diagnostics de l'outil et de l'application vont dans `.nsgo/tui.log`. À la sortie, l'écran, le curseur et les modes du terminal sont restaurés avant de rendre la main au shell. Les captures d'écran des tests terminal rastérisent les cellules avec une police portable fixe plutôt que de capturer l'émulateur ; utilisez des assertions textuelles pour les glyphes Unicode absents de cette police.

## Mentions de licences

`nsgo build` place `THIRD_PARTY_NOTICES.txt` dans les ressources du paquet autonome. Ce fichier inclut les textes de licence des modules Go utilisés par cette cible, du runtime Go et du runtime Java ou JavaScript embarqué par NSGo. Les compilations web nomment le fichier d'après son contenu, comme pour les autres ressources. Utilisez `core.ThirdPartyNotices()` pour afficher ce même texte dans un écran de crédits intégré à l'application. La fonction renvoie une chaîne vide en développement, dans les tests et dans les compilations de bibliothèques intégrées. Les [déclarations de bibliothèques natives](../native-libraries.md) ajoutent leurs textes de licence d'origine aux mêmes mentions.

Par défaut, une licence tierce inconnue ou manquante fait échouer la compilation et une licence copyleft détectée émet un avertissement. Les modules répertoriés dans l'espace de travail Go de l'application (`go.work`) sont traités comme du code de première partie aux côtés du module propre de l'application : tous les fichiers de licence qu'ils contiennent sont inclus et ils ne déclenchent pas de vérifications tierces. Réglez chaque règle sur `error` ou `warn`. La liste `allow` exempte des chemins de module exacts de ces deux règles et conserve tout texte de licence trouvé par la compilation.

```yaml
licenses:
  unknown: error
  copyleft: warn
  allow: [example.org/reviewed-module]
```

## Intégrer dans une autre application

`-embed` empaquette l'application pour une application iOS ou Android qui vous appartient : un XCFramework — composé de frameworks dynamiques avec `-dynamic` — ou un AAR dont `NSGoView` ou `NsgoView` l'affiche. Les programmes Go de bureau affichent des applications avec `nsgo.NewView`, et les pages web avec le fichier `nsgo.js` du site, dont l'hôte est celui de la page ou celui nommé par `web.host` dans `nsgo.yaml`. Les exemples `examples/embed-*` du dépôt illustrent chaque cas ; [Intégration](../embedding.md) couvre le côté hôte.
