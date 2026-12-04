---
title: Giochi
description: Segnare un’app come gioco, leggere i controller e usare Game Center e i servizi di Play Giochi.
group: Funzionalità di piattaforma
order: 72
---

Imposta `game: true` in `nsgo.yaml` per un gioco. Android classifica l'app come gioco e usa le ottimizzazioni della modalità Game Mode di sistema. macOS e iOS attivano la Game Mode, macOS imposta come predefinita la categoria Giochi e Linux aggiunge `Game` alla voce desktop. Un valore esplicito di `macos.category` o la chiave Game Mode in `apple.info` ha la precedenza.

Imposta `gamepad: true` quando la tua app gestisce un gamepad hardware. Android dichiara sia il gamepad sia il touchscreen come opzionali. macOS, iOS e tvOS dichiarano il profilo Extended Gamepad, e tvOS anche il Micro Gamepad del Siri Remote, con precedenza alle chiavi dei controller in `apple.info`.

## Gamepad

Il package `gamepad` legge i controller di gioco collegati nel layout W3C Standard Gamepad (da `ButtonSouth`/`ButtonA` a `ButtonHome`, `AxisLeftX`/`AxisLeftY`/`AxisRightX`/`AxisRightY`). `cx.Env().SupportsGamepads()` indica se il target supporta i controller (macOS, iOS, Windows, Linux, Android e browser con la Gamepad API).

`gamepad.Pads(cx)` è una lettura reattiva tracciata che fa rieseguire il rendering degli scope quando i controller si collegano o si scollegano, senza rieseguirlo ai cambiamenti di pulsanti o levette. Ogni `gamepad.Pad` espone la sua `Family` (`FamilyXbox`, `FamilyPlayStation`, `FamilyNintendo` o `FamilyGeneric`, classificata anche tramite `gamepad.DetectFamily`), il `VendorID` e il `ProductID` USB dove la piattaforma li riporta, e `CanRumble` per il supporto dei motori aptici. All'interno di un ciclo `RequestAnimationFrame`, `gamepad.State(cx, id)` restituisce i pulsanti del controller (`[0, 1]`, con `Pad.Pressed` true a `>= 0.5`) e gli assi (`[-1, 1]`, negativi a sinistra/in alto e positivi a destra/in basso) fotografati una volta per frame dello schermo.

`gamepad.Rumble(cx, id, lowFreq, highFreq, duration)` aziona i motori di vibrazione a bassa frequenza (pesante/sinistro) e ad alta frequenza (leggero/destro) con intensità limitate a `[0, 1]`, sostituendo qualsiasi vibrazione in corso su quel controller e fermandosi automaticamente dopo `duration`, quando l'app va in background o perde il focus (`cx.Env().Lifecycle() != core.LifecycleActive`), quando `cx` viene eliminato o quando il controller si scollega. `gamepad.StopRumble(cx, id)` interrompe la vibrazione in anticipo; i controller con `CanRumble == false` ignorano senza problemi le chiamate di vibrazione.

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

Chiama `gamepad.EnableFocusNavigation(cx)` per abilitare la navigazione tra le tappe del focus nativo con un controller (il D-pad e la levetta sinistra spostano il focus, `ButtonSouth` attiva il controllo con il focus e `ButtonEast` attiva Indietro). Le viste di gioco attive chiamano `gamepad.CaptureInput(cx)` per sospendere la navigazione del focus finché sono montate.

## Servizi di gioco

Il package `gameservices` fornisce un'API indipendente dal provider per l'accesso del giocatore, gli obiettivi, le classifiche e gli overlay nativi di Game Center / Play Games dove `cx.Env().CanUseGameServices()` è true. Ogni callback viene eseguito sulla goroutine del motore, quindi può impostare direttamente i segnali senza bloccare i frame.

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

`gameservices.ReportAchievement` limita l'avanzamento a `0..100` (`100` sblocca l'obiettivo). `gameservices.LoadScores` legge le righe classificate `gameservices.ScoreEntry` per `Global` o `Friends` su `AllTime`, `Week` o `Today`, e `gameservices.ShowAchievements` e `gameservices.ShowLeaderboard` aprono gli overlay nativi della piattaforma. macOS, iOS e tvOS raggiungono GameKit tramite purego; Android raggiungerà Play Games Services tramite un hook del runtime Java che non è ancora presente nel runtime, quindi per ora riporta `CanUseGameServices() == false`; Windows, Linux, il web, watchOS e i mini programmi riportano `CanUseGameServices() == false` e rispondono `gameservices.ErrUnsupported`.

Nei test, abilita i servizi di gioco con `nsgotest.Environment(core.Environment{CanUseGameServices: true})` e pilota il finto servizio isolato di ogni app con `App.SetGameServicesPlayer`, `App.SetGameServicesFriends`, `App.SeedLeaderboardScores`, `App.SetGameServicesError`, `App.GameServicesAchievements`, `App.GameServicesScores`, `App.GameServicesShownAchievements` e `App.GameServicesShownLeaderboards`.
