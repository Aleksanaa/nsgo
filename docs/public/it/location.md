---
title: Posizione e movimento
description: Leggere posizione e movimento, contare i passi, sorvegliare regioni e registrare il movimento in background.
group: Funzionalità di piattaforma
order: 70
---

`cx.Locate` ottiene una posizione, `cx.WatchLocation` trasmette un flusso di posizioni e `cx.WatchMotion` trasmette un flusso di campioni di accelerometro, giroscopio, magnetometro e movimento del dispositivo combinato. Ciascuno restituisce uno `*core.SensorStream` il cui `Stop` lo annulla, come fa la fine dello scope che lo ha avviato; i callback vengono eseguiti sulla goroutine del motore. I permessi sono `core.PermissionLocation`, `PermissionBackgroundLocation` e `PermissionMotion` ([permessi](permissions.md)): avviare un flusso non chiede mai nulla, e un flusso senza il suo permesso fallisce con `core.SensorNotAllowed`.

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

`Locate` attende una nuova posizione, 30 secondi per impostazione predefinita (`Timeout`); solo `MaxAge` gli permette di prenderne una in cache, che lo segnala con `Cached` e `Age`. `Approximate` indica una posizione che l'utente ha consentito solo in modo approssimativo; Android aggiorna una posizione del genere al massimo ogni dieci minuti, quindi lì dai a `Locate` un `MaxAge`. Le coordinate sono WGS 84; una misura che manca al provider ha `Valid` false, e `Altitude` è ellissoidale mentre `MSLAltitude` è sopra il livello medio del mare. Il movimento usa gli assi naturali del dispositivo, l'accelerazione in m/s² (+9.81 su z a faccia in su), la rotazione in rad/s e il campo magnetico in µT, ogni 20 ms per impostazione predefinita, entro 10 ms–1 s. Sotto carico un flusso mantiene il campione più recente per sensore e conta quelli sostituiti in `Dropped`.

I flussi proseguono mentre l'app è inattiva e si mettono in pausa in background, contrassegnando con `Gap` il primo campione successivo; un `Locate` in sospeso mantiene il resto del suo timeout. `LocationOptions.Background` mantiene attivo un flusso di posizione in background sotto `PermissionBackgroundLocation`: le app Apple aggiungono la modalità in background `location`, e su Android un servizio in primo piano mostra una notifica con `NotificationTitle` e `NotificationBody` e mantiene l'app in esecuzione dopo la fine della sua activity. Niente riavvia un processo che il sistema ha terminato.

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

iOS e watchOS forniscono posizione e movimento, macOS la posizione, tvOS una posizione alla volta e Android entrambi tramite i provider propri del framework. Linux ottiene posizioni e flussi da GeoClue 2 sul bus di sistema, il cui agente interpella l'utente quando inizia la prima richiesta dell'app; poiché a GeoClue non si può chiedere senza mostrare una richiesta, il permesso risulta non ancora richiesto finché l'app non lo ha chiesto in quell'esecuzione, e la posizione in background non è disponibile. Windows le ottiene dal `Geolocator` di WinRT; il permesso risulta negato mentre la posizione è disattivata per l'app, concesso una volta che l'app lo ha chiesto in quell'esecuzione ed è stata autorizzata, e altrimenti non ancora richiesto, e anche lì la posizione in background non è disponibile. Un browser in contesto sicuro fornisce posizioni di geolocalizzazione e, su mobile, letture di accelerometro, giroscopio e movimento combinato. Chiama `cx.RequestPermission(core.PermissionMotion, done)` da un handler di pressione su Safari. Il browser riporta la posizione come non disponibile senza `navigator.geolocation`, e il movimento come non disponibile sui desktop e per i flussi del magnetometro.

## Fitness, regioni e movimento a durata limitata

`cx.WatchSteps`, `cx.WatchActivity` e `cx.WatchPressure` restituiscono flussi legati allo scope. Chiedi `core.PermissionActivityRecognition` prima di passi e attività, e prima della pressione su Apple. Apple fornisce tutti e tre tramite Core Motion; Android fornisce i contapassi e la pressione, e riporta come non disponibile la classificazione dell'attività. I conteggi appartengono alla finestra `Since` del campione; le finestre riprese portano `Gap`. La pressione è in pascal, con un'altitudine relativa facoltativa in metri. Distanze, piani e altitudine mancanti hanno `Valid` false.

`cx.WatchGeofences` accetta delle `core.GeofenceOptions` con da uno a venti cerchi `GeofenceRegion` distinti (coordinate WGS 84 e raggio in metri). Riporta `GeofenceInside`, `GeofenceOutside` o `GeofenceUnknown` per ogni regione. `Background` richiede l'accesso e le dichiarazioni per la posizione in background e l'autorizzazione Sempre di Apple; Android richiede anche un titolo per la notifica. L'arresto o l'eliminazione rimuove le sue registrazioni; nessuna sottoscrizione sopravvive alla morte del processo.

`cx.RequestPreciseLocation("route", done)` chiede esplicitamente l'autorizzazione alla posizione precisa e risponde con un booleano, mai con una posizione. In `apple.info`, dichiara `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}`. Android richiede sia il permesso approssimativo sia quello preciso. Una risposta false può lasciare autorizzata la posizione approssimativa.

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` richiede un flusso dal vivo di durata finita. Richiede `AccessMotion` e `AccessBackgroundMotion`. iOS può far scadere prima la sua concessione di esecuzione. Le app Android impostano `android.background_motion: true` e dichiarano `FOREGROUND_SERVICE`; il servizio non persistente si ferma entro tre minuti anche se la durata richiesta è maggiore. La durata o la scadenza imposta dal sistema operativo riportano `SensorTimedOut`. L'arresto o l'eliminazione termina il provider e la concessione; nulla viene registrato dopo la terminazione. Gli altri target riportano l'indisponibilità.

I test headless forniscono dati con `FeedSteps`, `FeedActivity`, `FeedPressure` e `FeedGeofence`, e impostano `PreciseLocationAnswer` per le richieste di precisione. Il comportamento reale di fitness, il risveglio per regione e il comportamento in background sospeso richiedono ancora un collaudo su dispositivo.
