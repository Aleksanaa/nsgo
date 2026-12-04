---
title: Fichiers et stockage
description: Choisir et enregistrer des photos et des fichiers, lire les ressources intégrées, stocker réglages et données, synchroniser via le cloud et conserver des secrets.
group: Fonctionnalités plateforme
order: 67
---

## Photos et fichiers

`cx.PickImages` affiche le sélecteur de photos du système et répond avec des `core.PickedFile`, dont l’application lit les octets, le nom, le type et la taille en pixels. `cx.TakePhoto` affiche l’appareil photo lorsque la plateforme en a un ; `cx.Env().CanTakePhoto` indique si c’est le cas. Sur macOS, Windows et Linux, il affiche l’aperçu caméra du lecteur avec un bouton Prendre une photo. `cx.ScanCode` ouvre un aperçu caméra et répond avec le premier code qu’il lit, un code QR sauf si `ScanOptions.Kinds` en demande d’autres, ou nil lorsque l’utilisateur le ferme ; `cx.Env().CanScanCode` indique si la plateforme dispose d’un lecteur, sur les appareils macOS, iOS et Android dotés d’une caméra, les machines Windows qui en ont une, les bureaux Linux avec le portail Camera et `pipewiresrc` de GStreamer, et les navigateurs avec `getUserMedia` et `BarcodeDetector`. macOS présente une feuille lorsque la fenêtre à l’origine de la demande est visible, Windows et Linux une fenêtre modale au-dessus de la fenêtre, et le web une surcouche au-dessus de la page. Mettez `NSCameraUsageDescription` dans `apple.info` pour macOS et iOS, et `CAMERA` dans `android.permissions` pour Android. Android, Windows et Linux lisent tous les types sauf PDF417. Traitez le texte du code comme une entrée non fiable.

Sur tvOS, `PickImages` répond sans aucune image et `TakePhoto` renvoie `core.ErrNoCamera` ; NSGo ne fournit pas le sélecteur de Caméra de continuité.

Dans les tests, `nsgotest.App.PickImages`, `nsgotest.App.TakePhoto` et `nsgotest.App.ScanCode` reçoivent des enregistrements `nsgotest.ImagePick` pour les sélections et les prises de vue, et `nsgotest.CodeScan` pour les lectures de codes, et répondent à la place de l’interface du système. Les points d’accroche fonctionnent sans interface et sous les hôtes `nsgo test -target` pris en charge. `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` donne une caméra à une cible qui n’en a pas.

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` sélectionne des fichiers de tout type, `cx.PickDirectories` sélectionne des dossiers sous forme de `fs.FS`, et `cx.SaveFile` enregistre un fichier ou des octets via la boîte de dialogue d’enregistrement du système. Les deux sélecteurs prennent un `Title`, un libellé `Button` et un dossier `Start`, et `PickFilesOptions.TypesName` nomme le menu des types, de sorte qu’une application puisse les afficher dans sa propre langue ; ce sont des indications, que macOS, Windows et Linux suivent, iOS seulement pour `Start`, et Android et le web pas du tout. `cx.PickScreenColor` prélève une couleur n’importe où sur l’écran là où `cx.Env().CanPickScreenColor()` est vrai : macOS, Windows, Linux avec le portail de bureau Screenshot, et les navigateurs dotés d’`EyeDropper`.

Définissez `core.SaveOptions.Start` sur un dossier absolu existant pour y ouvrir la boîte de dialogue d’enregistrement sur macOS, Windows, Linux et iOS. Avec une indication vide ou inutilisable, ou sur les autres cibles, le système choisit le dossier.

Définissez `core.SaveOptions.Accept` pour valider la destination choisie avant l’écriture. Il s’exécute sur la goroutine du moteur. Renvoyer une erreur laisse la destination intacte. Sur macOS, Windows et dans le sélecteur GTK intégré au processus sur Linux, la boîte de dialogue affiche la raison et permet à l’utilisateur de choisir un autre chemin. Annuler après un refus signale `saved == false`, le chemin refusé et l’erreur. Sur Android et dans le portail de bureau Linux, un refus termine l’enregistrement avec ce résultat. Android laisse l’utilisateur choisir un dossier et fournit un URI d’arborescence avec le nom de fichier demandé comme paramètre de requête `name`. Il crée le document après approbation et signale l’URI du nouveau document en cas de succès. La plateforme abandonne l’écriture si la vérification ne répond pas dans les cinq secondes. iOS et HarmonyOS signalent une erreur pour les enregistrements nécessitant une vérification. Le web n’a pas de chemin de destination et utilise son parcours d’enregistrement ordinaire.

Dans les tests sans interface, `App.PickFiles`, `App.PickDirectories` et `App.SaveFile` reçoivent des enregistrements `nsgotest.FilePick`, `nsgotest.DirectoryPick` et `nsgotest.FileSave`. Les mêmes enregistrements figurent dans `app.FilePicks`, `app.DirectoryPicks` et `app.Saves`.

### Ressources intégrées

Placez des fichiers dans le répertoire `resources/` de l’application et utilisez `cx.ReadAsset("asset:maps/level.bin", done)` pour les lire depuis Go. Le rappel reçoit `([]byte, error)` sur la goroutine du moteur après la lecture, et il est abandonné si son propriétaire disparaît ou s’exécute à nouveau. Utilisez `errors.Is(err, core.ErrAssetNotFound)` pour identifier les fichiers manquants. La lecture charge le fichier entier en mémoire.

## Stockage

`cx.Storage()` est le stockage clé-valeur de l’application, conservé sur l’appareil et partagé par tous les graphes de l’application. Les lectures sont synchrones, et une lecture effectuée dans un calcul abonne celui-ci aux changements ; `SetItem` renvoie une `core.StorageFullError` au-delà du quota (`core.StorageQuota`, 5 Mio par défaut). C’est un simple fichier que n’importe quel programme de l’utilisateur peut lire : conservez donc plutôt les jetons et les mots de passe dans les [secrets](#secrets).

`cx.Store()` renvoie le magasin sous-jacent, pour un hôte qui crée une autre racine avec `core.RootOptions.Storage`, comme celui qui exécute un plugin sur une goroutine qui lui est propre : les deux racines partagent alors les entrées de l’application et ce qui est conservé sur l’appareil. C’est le magasin entier, et non la partition que `cx.ProvideStorage` donne au code que l’application n’a pas écrit.

Un hôte qui fournit sa propre persistance appelle `core.NewStore(backend)` avec un `core.StorageBackend` : `Load() (map[string]string, error)` charge une seule fois, et `Write(core.StorageChange)` reçoit les changements dans l’ordre. Faites un switch sur `change.Op` (`core.StorageSet`, `core.StorageRemove`, `core.StorageClear`) et utilisez `change.Key` et `change.Value`. Passez `nil` pour un stockage tenu uniquement en mémoire.

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` liste les clés, `RemoveItem` en supprime une et `Clear` vide le stockage. `cx.DataDir()` et `cx.CacheDir()` donnent les dossiers de l’application pour les fichiers trop volumineux pour le stockage clé-valeur ; `cx.LogsDir()` donne le répertoire de la plateforme pour les fichiers journaux, et un `Scope.ProvideStorage` donne à un sous-arbre une partition qui lui est propre.

Un App Clip iOS et son application complète partagent ces emplacements de données et de stockage lorsque `app_clip` et un `apple.app_group` explicite sont configurés ; leurs caches restent séparés. Activer le groupe ne migre pas les données existantes du bac à sable. [Le stockage des App Clips](building/integration.md#app-clips) couvre la configuration et la signature.

Sur HarmonyOS, les opérations de fichiers Go telles que `os.ReadFile`, `os.WriteFile` et `os.Rename` fonctionnent dans ces répertoires et dans `os.TempDir()`. Les chemins relatifs commencent dans le répertoire des fichiers. Les verrous de fichiers consultatifs et les liens symboliques ne sont pas disponibles.

### Les dossiers de l’utilisateur

`desktop.UserDir(cx, desktop.DownloadsDir)` renvoie le chemin de l’un des dossiers de l’utilisateur : `DocumentsDir`, `DownloadsDir`, `DesktopDir`, `PicturesDir`, `MusicDir` ou `VideosDir`. Il interroge le système à chaque appel, si bien qu’un dossier déplacé par l’utilisateur est suivi : les dossiers du répertoire personnel sous macOS (`Movies` pour les vidéos), les dossiers connus sous Windows, y compris ceux de OneDrive, et les répertoires utilisateur XDG sous Linux. Le dossier peut ne pas encore exister. Les téléphones, le web et HarmonyOS n’ont pas de tels dossiers qu’une application atteint par chemin, pas plus que Linux pour un dossier que `user-dirs.dirs` omet : `UserDir` renvoie `core.ErrUserDirUnavailable`, et l’application demande alors à l’utilisateur avec `cx.PickDirectories` ou `cx.SaveFile`.

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

Les tests n’obtiennent jamais les dossiers de l’utilisateur : chacun est un répertoire vide dans le répertoire temporaire du test, et `nsgotest.UserDirs(map[core.StandardDir]string{…})` les fixe, un dossier omis étant indisponible.

### Rapports de plantage

Les builds natives de production conservent les traces de plantage Go sous `cx.LogsDir()/crashes`. Apple enregistre les exceptions Objective-C non interceptées, Android les exceptions Java non interceptées, et Windows les exceptions SEH qui atteignent son filtre de premier niveau. Listez les rapports en attente au lancement suivant avec `cx.CrashReports()`. Chaque rapport identifie la version, la build et la plateforme qui l’ont produit. Appelez `Open()` pour lire le texte de diagnostic, fermez le lecteur, puis appelez `Acknowledge()` pour supprimer le rapport une fois que l’application l’a traité. Exécutez ces opérations sur les fichiers dans une goroutine.

## Espace disque

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` interroge de manière asynchrone le volume contenant `cx.DataDir()` et rappelle sur la goroutine du moteur. `Total` est la capacité signalée par le système, `Available` ce que l’application peut utiliser pour une opération demandée par l’utilisateur, et `Opportunistic` ce qu’elle peut utiliser pour les caches et le préchargement. Les trois sont en octets. `Available` inclut l’espace que le système récupère à la demande, là où il signale ce chiffre. Les plateformes qui ne donnent qu’un seul chiffre d’espace libre le renvoient dans les deux champs. Sur le web, `Total` est le quota de stockage estimé par le navigateur pour l’origine et `Available` la part inutilisée. Lorsque le service n’est pas disponible, il renvoie `core.ErrDiskSpaceUnavailable`.

Les builds Apple exigent que `apple.privacy.accessed_apis` dans `nsgo.yaml` déclare `NSPrivacyAccessedAPICategoryDiskSpace`. Déclarez `E174.1` pour vérifier l’espace avant d’écrire ou pour libérer des fichiers lorsque l’espace est faible, avec un changement que l’utilisateur peut observer. Déclarez `85F4.1` pour montrer l’espace disponible à l’utilisateur. L’application doit respecter les restrictions d’Apple sur l’utilisation et le partage des mesures. Une build sans la catégorie renvoie `core.ErrNotDeclared`. [Les raisons approuvées par Apple](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

Définissez la réponse d’un test avec `nsgotest.DiskSpace(space, err)`.

## Stockage dans le cloud

Le paquet `cloud` synchronise entre appareils de petites entrées clé-valeur (`cloud.Get`, `cloud.Set`, `cloud.Delete`, `cloud.Keys`) et des fichiers ou instantanés de sauvegarde plus volumineux (`cloud.ReadFile`, `cloud.WriteFile`, `cloud.DeleteFile`, `cloud.ListFiles`) : le magasin clé-valeur iCloud et les conteneurs de documents ubiquitaires sur macOS et iOS, et les Saved Games de Google Play Games sur Android.

Chaque opération livre son rappel sur la goroutine du moteur et l’ignore si `cx` a été libéré. `cx.Env().CanUseCloudStorage()` indique si le stockage dans le cloud est disponible ; lorsque l’utilisateur est déconnecté, que les entitlements sont absents, ou que la plateforme n’a pas de backend cloud natif (Windows, Linux et le web), chaque appel renvoie `cloud.ErrUnavailable` et n’abandonne jamais d’écritures en silence.

```go
if cx.Env().CanUseCloudStorage() {
	cloud.WriteFile(cx, "saves/slot1.sav", saveBytes, func(err error) {
		if err != nil {
			status.Set(err.Error())
		}
	})
}

cloud.WatchChanges(cx, func(ev cloud.ChangeEvent) {
	reload(ev.Keys, ev.Files)
})

cloud.OnConflict(cx, func(c cloud.Conflict) {
	_ = c.Resolve(mergeSaves(c.Local, c.Remote))
})
```

`cloud.WatchChanges` et `cloud.OnConflict` livrent les changements externes venus d’autres appareils et les conflits de versions sur la goroutine du moteur, et se nettoient automatiquement lorsque `cx` est libéré. Lire un fichier en conflit renvoie une `*cloud.ConflictError` (qui correspond à `errors.Is(err, cloud.ErrConflict)`).

Pour activer les entitlements iCloud d’Apple dans `nsgo build`, ajoutez une section `cloud:` (ou `icloud:`) à `nsgo.yaml` :

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

Le profil de signature doit accorder les capacités iCloud que vous demandez. Sur macOS, seules les builds Mac App Store (`sign.macos_profile`) portent iCloud, car macOS ne l’accorde qu’avec un profil de provisionnement ; une build Developer ID l’omet avec un avertissement. Sur Android, le stockage dans le cloud nécessite le SDK Play Games Services v2 dans l’application et un joueur connecté.

Sur les boutiques pour ordinateur de bureau comme Steam, Steam Auto-Cloud synchronise `cx.DataDir()` directement, sans aucun code supplémentaire — continuez à y écrire les fichiers de sauvegarde locaux et laissez Steam synchroniser le répertoire.

Dans les tests, `nsgotest` donne à chaque application un magasin cloud isolé en mémoire : basculez la disponibilité avec `nsgotest.CloudAvailable` ou `app.SetCloudAvailable`, simulez des mises à jour externes venues d’autres appareils avec `app.SimulateCloudChange`, et testez la résolution des conflits avec `app.SimulateCloudConflict`.

## Secrets

`cx.Secrets()` est le magasin sécurisé de l’application, pour les jetons d’actualisation, les clés d’API et les mots de passe : `Get`, `Set` et `Delete` une chaîne par compte, que la plateforme protège. Un compte absent se lit comme `("", false, nil)`, et là où la plateforme n’a pas de magasin sécurisé, comme sur le web, chaque appel renvoie `core.ErrSecretsUnavailable` ; NSGo ne se rabat jamais sur un stockage en clair. Le système peut faire attendre un appel, comme le fait un trousseau qui interroge l’utilisateur : appelez-les donc hors de la goroutine du moteur et renvoyez le résultat avec `cx.Post`.

```go
secrets := cx.Secrets()
go func() {
	token, ok, err := secrets.Get("refresh-token")
	cx.Post(func() {
		if err == nil && ok {
			login(token)
		}
	})
}()
```

| Plateforme | Où un secret est conservé |
| --- | --- |
| macOS | Un mot de passe générique du trousseau de session : `kSecAttrService` est le service, `kSecAttrAccount` le compte |
| iOS, tvOS, watchOS | Un mot de passe générique du trousseau, de la même manière |
| Windows | Un identifiant générique du Gestionnaire d’identification dont la cible est `service/account`, 2560 octets au plus |
| Linux | Un élément du Secret Service (GNOME Keyring, KWallet) avec les attributs `service` et `account` ; indisponible lorsque la session n’en exécute aucun |
| Android | Chiffré avec une clé AES de l’Android Keystore, dans les fichiers privés de l’application, hors des sauvegardes ; les lectures se rabattent aussi sur les valeurs qu’`expo-secure-store` a chiffrées dans ses `SharedPreferences` `SecureStore` |
| Mini-programmes WeChat | Stockage chiffré par la plateforme (`wx.setStorage` / `wx.getStorage` avec `encrypt: true`, bibliothèque de base 2.21.3+) ; indisponible avec les bibliothèques de base plus anciennes |
| Web, autres mini-programmes | Indisponible (`core.ErrSecretsUnavailable`) : les navigateurs n’ont pas de magasin de secrets client protégé par le système d’exploitation (conservez les sessions web dans des cookies `HttpOnly` définis par le serveur), et les mini-programmes QQ, Alipay et Douyin n’ont pas de stockage chiffré |

Le service est par défaut l’identifiant de l’application (`core.App().ID`). Une application qui vient d’un autre framework garde ses utilisateurs connectés en nommant les éléments que ce framework a écrits : `Service` et, sur les plateformes Apple, `AccessGroup` et `Accessible`. Sur Android, définissez `Service` sur le `keychainService` d’`expo-secure-store` (`"key_v1"` par défaut) pour lire les valeurs qu’il a chiffrées dans les `SharedPreferences` ; écrire ou supprimer efface l’entrée migrée. Sur iOS, `core.SecretAfterFirstUnlock` permet à un travail en arrière-plan de lire un élément pendant que le téléphone est verrouillé, et une accessibilité `ThisDeviceOnly` le tient à l’écart des sauvegardes. Sur macOS, un `AccessGroup` déplace les éléments vers le trousseau à protection des données, ce qui nécessite une build signée par une équipe dont l’entitlement `keychain-access-groups` liste le groupe, configuré sous `macos.entitlements` dans `nsgo.yaml` pour les builds Mac App Store comme Developer ID.

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` conserve les secrets d’une application en mémoire, dans `App.Secrets`, et `nsgotest.Secrets` démarre un test avec certains d’entre eux, de sorte qu’un test ne touche jamais le trousseau de la machine.
