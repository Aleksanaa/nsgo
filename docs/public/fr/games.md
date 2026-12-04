---
title: Jeux
description: Marquer une app comme jeu, lire les manettes et utiliser Game Center et les services Play Jeux.
group: Fonctionnalités plateforme
order: 72
---

Définissez `game: true` dans `nsgo.yaml` pour un jeu. Android classe l'application comme un jeu et utilise les optimisations du mode Jeu système. macOS et iOS activent le mode Jeu, macOS choisit par défaut la catégorie Jeux, et Linux ajoute `Game` à l'entrée desktop. Une clé explicite `macos.category` ou une clé Game Mode dans `apple.info` a priorité.

Définissez `gamepad: true` lorsque votre application gère une manette matérielle. Android déclare à la fois la manette et l'écran tactile comme facultatifs. macOS, iOS et tvOS déclarent le profil Extended Gamepad, et tvOS également le Micro Gamepad de la Siri Remote, les clés de contrôleur dans `apple.info` ayant priorité.

## Manettes de jeu

Le paquet `gamepad` lit les manettes de jeu connectées selon la disposition W3C Standard Gamepad (de `ButtonSouth`/`ButtonA` à `ButtonHome`, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`). `cx.Env().SupportsGamepads()` indique si la cible prend en charge les manettes (macOS, iOS, Windows, Linux, Android et les navigateurs dotés de l’API Gamepad).

`gamepad.Pads(cx)` est une lecture réactive suivie qui refait le rendu des portées lorsque des manettes se connectent ou se déconnectent, sans refaire le rendu lors des changements de boutons ou de sticks. Chaque `gamepad.Pad` expose sa `Family` (`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo` ou `FamilyGeneric`, également classée via `gamepad.DetectFamily`), son `VendorID` et son `ProductID` USB là où la plateforme les signale, et `CanRumble` pour la prise en charge des moteurs haptiques. Dans une boucle `RequestAnimationFrame`, `gamepad.State(cx, id)` renvoie les boutons de la manette (`[0, 1]`, avec `Pad.Pressed` vrai à `>= 0.5`) et ses axes (`[-1, 1]`, négatifs vers la gauche/le haut et positifs vers la droite/le bas), capturés une fois par trame d’affichage.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` pilote les moteurs de vibration basse fréquence (lourd/gauche) et haute fréquence (léger/droit) avec des intensités bornées à `[0, 1]`, en remplaçant toute vibration en cours sur cette manette et en s’arrêtant automatiquement après `duration`, lorsque l’application passe en arrière-plan ou perd le focus (`cx.Env().Lifecycle() != core.LifecycleActive`), lorsque `cx` est libéré, ou lorsque la manette se déconnecte. `gamepad.StopRumble(cx, id)` arrête la vibration plus tôt ; les manettes avec `CanRumble == false` ignorent proprement les appels de vibration.

```go
var loop func(time.Time)
loop = func(time.Time) {
	if pad, ok := gamepad.State(cx, 0); ok {
		move(pad.Axes[gamepad.AxisLeftX], pad.Axes[gamepad.AxisLeftY], pad.Pressed(gamepad.ButtonA))
		if hit {
			gamepad.Rumble(cx, pad.ID, 0.8, 0.3, 180*time.Millisecond)
		}
	}
	cx.RequestAnimationFrame(loop)
}
cx.RequestAnimationFrame(loop)
```

Appelez `gamepad.EnableFocusNavigation(cx)` pour activer la navigation entre les arrêts de focus natifs avec une manette (la croix directionnelle et le stick gauche déplacent le focus, `ButtonSouth` active le contrôle ayant le focus et `ButtonEast` déclenche le retour). Les vues de jeu actives appellent `gamepad.CaptureInput(cx)` pour mettre en pause la navigation par focus tant qu’elles sont montées.

## Services de jeu

Le paquet `gameservices` fournit une API indépendante du fournisseur pour la connexion des joueurs, les succès, les classements et les surcouches natives de Game Center / Play Games là où `cx.Env().CanUseGameServices()` est vrai. Chaque rappel s’exécute sur la goroutine du moteur, de sorte qu’il peut définir des signaux directement sans bloquer les trames.

```go
if cx.Env().CanUseGameServices() {
	gameservices.Authenticate(cx, func(p gameservices.Player, err error) {
		if err == nil && p.Authenticated {
			playerName.Set(p.DisplayName)
			gameservices.ReportAchievement(cx, "first-run", 100, nil)
			gameservices.SubmitScore(cx, "high-scores", 1250, nil)
		}
	})
}
```

`gameservices.ReportAchievement` borne la progression à `0..100` (`100` débloque le succès). `gameservices.LoadScores` lit des lignes classées `gameservices.ScoreEntry` pour `Global` ou `Friends` sur `AllTime`, `Week` ou `Today`, et `gameservices.ShowAchievements` et `gameservices.ShowLeaderboard` ouvrent les surcouches natives de la plateforme. macOS, iOS et tvOS atteignent GameKit via purego ; Android atteindra Play Games Services par un point d’accroche d’exécution Java qui n’est pas encore dans le runtime, de sorte qu’il signale `CanUseGameServices() == false` pour l’instant ; Windows, Linux, le web, watchOS et les mini-programmes signalent `CanUseGameServices() == false` et répondent `gameservices.ErrUnsupported`.

Dans les tests, activez les services de jeu avec `nsgotest.Environment(core.Environment{CanUseGameServices: true})` et pilotez le simulacre isolé de chaque application avec `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements` et `App.GameServicesShownLeaderboards`.
