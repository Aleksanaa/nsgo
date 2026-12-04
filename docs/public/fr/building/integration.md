---
title: Intégration au système
description: Lancement à la connexion, ouverture de documents et de liens, réception de partages, aperçus QuickLook et App Clips.
group: Compilation et publication
order: 32
---

## Lancement à l'ouverture de session

`desktop.SetLaunchAtLogin(cx, on)` enregistre l'application auprès du mécanisme d'ouverture de session de la plateforme, et `desktop.LaunchAtLogin(cx, done)` le lit. Un MSIX compilé par l'outil actuel inclut automatiquement une tâche de démarrage désactivée ; son activation respecte l'interrupteur Applications au démarrage de l'utilisateur et la politique d'administrateur. Les installations Windows et Linux ordinaires conservent leur valeur Run et leur entrée XDG autostart. macOS utilise le service natif d'ouverture de session du paquet d'application.

Flatpak sollicite le portail Background, qui peut demander le consentement, sans accorder l'accès aux fichiers de configuration de l'hôte. Une lecture ultérieure attend la réponse native. Le portail ne dispose d'aucune requête de démarrage en lecture seule : les lectures Flatpak renvoient uniquement la dernière réponse confirmée dans cette exécution, `false` avant toute réponse, et ne peuvent pas détecter une modification hors de l'application ni retrouver le réglage lors de l'exécution suivante.

Un Snap empaqueté en externe déclare le nom du fichier de démarrage automatique sur son application :

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo écrit ce nom de fichier sous `$SNAP_USER_DATA/.config/autostart`, que snapd lance via l'enveloppe de l'application. `desktop.LaunchedAtLogin(cx)` distingue un lancement à la connexion avant la construction de l'application, y compris une activation `StartupTask` MSIX.

## Types de fichiers

`file_types` enregistre les documents ouverts par une application : depuis le Finder, le Dock et Ouvrir avec sous macOS, depuis Ouvrir avec de l'Explorateur via l'installateur Windows ou le MSIX sous Windows, via l'entrée desktop des paquets Debian, Arch, AppImage et Flatpak sous Linux, et via Ouvrir dans sous iOS :

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

L'installateur Windows ajoute l'application à Ouvrir avec sans remplacer le choix par défaut de l'utilisateur, et supprime ses enregistrements lors des mises à niveau et désinstallations. Linux nomme les types MIME des extensions courantes à partir d'une table fixe, et attribue à une extension inconnue du type propre de l'application `application/x-<type id>` avec une définition shared-mime-info. `mime` désigne à la place des types existants ; un type importé dont l'extension est absente de la table en a besoin. L'exécution d'une AppImage n'enregistre rien : un outil d'intégration au bureau installe son entrée et ses définitions.

L'application reçoit les fichiers via `desktop.OnOpenFiles`, y compris lors d'un lancement ultérieur sous Windows ou Linux pendant qu'elle tourne et lors d'ouvertures de documents par scène iOS. Les fichiers ayant lancé l'application attendent le premier gestionnaire :

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

Sous iOS, les documents ordinaires sont importés dans des fichiers temporaires appartenant à l'application avec leurs noms d'origine. Les lectures depuis les fournisseurs de fichiers sont coordonnées hors du fil d'interface, et leurs portées de sécurité se terminent avant l'exécution du gestionnaire. Déplacez un import dans `cx.DataDir()` pour le conserver ; les modifications affectent la copie. iOS utilise l'icône de document de l'application ; `icon` s'applique sous macOS. Les App Clips et les paquets tvOS n'enregistrent aucun type de document. Les ouvertures de fichiers restent distinctes d'`OnOpenLinks`.

`desktop.AddRecentFile(cx, path)` enregistre un document ouvert par l'utilisateur : dans le menu du Dock et Fichier › Ouvrir un élément récent sous macOS, dans la catégorie Récents de la liste de raccourcis (*Jump List*) sous Windows, et dans les fichiers récemment utilisés du bureau sous Linux. Un choix atteint le même gestionnaire. `desktop.ClearRecentFiles` oublie les enregistrements de l'application, tout en conservant l'historique des autres applications pour les fichiers partagés sous Linux ; Linux respecte également le réglage d'historique de GTK.

`desktop.SetDockMenu(cx, items)` définit des actions sur l'icône de l'application : le menu du Dock de macOS, les tâches de la Jump List sous Windows et la *quicklist* sur le dock Ubuntu, Plasma et Dash to Dock sous Linux là où les quicklists sont prises en charge. Linux nécessite une entrée desktop installée correspondant à l'`id` de l'application, et conserve les sous-menus, séparateurs, éléments cochés et désactivés. Le menu appartient à la portée qui l'a défini, et le dernier appelant parmi les fenêtres de l'application le remplace.

## Liens

`url_schemes` dote l'application de ses propres liens, tels que `myapp://settings`, qui l'ouvrent depuis un navigateur, une autre application, `open`, `start` ou `xdg-open`. Les applications macOS, iOS et Android les enregistrent, tout comme l'installateur Windows et le paquet MSIX ainsi que l'entrée desktop Linux transportée par les paquets Debian, Arch, AppImage et Flatpak. La désinstallation les supprime.

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

L'application les reçoit via `desktop.OnOpenLinks`, y compris pendant son exécution : sous Windows et Linux, un second lancement transmet son lien à l'application en cours d'exécution et se termine. Un lien ayant lancé l'application attend le premier gestionnaire. N'importe qui peut rédiger un tel lien, et sous Windows et Linux le gestionnaire reçoit toute URL avec laquelle l'application est démarrée ; vérifiez donc le schéma et demandez confirmation à l'utilisateur avant qu'un lien ne modifie quoi que ce soit :

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

Sous iOS et Android, `mobile.OnOpenLinks` reçoit les liens au lancement et pendant l'exécution de l'application. Ouvrez-en un avec `xcrun simctl openurl booted myapp://settings` sur le simulateur iOS ou `adb shell am start -a android.intent.action.VIEW -d myapp://settings` sous Android. `app.OpenLinks("myapp://settings")` en délivre un dans un test.

Pour les liens universels iOS, déclarez des hôtes HTTPS explicites avec `app_links: [links.example.com]`. Chaque hôte est un nom DNS sans schéma, chemin, port, adresse IP ni joker ; les noms sont mis en minuscules et les doublons sont rejetés. L'outil écrit `applinks:<host>` dans le droit Associated Domains de l'application complète, y compris pour la signature gérée par Xcode ; un profil IPA doit l'autoriser. Les App Clips conservent les déclarations `appclips:` distinctes issues de `app_clip.domains`.

Chaque hôte doit servir un fichier `apple-app-site-association` nommant l'application complète à l'adresse `https://<host>/.well-known/apple-app-site-association` ; les métadonnées du paquet seules ne peuvent pas autoriser un lien universel. Les [exigences d'association d'Apple](https://developer.apple.com/documentation/xcode/supporting-associated-domains) décrivent la configuration serveur. Les signatures ad hoc de simulateur omettent les droits développeur restreints, de sorte qu'un test de délégué n'établit pas l'association serveur.

Sous iOS, `mobile.OpenedURL(cx)` suit l'invocation d'App Clip, le lien universel ou l'URL de schéma personnalisé le plus récent, y compris la valeur initiale avant le montage de la racine. La livraison de schéma personnalisé continue d'atteindre `mobile.OnOpenLinks` ; la valeur d'invocation est à jour lorsque ce gestionnaire s'exécute. Les ouvertures de fichiers restent dans `OnOpenFiles` et ne remplacent pas l'URL d'invocation. La prise en charge des invocations Android/Web est suivie séparément dans #1475.

## Android App Links

`app_links` nomme des hôtes HTTPS explicites dont les liens ouvrent l'application Android complète :

```yaml
app_links: [example.com, shop.example.com]
```

L'APK et l'App Bundle déclarent un filtre `ACTION_VIEW` navigable avec `autoVerify` pour chaque hôte. Utilisez des hôtes DNS sans schéma, chemin, port, joker ni adresse IP. Servez `https://<host>/.well-known/assetlinks.json` avec l'identifiant de paquet de l'application et l'empreinte de son certificat de signature ; Android vérifie cette association avant d'acheminer les liens vers l'application. L'outil ne publie pas de fichiers d'association ; le [guide de vérification Android](https://developer.android.com/training/app-links/verify-applinks) décrit leur mise en place. Un hôte Android intégré déclare ses propres filtres d'intention et transmet les liens acceptés à sa `NsgoView`.

`mobile.OpenedURL(cx)` lit l'invocation acceptée avant le premier rendu de la racine et se met à jour lorsqu'un autre lien ouvre l'application en cours d'exécution. `mobile.OnOpenLinks` continue de recevoir chaque lien accepté. Une application web occupant toute la page lit l'adresse courante de sa page via `mobile.OpenedURL`, y compris les changements d'historique du navigateur et de fragment ; une application montée dans une autre page ne lit aucune adresse de la page englobante. Utilisez [`cx.AppURL`](../addresses.md) lorsque l'application modifie également son adresse.

## Partages entrants sous Android

Choisissez les types MIME que l'application accepte depuis la feuille de partage Android :

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

Les compilations APK et App Bundle enregistrent ces types aussi bien pour un élément unique que pour plusieurs. Enregistrez [`mobile.OnShared`](../services.md#ouvrir-des-liens-et-des-fichiers) pour recevoir chaque partage.

Pour une application web utilisant des adresses fondées sur les chemins, définissez `web.base` sur son répertoire de déploiement (`/` ou `/my-app/`) et configurez votre serveur de production pour qu'il serve `index.html` pour les routes de l'application. Le serveur de développement fournit déjà ce repli pour les requêtes de navigation HTML. Les ressources restent relatives à cette base HTML fixe lors du rechargement d'un lien profond. Voir [Adresses d'application](../addresses.md).

## Partages entrants sous iOS

Déclarez les Uniform Type Identifiers acceptés par l'extension de partage, en plaçant les types URL et texte avant les types de fichiers plus généraux :

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` et `dev` empaquettent une extension de partage Go, `<id>.share`, avec l'application. Xcode la signe et enregistre son App Group pour les exécutions sur appareil. Pour un IPA, activez le même App Group pour `<id>` et `<id>.share` ; `sign.profile` et `sign.share_profile` doivent l'accorder. Les App Clips, tvOS et watchOS ne comportent pas d'extension de partage.

L'extension copie jusqu'à 128 éléments et 512 Mio de fichiers dans l'App Group, puis termine la feuille de partage. `mobile.OnShared` reçoit ces lots pendant que l'application est active ou lors de sa prochaine ouverture par l'utilisateur ; ils survivent à la fermeture de l'extension et de l'application avant leur livraison. iOS ne fournit aucune API prise en charge permettant à une extension de partage de mettre au premier plan ou de lancer son application conteneur. Ce transfert n'ouvre donc pas automatiquement l'application.

## App Clips

Un App Clip est une petite partie d'une application iOS qui s'exécute depuis un lien, un code ou une balise NFC sans installer l'application complète. `app_clip` en compile un dans le paquet iOS, à partir d'un paquet `main` dédié afin de ne lier que ce qu'il affiche :

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

Le clip lit le lien qui l'a ouvert via `mobile.OpenedURL`, qui change lorsqu'un autre lien l'ouvre à nouveau, et `mobile.IsAppClip` indique si le code s'exécute en tant que tel. Le système télécharge un clip d'au plus 15 Mo, ou 100 Mo à partir d'iOS 17 lorsque seuls des liens l'ouvrent, et `build` refuse tout clip plus volumineux ; un clip liant `ui` pèse environ 11 Mo. `dev -target ios_simulator -clip https://example.com/order?table=12` exécute le clip seul dans le simulateur, ouvert depuis ce lien ; `-target ios` l'exécute sur un iPhone et affiche le code QR du lien : ajoutez le lien dans Réglages > Développeur > Expériences locales, puis scannez-le avec l'appareil photo. Utilisez `-release` si les symboles de développement font dépasser la limite de taille du code QR au clip. Apple ne signe les App Clips que pour les équipes membres de l'Apple Developer Program, pas pour les équipes personnelles.

`dev -target ios` et `build -run -target ios` conservent aussi le clip à l'intérieur de l'application complète : Xcode le signe comme une cible séparée et l'intègre avant de signer l'application. La signature automatique nécessite un compte d'équipe payant authentifié dans Xcode, avec provisionnement pour l'application et le clip. Pour l'App Store, activez les App Clips pour `<id>`, signez le clip avec `sign.clip_profile` et servez le fichier `apple-app-site-association` des domaines. L'exemple `examples/appclip` du dépôt est un café dont le clip permet de commander à une table.

Pour transmettre une commande ou d'autres données locales à l'application complète, définissez un groupe explicite aux côtés d'`app_clip` :

```yaml
apple:
  app_group: group.dev.example.hello
```

Le clip et l'application complète partagent alors `cx.DataDir()` et `cx.Storage()` dans le conteneur du groupe. Les fichiers sous le répertoire de données et les entrées clé-valeur écrits par le clip sont disponibles au démarrage de l'application complète ; `cx.LogsDir()` suit ce répertoire, tandis que chaque paquet conserve son propre cache. La signature Xcode revendique le groupe pour les deux cibles ; lors de l'utilisation de profils, activez le même groupe pour les deux App ID et accordez-le dans `sign.profile` et `sign.clip_profile`. Une autorisation manquante fait échouer la signature, et un groupe inaccessible empêche le démarrage. Le répertoire de données explicite d'un hôte conserve toutefois la priorité.

Sans `apple.app_group`, chaque paquet conserve son propre stockage en bac à sable. Activer ce réglage ne migre pas les données précédemment stockées dans ces bacs à sable, et les applications contenant uniquement des widgets conservent leur emplacement de stockage existant. Conservez les secrets partagés dans le trousseau plutôt que dans le stockage en clair. L'exemple du café enregistre la commande de son clip et l'affiche dans l'application complète.

Depuis une action explicite de l'utilisateur à l'intérieur du clip, appelez `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` pour demander à StoreKit de recommander son application complète correspondante. `AppClipOverlayBottomRaised` laisse de la place pour une barre inférieure. La fonction retournée annule cette requête ; le nettoyage de la portée l'annule également, et une requête plus ancienne ne peut pas annuler une requête plus récente. Les appels hors d'un App Clip iOS natif ne font rien. L'App Store décide s'il peut charger et afficher la recommandation ; l'appel ne signale donc ni l'affichage d'une offre ni une installation. Gardez la tâche du clip utilisable sans installer l'application complète. [Recommandations d'Apple pour la superposition](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## Widgets et Activités en direct

`build` et `dev` compilent directement l'extension qui dessine les widgets et Activités en direct de l'application dans les paquets macOS et iOS à l'aide du compilateur Swift de Xcode, sans étape séparée. Sous iOS, l'application et ses widgets partagent un groupe d'applications (*app group*) : `-run` sur iPhone fait signer les deux par Xcode et enregistre le groupe ; pour un IPA, activez-le pour `<id>` et `<id>.widgets`, et signez l'extension avec `sign.widgets_profile`. Les APK et AAB Android autonomes incluent les fournisseurs et ressources App Widget issus de `widgets` ; le runtime Java précompilé dessine leurs chronologies sans qu'aucun SDK ni compilateur Java ne soit nécessaire lors des compilations d'applications. Android 16 affiche les Activités en direct sous forme de Live Updates, qui ne nécessitent aucune extension. [Widgets](../widgets.md) et [Activités en direct](../live-activities.md) couvrent leur configuration et leur API.
