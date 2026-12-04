---
title: Réseau
description: Suivre l’état du réseau, charger des données hors de la goroutine principale, découvrir des services locaux et télécharger en arrière-plan.
group: Fonctionnalités plateforme
order: 68
---

`cx.Env().Network()` indique si le système dispose d’une route utilisable (`Online`) et s’il considère cette route comme facturée à l’usage ou coûteuse (`Expensive`). Les liaisons la suivent comme toute autre valeur d’environnement. `cx.OnNetworkChange(func(core.Network))` appelle le gestionnaire sur la goroutine du moteur à chaque changement, tant que sa portée existe. La route du système ne dit rien de la réponse d’un serveur particulier. Une cible qui ne peut pas signaler la connectivité est par défaut en ligne, et un coût inconnu vaut par défaut false.

Définissez `core.Environment{Network: &core.Network{Online: false}}` via `nsgotest.Environment` ou `App.SetEnvironment` pour tester le comportement hors ligne.

Le propre `net/http` de Go effectue les requêtes sur toutes les cibles, avec les réglages TLS et proxy du système. Les signaux appartiennent à la goroutine du moteur, de sorte qu’une réponse venue d’une autre goroutine les atteint via `cx.Post`.

```go
go func() {
	resp, err := http.Get("https://api.example.com/items")
	if err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	defer resp.Body.Close()
	var items []Item
	if err := json.NewDecoder(resp.Body).Decode(&items); err != nil {
		cx.Post(func() { errText.Set(err.Error()) })
		return
	}
	cx.Post(func() { list.Set(items) })
}()
```

`cx.Post` exécute sa fonction sur la goroutine du graphe, où les signaux peuvent être définis. Sur Android, le manifeste demande l’autorisation internet, et les téléchargements d’images se mettent eux-mêmes en cache sur le disque.

`core.NewResource` fait de même pour une valeur chargée depuis une source. Sa fonction de récupération s’exécute sur une goroutine qui lui est propre et recharge lorsque la source change :

```go
items := core.NewResource(cx, func() (string, bool) { return query.Get(), query.Get() != "" },
	func(ctx context.Context, q string, _ core.ResourceInfo) ([]Item, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.example.com/items?q="+url.QueryEscape(q), nil)
		if err != nil {
			return nil, err
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		var list []Item
		if err := json.NewDecoder(resp.Body).Decode(&list); err != nil {
			return nil, err
		}
		return list, nil
	})
```

`items.Get()`, `items.Err()` et `items.Loading()` sont des signaux que suivent les liaisons. Une nouvelle requête annule via `ctx` la requête encore en cours, de sorte qu’une réponse tardive ne remplace jamais une plus récente. `items.Refetch()` réessaie en conservant la dernière liste pendant le chargement, et `items.Mutate` définit immédiatement une valeur pour une mise à jour optimiste.

`core.Suspense` affiche un contenu de remplacement pendant que les ressources que lit son contenu chargent leur première valeur, de sorte qu’un écran n’a besoin d’aucun indicateur de chargement propre :

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

Le contenu reste monté mais masqué pendant qu’il attend, de sorte qu’il s’affiche immédiatement à l’arrivée des valeurs. Un rechargement le laisse affiché avec la dernière valeur.

## Découvrir les services locaux

Sur macOS, iOS, Android, Windows et Linux, `cx.AdvertiseService` publie un port d’écoute et des attributs TXT. `cx.BrowseServices` signale les services résolus avec leur hôte, leur port et leurs attributs TXT. `Host` peut être un nom d’hôte DNS ou une adresse IP. Lorsqu’un service disparaît, le rappel le reçoit à nouveau avec `Removed` défini. Vérifiez `cx.Env().CanDiscoverServices()` pour la prise en charge par la plateforme. Les deux appels renvoient une fonction d’arrêt et prennent fin lorsque leur portée est libérée. Une erreur de la plateforme est signalée de manière asynchrone sur la goroutine du moteur. Linux utilise Avahi et signale une erreur si le démon n’est pas disponible.

Pour Bonjour sur les plateformes Apple, déclarez les types de services et expliquez l’accès au réseau local dans `nsgo.yaml`. Le système gère la demande d’autorisation et mémorise le choix de l’utilisateur.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android utilise `NsdManager`. Android 12 et versions antérieures, ainsi qu’Android 13 avant T Extensions 7, exigent `CHANGE_WIFI_MULTICAST_STATE` pour la découverte en Wi-Fi. Les builds autonomes déclarent cette autorisation. Si vous intégrez NSGo dans un hôte Android, ajoutez-la au manifeste de l’hôte pour ces appareils. Les valeurs TXT annoncées doivent être en UTF-8 valide sur les appareils dépourvus de l’API TXT brute d’Android (API 37 ou T Extensions 22). La découverte préserve les valeurs TXT brutes. Si un hôte Android cible l’API 37 ou supérieure, il doit déclarer et demander `ACCESS_LOCAL_NETWORK` sur Android 17 ou version ultérieure.

Utilisez `nsgotest.LocalServices` pour fournir les résultats de découverte dans un test sans interface.

## Téléchargements en arrière-plan

Utilisez `cx.Download` et `cx.OnDownloadUpdate` dans les applications iOS et macOS autonomes, et sur Android. Les vues Apple intégrées n’ont pas d’hôte de transfert. Les applications Android activent `android.background_downloads: true` dans `nsgo.yaml`. Démarrez un téléchargement à partir d’une action de l’utilisateur pendant que l’application est visible. Utilisez une destination absolue dont le répertoire parent existe et dans lequel l’application peut écrire.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

Le transfert utilise GET et accepte des en-têtes de requête facultatifs. Il utilise le magasin de confiance HTTPS normal, sauf si `CertificatePEM` épingle le certificat feuille du serveur. L’épinglage exige aussi un nom d’hôte correspondant et un certificat valide. Utilisez l’URL finale, car le service exige une réponse réussie de cette URL.

Sur Apple, un certificat auto-signé sur un nom d’hôte public nécessite une exception App Transport Security pour cet hôte dans `apple.info`. Le transfert vérifie tout de même l’épinglage exact de son certificat, le nom d’hôte et la validité. Une connexion à un NAS local nécessite aussi une `NSLocalNetworkUsageDescription` expliquant l’accès, et les hôtes non qualifiés ou en `.local` utilisent `NSAllowsLocalNetworking`. [Les réglages ATS d’Apple](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Le service de premier plan Android continue après que l’activité a quitté l’écran. Il publie une notification de progression, soumise à l’autorisation de notification d’Android. La progression utilise des nombres d’octets et définit `Total` à -1 tant qu’il est inconnu. Un succès remplace atomiquement la destination. `task.Pause()` conserve le fichier partiel, `task.Resume()` utilise une plage HTTP lorsque le serveur fournit un validateur, et `task.Cancel()` supprime le fichier partiel.

iOS utilise une URLSession d’arrière-plan du système qui poursuit les transferts pendant que l’application est suspendue. L’application reconnecte sa session au lancement et publie les fichiers avant d’accuser réception de la fin en arrière-plan. Sur macOS, les transferts s’exécutent dans le processus. Les plateformes Apple utilisent les données de reprise natives pour les téléchargements en pause et conservent les métadonnées des requêtes dans le stockage privé de l’application jusqu’à ce qu’un résultat final soit enregistré. Avec un serveur qui ne peut pas reprendre, le transfert recommence.

Enregistrez à nouveau `OnDownloadUpdate` au démarrage de l’application pour voir les tâches actives et les résultats enregistrés. Utilisez `p.Task.Forget()` après avoir traité un résultat final. Android peut arrêter le service, par exemple lorsque le temps de transfert au premier plan expire. L’application reçoit alors `DownloadInterrupted`. Sur Windows, Linux, tvOS, watchOS et le web, `Download` renvoie `ErrDownloadUnavailable`.
