---
title: Position et mouvement
description: Lire la position et le mouvement, compter les pas, surveiller des régions et enregistrer le mouvement en arrière-plan.
group: Fonctionnalités plateforme
order: 68
---

## Position

Demandez l'autorisation, puis obtenez une position :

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

- `cx.Locate` obtient une position, en attendant jusqu'à 30 secondes ; `MaxAge` accepte une position récente en cache.
- `cx.WatchLocation` diffuse des positions. `Stop` l'arrête, comme la fin de son scope.
- `Approximate` marque une position que l'utilisateur n'a autorisée qu'approximativement.

Déclarez les autorisations dans `nsgo.yaml` :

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

Les flux se mettent en pause en arrière-plan. `LocationOptions.Background` en garde un actif, avec l'autorisation de position en arrière-plan ; Android affiche une notification pendant ce temps.

La position fonctionne sur les plateformes Apple, Android, Windows, Linux (GeoClue) et les pages web sécurisées.

## Mouvement

`cx.WatchMotion` diffuse l'accéléromètre, le gyroscope, le magnétomètre et le mouvement fusionné, toutes les 20 ms par défaut. Il demande `core.PermissionMotion`. Les navigateurs ne donnent le mouvement que sur téléphone ; sur Safari, demandez-le depuis un appui.

## Forme, régions et mouvement limité

- `cx.WatchSteps`, `cx.WatchActivity` et `cx.WatchPressure` diffusent les pas, l'activité et la pression atmosphérique. Demandez d'abord `core.PermissionActivityRecognition`.
- `cx.WatchGeofences` signale l'entrée et la sortie de jusqu'à vingt régions circulaires.
- `cx.RequestPreciseLocation` demande de passer d'une autorisation approximative à précise.
- `cx.WatchBackgroundMotion` enregistre le mouvement pendant un temps limité en arrière-plan, sur iOS et Android.

Les tests fournissent des mesures avec `FeedSteps`, `FeedActivity`, `FeedPressure` et `FeedGeofence`.
