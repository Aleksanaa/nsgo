---
title: Position et mouvement
description: Lire la position et le mouvement, compter les pas, surveiller des régions et enregistrer le mouvement en arrière-plan.
group: Fonctionnalités plateforme
order: 70
---

`cx.Locate` obtient une position, `cx.WatchLocation` diffuse des positions et `cx.WatchMotion` diffuse des échantillons d’accéléromètre, de gyroscope, de magnétomètre et de mouvement fusionné de l’appareil. Chacun renvoie un `*core.SensorStream` dont `Stop` l’annule, comme le fait la fin de la portée qui l’a démarré ; les rappels s’exécutent sur la goroutine du moteur. Les autorisations sont `core.PermissionLocation`, `PermissionBackgroundLocation` et `PermissionMotion` ([autorisations](permissions.md)) : démarrer un flux ne demande jamais rien, et un flux sans son autorisation échoue avec `core.SensorNotAllowed`.

```go
cx.RequestPermission(core.PermissionLocation, func(s core.PermissionStatus) {
	if !s.Allowed() {
		return
	}
	cx.Locate(core.LocationOptions{}, func(f core.LocationFix, err error) {
		if err == nil {
			showPosition(f.Latitude, f.Longitude, f.Approximate)
		}
	})
})
```

`Locate` attend une nouvelle position, 30 secondes par défaut (`Timeout`) ; seul `MaxAge` lui permet d’en prendre une en cache, ce qu’elle indique avec `Cached` et `Age`. `Approximate` signale une position que l’utilisateur n’a autorisée qu’approximativement ; Android rafraîchit une telle position au plus toutes les dix minutes : donnez donc à `Locate` un `MaxAge` pour elle sur cette plateforme. Les coordonnées sont en WGS 84 ; une mesure que le fournisseur ne possède pas a `Valid` à false, et `Altitude` est ellipsoïdale là où `MSLAltitude` est au-dessus du niveau moyen de la mer. Le mouvement utilise les axes naturels de l’appareil, l’accélération en m/s² (+9,81 sur z, à plat face vers le haut), la rotation en rad/s et le champ magnétique en µT, toutes les 20 ms par défaut, borné entre 10 ms et 1 s. Sous charge, un flux conserve l’échantillon le plus récent par capteur et compte ceux qu’il a remplacés dans `Dropped`.

Les flux continuent pendant que l’application est inactive et se mettent en pause en arrière-plan, en marquant le premier échantillon suivant avec `Gap` ; un `Locate` en attente conserve le reste de son délai. `LocationOptions.Background` maintient un flux de localisation en arrière-plan sous `PermissionBackgroundLocation` : les applications Apple ajoutent le mode d’arrière-plan `location`, et sur Android un service de premier plan affiche une notification avec `NotificationTitle` et `NotificationBody` et maintient l’application en marche après la fin de son activité. Rien ne démarre un processus que le système a arrêté.

```yaml
apple:
  info:
    NSLocationWhenInUseUsageDescription: Shows where you are on the map.
    NSLocationUsageDescription: Shows where you are on the map.  # macOS
    NSMotionUsageDescription: Counts your reps.
    UIBackgroundModes: [location]                                # background streams
android:
  permissions: [ACCESS_COARSE_LOCATION, ACCESS_FINE_LOCATION, FOREGROUND_SERVICE, FOREGROUND_SERVICE_LOCATION]
```

iOS et watchOS fournissent la localisation et le mouvement, macOS la localisation, tvOS une position à la fois et Android les deux via les fournisseurs propres du framework. Linux obtient les positions et les flux de GeoClue 2 sur le bus système, dont l’agent interroge l’utilisateur au démarrage de la première demande de l’application ; comme GeoClue ne peut pas être interrogé sans afficher de demande, l’autorisation se lit comme non demandée tant que l’application ne l’a pas demandée au cours de cette exécution, et la localisation en arrière-plan n’est pas disponible. Windows les obtient du `Geolocator` de WinRT ; l’autorisation se lit comme refusée tant que la localisation est désactivée pour l’application, comme accordée une fois que l’application l’a demandée au cours de cette exécution et l’a obtenue, et sinon comme non demandée, et la localisation en arrière-plan n’y est pas disponible non plus. Un navigateur en contexte sécurisé fournit des positions de géolocalisation et, sur mobile, des mesures d’accéléromètre, de gyroscope et de mouvement fusionné. Appelez `cx.RequestPermission(core.PermissionMotion, done)` depuis un gestionnaire d’appui sur Safari. Le navigateur signale la localisation comme indisponible sans `navigator.geolocation`, et le mouvement comme indisponible sur les ordinateurs de bureau et pour les flux de magnétomètre.

## Activité physique, régions et mouvement borné

`cx.WatchSteps`, `cx.WatchActivity` et `cx.WatchPressure` renvoient des flux liés à une portée. Demandez `core.PermissionActivityRecognition` avant les pas et l’activité, et avant la pression sur Apple. Apple fournit les trois via Core Motion ; Android fournit les compteurs de pas et la pression, et signale la classification de l’activité comme indisponible. Les comptes appartiennent à la fenêtre `Since` de l’échantillon ; les fenêtres reprises portent `Gap`. La pression est en pascals, avec une altitude relative facultative en mètres. Les distances, étages et altitudes manquants ont `Valid` à false.

`cx.WatchGeofences` prend des `core.GeofenceOptions` avec de un à vingt cercles `GeofenceRegion` distincts (coordonnées WGS 84 et rayon en mètres). Il signale `GeofenceInside`, `GeofenceOutside` ou `GeofenceUnknown` pour chaque région. `Background` exige l’accès et les déclarations de localisation en arrière-plan ainsi que l’autorisation Toujours d’Apple ; Android a aussi besoin d’un titre de notification. L’arrêt ou la libération supprime ses enregistrements ; aucun abonnement ne survit à la mort du processus.

`cx.RequestPreciseLocation("route", done)` demande explicitement l’autorisation de précision et répond par un booléen, jamais par une position. Dans `apple.info`, déclarez `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}`. Android a besoin des autorisations approximative et précise. Une réponse false peut laisser la localisation approximative autorisée.

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` demande un flux en direct de durée finie. Il a besoin d’`AccessMotion` et d’`AccessBackgroundMotion` . iOS peut faire expirer plus tôt son bail d’exécution. Les applications Android définissent `android.background_motion: true` et déclarent `FOREGROUND_SERVICE` ; le service non persistant s’arrête dans les trois minutes même si la durée demandée est plus longue. L’expiration de la durée ou par le système d’exploitation signale `SensorTimedOut`. L’arrêt ou la libération met fin au fournisseur et au bail ; rien n’est enregistré après la terminaison. Les autres cibles signalent l’indisponibilité.

Les tests sans interface alimentent `FeedSteps`, `FeedActivity`, `FeedPressure` et `FeedGeofence`, et définissent `PreciseLocationAnswer` pour les demandes de précision. L’activité physique, le réveil par région et le comportement en arrière-plan suspendu nécessitent encore une validation sur appareil.
