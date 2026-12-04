---
title: Standort und Bewegung
description: Standort und Bewegung lesen, Schritte zählen, Regionen überwachen und Bewegung im Hintergrund aufzeichnen.
group: Plattformfunktionen
order: 70
---

`cx.Locate` ermittelt eine Position, `cx.WatchLocation` streamt Positionen, und `cx.WatchMotion` streamt Samples von Beschleunigungssensor, Gyroskop, Magnetometer und fusionierter Gerätebewegung. Jedes gibt einen `*core.SensorStream` zurück, dessen `Stop` ihn abbricht, ebenso wie das Ende des Scopes, der ihn gestartet hat; Callbacks laufen auf der Goroutine der Engine. Die Berechtigungen sind `core.PermissionLocation`, `PermissionBackgroundLocation` und `PermissionMotion` ([Berechtigungen](permissions.md)): Das Starten eines Streams fragt nie, und einer ohne seine Berechtigung schlägt mit `core.SensorNotAllowed` fehl.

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

`Locate` wartet auf eine neue Position, standardmäßig 30 Sekunden (`Timeout`); nur `MaxAge` lässt es eine zwischengespeicherte nehmen, die das mit `Cached` und `Age` angibt. `Approximate` kennzeichnet eine Position, die der Benutzer nur ungefähr erlaubt hat; Android aktualisiert eine solche Position höchstens alle zehn Minuten, also geben Sie `Locate` dort ein `MaxAge` dafür. Koordinaten sind WGS 84; eine Messung, die dem Anbieter fehlt, hat `Valid` false, und `Altitude` ist ellipsoidisch, während `MSLAltitude` über dem mittleren Meeresspiegel liegt. Bewegung verwendet die natürlichen Achsen des Geräts, Beschleunigung in m/s² (+9,81 auf z, wenn es mit der Vorderseite nach oben liegt), Rotation in rad/s und das Magnetfeld in µT, standardmäßig alle 20 ms, begrenzt auf 10 ms–1 s. Unter Last behält ein Stream das neueste Sample pro Sensor und zählt die ersetzten in `Dropped`.

Streams laufen weiter, während die App inaktiv ist, und pausieren im Hintergrund, wobei das erste Sample danach mit `Gap` gekennzeichnet wird; ein ausstehendes `Locate` behält den Rest seines Timeouts. `LocationOptions.Background` hält einen Standort-Stream im Hintergrund unter `PermissionBackgroundLocation` am Laufen: Apple-Apps fügen den Hintergrundmodus `location` hinzu, und unter Android zeigt ein Vordergrunddienst eine Benachrichtigung mit `NotificationTitle` und `NotificationBody` und hält die App am Laufen, nachdem ihre Activity endet. Nichts startet einen Prozess, den das System beendet hat.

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

iOS und watchOS liefern Standort und Bewegung, macOS den Standort, tvOS jeweils eine Position und Android beides über die eigenen Anbieter des Frameworks. Linux erhält Positionen und Streams von GeoClue 2 auf dem Systembus, dessen Agent den Benutzer fragt, wenn die erste Anfrage der App startet; da GeoClue nicht ohne Abfrage gefragt werden kann, gilt die Berechtigung als nicht angefragt, bis die App in diesem Lauf gefragt hat, und Standort im Hintergrund ist nicht verfügbar. Windows erhält sie vom `Geolocator` von WinRT; die Berechtigung gilt als verweigert, solange der Standort für die App ausgeschaltet ist, als gewährt, sobald die App in diesem Lauf gefragt hat und es ihr erlaubt wurde, und andernfalls als nicht angefragt, und Standort im Hintergrund ist dort ebenfalls nicht verfügbar. Ein sicherer Browser liefert Geolocation-Positionen und auf Mobilgeräten Messwerte von Beschleunigungssensor, Gyroskop und fusionierter Bewegung. Rufen Sie `cx.RequestPermission(core.PermissionMotion, done)` unter Safari aus einem Press-Handler auf. Der Browser meldet den Standort ohne `navigator.geolocation` als nicht verfügbar, Bewegung auf Desktops und für Magnetometer-Streams als nicht verfügbar.

## Fitness, Regionen und begrenzte Bewegung

`cx.WatchSteps`, `cx.WatchActivity` und `cx.WatchPressure` geben Streams zurück, die an einen Scope gebunden sind. Fragen Sie vor Schritten/Aktivität nach `core.PermissionActivityRecognition`, und unter Apple auch vor dem Luftdruck. Apple liefert alle drei über Core Motion; Android liefert Schrittzähler und Luftdruck und meldet die Aktivitätsklassifizierung als nicht verfügbar. Zählungen gehören zum `Since`-Fenster des Samples; fortgesetzte Fenster tragen `Gap`. Der Luftdruck ist in Pascal angegeben, mit optionaler relativer Höhe in Metern. Fehlende Distanzen, Stockwerke und Höhen haben `Valid` false.

`cx.WatchGeofences` nimmt `core.GeofenceOptions` mit ein bis zwanzig unterschiedlichen `GeofenceRegion`-Kreisen (WGS-84-Koordinaten und Radius in Metern). Es meldet pro Region `GeofenceInside`, `GeofenceOutside` oder `GeofenceUnknown`. `Background` erfordert Zugriff/Deklarationen für Standort im Hintergrund und Apples Autorisierung „Immer“; Android benötigt außerdem einen Benachrichtigungstitel. Stoppen oder Verwerfen entfernt seine Registrierungen; kein Abonnement überlebt das Ende des Prozesses.

`cx.RequestPreciseLocation("route", done)` fragt ausdrücklich nach einer Autorisierung für den genauen Standort und antwortet mit einem booleschen Wert, niemals mit einer Position. Deklarieren Sie in `apple.info` `NSLocationTemporaryUsageDescriptionDictionary: {route: Explains why this feature needs precision.}`. Android benötigt sowohl die ungefähre als auch die genaue Berechtigung. Eine Antwort false kann den ungefähren Standort weiterhin autorisiert lassen.

`cx.WatchBackgroundMotion(core.BackgroundMotionOptions{Motion: core.MotionOptions{}, Duration: 20 * time.Second, NotificationTitle: "Recording motion"}, sample, failed)` fordert einen endlichen Live-Stream an. Es benötigt `AccessMotion` und `AccessBackgroundMotion`. iOS kann seine Ausführungsfreigabe früher ablaufen lassen. Android-Apps setzen `android.background_motion: true` und deklarieren `FOREGROUND_SERVICE`; der nicht persistente Dienst stoppt innerhalb von drei Minuten, selbst wenn die angeforderte Dauer länger ist. Das Ende der Dauer oder ein Ablauf durch das Betriebssystem meldet `SensorTimedOut`. Stoppen/Verwerfen beendet den Anbieter und die Freigabe; nach der Beendigung wird nichts aufgezeichnet. Andere Ziele melden nicht verfügbar.

Headless-Tests speisen `FeedSteps`, `FeedActivity`, `FeedPressure` und `FeedGeofence` ein und setzen `PreciseLocationAnswer` für Genauigkeitsanfragen. Physisches Fitness-Verhalten, das Aufwecken durch Regionen und das Verhalten im angehaltenen Hintergrund benötigen weiterhin eine Abnahme auf Geräten.
