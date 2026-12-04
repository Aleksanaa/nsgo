---
title: Netzwerk
description: Dem Netzwerkzustand folgen, Daten abseits der Haupt-Goroutine laden, lokale Dienste finden und im Hintergrund herunterladen.
group: Plattformfunktionen
order: 68
---

`cx.Env().Network()` meldet, ob das System eine nutzbare Route hat (`Online`) und ob es diese Route als getaktet oder teuer betrachtet (`Expensive`). Bindings folgen ihm wie jedem anderen Umgebungswert. `cx.OnNetworkChange(func(core.Network))` ruft den Handler bei jeder Änderung auf der Goroutine der Engine auf, solange sein Scope lebt. Die Route des Systems sagt nichts darüber aus, ob ein bestimmter Server antwortet. Ein Ziel, das die Konnektivität nicht melden kann, gilt standardmäßig als online, und unbekannte Kosten gelten standardmäßig als false.

Setzen Sie `core.Environment{Network: &core.Network{Online: false}}` über `nsgotest.Environment` oder `App.SetEnvironment`, um das Offline-Verhalten zu testen.

Gos eigenes `net/http` stellt Anfragen auf jedem Ziel, mit den TLS- und Proxy-Einstellungen des Systems. Signals gehören zur Goroutine der Engine, also erreicht eine Antwort von einer anderen Goroutine sie über `cx.Post`.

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

`cx.Post` führt seine Funktion auf der Goroutine des Graphen aus, wo Signals gesetzt werden dürfen. Unter Android fordert das Manifest die Internetberechtigung an, und Bild-Downloads werden auf der Festplatte zwischengespeichert.

`core.NewResource` tut dasselbe für einen Wert, der aus einer Quelle geladen wird. Sein Fetcher läuft auf einer eigenen Goroutine und lädt erneut, wenn sich die Quelle ändert:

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

`items.Get()`, `items.Err()` und `items.Loading()` sind Signals, denen Bindings folgen. Eine neue Abfrage bricht die noch laufende Anfrage über `ctx` ab, sodass eine späte Antwort niemals eine neuere ersetzt. `items.Refetch()` versucht es erneut und behält die letzte Liste, während geladen wird, und `items.Mutate` setzt sofort einen Wert für eine optimistische Aktualisierung.

`core.Suspense` zeigt einen Platzhalter, während die Ressourcen, die sein Inhalt liest, ihren ersten Wert laden, sodass ein Bildschirm kein eigenes Lade-Flag braucht:

```go
core.Suspense{
	Content:  func(cx *core.Scope) core.Node { return itemList(cx, items) },
	Fallback: func(*core.Scope) core.Node { return ui.Spinner{Label: "Loading"} },
}
```

Der Inhalt bleibt eingehängt, aber verborgen, während er wartet, sodass er sofort erscheint, wenn die Werte eintreffen. Ein erneutes Laden lässt ihn mit dem letzten Wert sichtbar.

## Lokale Dienste entdecken

Unter macOS, iOS, Android, Windows und Linux veröffentlicht `cx.AdvertiseService` einen lauschenden Port und TXT-Attribute. `cx.BrowseServices` meldet aufgelöste Dienste mit ihrem Host, Port und ihren TXT-Attributen. `Host` kann ein DNS-Hostname oder eine IP-Adresse sein. Wenn ein Dienst verschwindet, erhält der Callback ihn erneut mit gesetztem `Removed`. Prüfen Sie `cx.Env().CanDiscoverServices()` auf Plattformunterstützung. Beide Aufrufe geben eine Stopp-Funktion zurück und enden, wenn ihr Scope verworfen wird. Ein Plattformfehler wird asynchron auf der Goroutine der Engine gemeldet. Linux verwendet Avahi und meldet einen Fehler, wenn der Daemon nicht verfügbar ist.

Für Bonjour auf Apple-Plattformen deklarieren Sie die Diensttypen und erklären den Zugriff auf das lokale Netzwerk in `nsgo.yaml`. Das System verwaltet die Berechtigungsabfrage und merkt sich die Entscheidung des Benutzers.

```yaml
apple:
  info:
    NSLocalNetworkUsageDescription: Finds nearby devices to sync with.
    NSBonjourServices:
      - _example._tcp
```

Android verwendet `NsdManager`. Android 12 und früher sowie Android 13 vor T Extensions 7 benötigen `CHANGE_WIFI_MULTICAST_STATE` für die WLAN-Erkennung. Eigenständige Builds deklarieren diese Berechtigung. Wenn Sie NSGo in einen Android-Host einbetten, fügen Sie sie für diese Geräte dem Manifest des Hosts hinzu. Veröffentlichte TXT-Werte müssen auf Geräten ohne Androids Raw-TXT-API (API 37 oder T Extensions 22) gültiges UTF-8 sein. Das Durchsuchen bewahrt rohe TXT-Werte. Wenn ein Android-Host API 37 oder höher anvisiert, muss er unter Android 17 oder höher `ACCESS_LOCAL_NETWORK` deklarieren und anfordern.

Verwenden Sie `nsgotest.LocalServices`, um in einem Headless-Test Suchergebnisse bereitzustellen.

## Hintergrund-Downloads

Verwenden Sie `cx.Download` und `cx.OnDownloadUpdate` in eigenständigen iOS- und macOS-Apps sowie unter Android. Eingebettete Apple-Views haben keinen Übertragungs-Host. Android-Apps aktivieren `android.background_downloads: true` in `nsgo.yaml`. Starten Sie einen Download aus einer Benutzeraktion heraus, während die App sichtbar ist. Verwenden Sie ein absolutes Ziel mit einem vorhandenen übergeordneten Verzeichnis, in das die App schreiben kann.

```go
cx.OnDownloadUpdate(func(p core.DownloadProgress) {
    progress.Set(p)
})
task, err := cx.Download(core.DownloadRequest{URL: url}, path, core.DownloadOptions{
    CertificatePEM: serverCertificate,
})
```

Die Übertragung verwendet GET und akzeptiert optionale Anfrage-Header. Sie verwendet den normalen HTTPS-Vertrauensspeicher, sofern `CertificatePEM` nicht das Leaf-Zertifikat des Servers pinnt. Das Pinning verlangt außerdem einen passenden Hostnamen und ein gültiges Zertifikat. Verwenden Sie die endgültige URL, da der Dienst eine erfolgreiche Antwort von dieser URL verlangt.

Unter Apple benötigt ein selbstsigniertes Zertifikat unter einem öffentlichen Hostnamen eine App-Transport-Security-Ausnahme für diesen Host in `apple.info`. Die Übertragung prüft dennoch das genaue Zertifikats-Pinning, den Hostnamen und die Gültigkeit. Eine Verbindung zu einem lokalen NAS benötigt außerdem eine `NSLocalNetworkUsageDescription`, die den Zugriff erklärt, und unqualifizierte oder `.local`-Hosts verwenden `NSAllowsLocalNetworking`. [Apples ATS-Einstellungen](https://developer.apple.com/documentation/security/preventing-insecure-network-connections)

```yaml
apple:
  info:
    NSAppTransportSecurity:
      NSExceptionDomains:
        files.example.com:
          NSExceptionAllowsInsecureHTTPLoads: true
```

Der Android-Vordergrunddienst läuft weiter, nachdem die Activity den Bildschirm verlassen hat. Er zeigt eine Fortschrittsbenachrichtigung an, vorbehaltlich der Benachrichtigungsberechtigung von Android. Der Fortschritt verwendet Byte-Zählungen und setzt `Total` auf -1, bis er bekannt ist. Bei Erfolg wird das Ziel atomar ersetzt. `task.Pause()` behält die Teildatei, `task.Resume()` verwendet einen HTTP-Range, wenn der Server einen Validator liefert, und `task.Cancel()` entfernt die Teildatei.

iOS verwendet eine Hintergrund-URLSession des Systems, die Übertragungen fortsetzt, während die App angehalten ist. Die App verbindet ihre Sitzung beim Start erneut und veröffentlicht Dateien, bevor sie den Abschluss im Hintergrund bestätigt. Übertragungen unter macOS laufen im Prozess. Apple-Plattformen verwenden native Fortsetzungsdaten für pausierte Downloads und halten Anfrage-Metadaten im privaten App-Speicher, bis ein Endergebnis gespeichert ist. Ein Server, der nicht fortsetzen kann, startet die Übertragung neu.

Registrieren Sie `OnDownloadUpdate` beim Start der App erneut, um aktive Aufgaben und gespeicherte Ergebnisse zu sehen. Verwenden Sie `p.Task.Forget()`, nachdem Sie ein Endergebnis verarbeitet haben. Android kann den Dienst stoppen, zum Beispiel wenn seine Übertragungszeit im Vordergrund abläuft. Die App erhält dann `DownloadInterrupted`. Unter Windows, Linux, tvOS, watchOS und im Web gibt `Download` `ErrDownloadUnavailable` zurück.
