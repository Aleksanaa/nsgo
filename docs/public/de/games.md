---
title: Spiele
description: Eine App als Spiel kennzeichnen, Gamepads lesen und Game Center und die Play-Spieldienste nutzen.
group: Plattformfunktionen
order: 72
---

Setzen Sie `game: true` in `nsgo.yaml` für ein Spiel. Android stuft die App als Spiel ein und nutzt die Game-Mode-Optimierungen des Systems. macOS und iOS aktivieren den Spielmodus, macOS wählt standardmäßig die Kategorie „Spiele“, und Linux ergänzt `Game` im Desktop-Eintrag. Ein explizites `macos.category` oder ein Game-Mode-Schlüssel in `apple.info` hat Vorrang.

Setzen Sie `gamepad: true`, wenn Ihre App ein Hardware-Gamepad unterstützt. Android deklariert sowohl Gamepad als auch Touchscreen als optional. macOS, iOS und tvOS deklarieren das Extended-Gamepad-Profil, und tvOS zusätzlich das Micro-Gamepad der Siri Remote, wobei Controller-Schlüssel in `apple.info` Vorrang haben.

## Gamepads

Das Paket `gamepad` liest verbundene Gamecontroller im W3C-Standard-Gamepad-Layout (`ButtonSouth`/`ButtonA` bis `ButtonHome`, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`). `cx.Env().SupportsGamepads()` meldet, ob das Ziel Controller unterstützt (macOS, iOS, Windows, Linux, Android und Browser mit der Gamepad API).

`gamepad.Pads(cx)` ist ein verfolgter reaktiver Lesevorgang, der Scopes neu rendert, wenn Controller verbunden oder getrennt werden, ohne bei Änderungen von Tasten oder Sticks neu zu rendern. Jedes `gamepad.Pad` stellt seine `Family` bereit (`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo` oder `FamilyGeneric`, auch über `gamepad.DetectFamily` klassifiziert), USB-`VendorID` und `ProductID`, wo die Plattform sie meldet, und `CanRumble` für die Unterstützung von Vibrationsmotoren. Innerhalb einer `RequestAnimationFrame`-Schleife gibt `gamepad.State(cx, id)` die Tasten des Controllers (`[0, 1]`, mit `Pad.Pressed` true bei `>= 0.5`) und Achsen (`[-1, 1]`, negativ links/oben und positiv rechts/unten) zurück, einmal pro Display-Frame als Momentaufnahme erfasst.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` steuert die niederfrequenten (schweren/linken) und hochfrequenten (leichten/rechten) Vibrationsmotoren mit auf `[0, 1]` begrenzten Intensitäten, ersetzt jede laufende Vibration auf diesem Controller und stoppt automatisch nach `duration`, wenn die App in den Hintergrund wechselt oder den Fokus verliert (`cx.Env().Lifecycle() != core.LifecycleActive`), wenn `cx` verworfen wird oder wenn der Controller getrennt wird. `gamepad.StopRumble(cx, id)` stoppt die Vibration vorzeitig; Controller mit `CanRumble == false` ignorieren Vibrationsaufrufe sauber.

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

Rufen Sie `gamepad.EnableFocusNavigation(cx)` auf, um die Navigation zwischen nativen Fokus-Stopps mit einem Controller zu aktivieren (Steuerkreuz und linker Stick bewegen den Fokus, `ButtonSouth` aktiviert das fokussierte Steuerelement und `ButtonEast` löst Zurück aus). Aktive Gameplay-Views rufen `gamepad.CaptureInput(cx)` auf, um die Fokusnavigation zu pausieren, solange sie eingehängt sind.

## Spieledienste

Das Paket `gameservices` stellt eine anbieterneutrale API für die Spieleranmeldung, Erfolge, Bestenlisten und native Game-Center-/Play-Games-Overlays bereit, wo `cx.Env().CanUseGameServices()` true ist. Jeder Callback läuft auf der Goroutine der Engine, sodass er Signals direkt setzen kann, ohne Frames zu blockieren.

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

`gameservices.ReportAchievement` begrenzt den Fortschritt auf `0..100` (`100` schaltet den Erfolg frei). `gameservices.LoadScores` liest gerankte `gameservices.ScoreEntry`-Zeilen für `Global` oder `Friends` über `AllTime`, `Week` oder `Today`, und `gameservices.ShowAchievements` und `gameservices.ShowLeaderboard` öffnen die nativen Overlays der Plattform. macOS, iOS und tvOS erreichen GameKit über purego; Android wird Play Games Services über einen Java-Laufzeit-Hook erreichen, der noch nicht in der Laufzeit enthalten ist, daher meldet es vorerst `CanUseGameServices() == false`; Windows, Linux, das Web, watchOS und Miniprogramme melden `CanUseGameServices() == false` und antworten mit `gameservices.ErrUnsupported`.

In Tests aktivieren Sie Spieledienste mit `nsgotest.Environment(core.Environment{CanUseGameServices: true})` und steuern die isolierte Attrappe jeder App mit `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements` und `App.GameServicesShownLeaderboards`.
