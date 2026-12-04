---
title: Dateien und Speicher
description: Fotos und Dateien auswählen und speichern, mitgelieferte Assets lesen, Einstellungen und Daten speichern, über die Cloud synchronisieren und Geheimnisse aufbewahren.
group: Plattformfunktionen
order: 67
---

## Fotos und Dateien

`cx.PickImages` zeigt die Fotoauswahl des Systems und antwortet mit `core.PickedFile`s, deren Bytes, Namen, Typ und Pixelgröße die App liest. `cx.TakePhoto` zeigt die Kamera, wo die Plattform eine hat; `cx.Env().CanTakePhoto` sagt, ob das der Fall ist. Unter macOS, Windows und Linux zeigt es die Kameravorschau des Scanners mit einem Button „Foto aufnehmen“. `cx.ScanCode` öffnet eine Kameravorschau und antwortet mit dem ersten Code, den es liest, einem QR-Code, sofern `ScanOptions.Kinds` nicht nach anderen fragt, oder mit nil, wenn der Benutzer sie schließt; `cx.Env().CanScanCode` sagt, ob die Plattform einen Scanner hat: auf macOS-, iOS- und Android-Geräten mit Kamera, auf Windows-Rechnern mit einer Kamera, auf Linux-Desktops mit dem Camera-Portal und GStreamer `pipewiresrc` sowie in Browsern mit `getUserMedia` und `BarcodeDetector`. macOS zeigt ein Sheet, wenn das anfordernde Fenster sichtbar ist, Windows und Linux einen modalen Dialog über dem Fenster und das Web ein Overlay über der Seite. Tragen Sie `NSCameraUsageDescription` für macOS und iOS in `apple.info` ein und `CAMERA` für Android in `android.permissions`. Android, Windows und Linux lesen jede Art außer PDF417. Behandeln Sie den Text des Codes als nicht vertrauenswürdige Eingabe.

Unter tvOS antwortet `PickImages` ohne Bilder und `TakePhoto` gibt `core.ErrNoCamera` zurück; NSGo stellt die Continuity-Kamera-Auswahl nicht bereit.

In Tests erhalten `nsgotest.App.PickImages`, `nsgotest.App.TakePhoto` und `nsgotest.App.ScanCode` `nsgotest.ImagePick`-Datensätze für Auswahlen und Aufnahmen sowie `nsgotest.CodeScan`-Datensätze für Scans und antworten anstelle der System-UI. Die Hooks funktionieren headless und unter unterstützten `nsgo test -target`-Hosts. `nsgotest.Environment(core.Environment{Camera: true, ScanCode: true})` gibt einem Ziel ohne Kamera eine.

```go
cx.PickImages(core.PickOptions{Limit: 1, MaxDimension: 2048}, func(files []core.PickedFile) {
	if len(files) == 1 {
		avatar.Set(files[0].Data)
	}
})
```

`cx.PickFiles` wählt Dateien beliebigen Typs, `cx.PickDirectories` wählt Ordner als `fs.FS`, und `cx.SaveFile` speichert eine Datei oder Bytes über den Speichern-Dialog des Systems. Beide Auswahldialoge nehmen einen `Title`, eine `Button`-Beschriftung und einen `Start`-Ordner, und `PickFilesOptions.TypesName` benennt das Typmenü, sodass eine App sie in ihrer eigenen Sprache anzeigen kann; das sind Hinweise, denen macOS, Windows und Linux folgen, iOS nur für `Start` und Android und das Web überhaupt nicht. `cx.PickScreenColor` wählt eine Farbe an beliebiger Stelle auf dem Bildschirm, wo `cx.Env().CanPickScreenColor()` true ist: unter macOS, Windows, Linux mit dem Screenshot-Portal des Desktops und in Browsern mit `EyeDropper`.

Setzen Sie `core.SaveOptions.Start` auf einen vorhandenen absoluten Ordner, um den Speichern-Dialog unter macOS, Windows, Linux und iOS dort zu öffnen. Bei einem leeren oder unbrauchbaren Hinweis oder auf anderen Zielen wählt das System den Ordner.

Setzen Sie `core.SaveOptions.Accept`, um das gewählte Ziel vor dem Schreiben zu prüfen. Es läuft auf der Goroutine der Engine. Gibt es einen Fehler zurück, bleibt das Ziel unberührt. Unter macOS, Windows und im prozessinternen GTK-Auswahldialog unter Linux zeigt der Dialog den Grund an und lässt den Benutzer einen anderen Pfad wählen. Ein Abbruch nach einer Ablehnung meldet `saved == false`, den abgelehnten Pfad und den Fehler. Unter Android und im Linux-Desktop-Portal schließt eine Ablehnung das Speichern mit diesem Ergebnis ab. Android lässt den Benutzer einen Ordner wählen und liefert eine Baum-URI mit dem angeforderten Dateinamen als Abfrageparameter `name`. Es erstellt das Dokument nach der Zustimmung und meldet bei Erfolg die URI des neuen Dokuments. Die Plattform bricht das Schreiben ab, wenn die Prüfung nicht innerhalb von fünf Sekunden antwortet. iOS und HarmonyOS melden einen Fehler für Speichervorgänge, die eine Prüfung erfordern. Das Web hat keinen Zielpfad und verwendet seinen gewöhnlichen Speicherablauf.

In Headless-Tests erhalten `App.PickFiles`, `App.PickDirectories` und `App.SaveFile` `nsgotest.FilePick`-, `nsgotest.DirectoryPick`- und `nsgotest.FileSave`-Datensätze. Dieselben Datensätze stehen in `app.FilePicks`, `app.DirectoryPicks` und `app.Saves`.

### Gebündelte Assets

Legen Sie Dateien im Verzeichnis `resources/` der App ab und verwenden Sie `cx.ReadAsset("asset:maps/level.bin", done)`, um sie aus Go zu lesen. Der Callback erhält `([]byte, error)` nach dem Lesen auf der Goroutine der Engine und wird verworfen, wenn sein Besitzer verschwindet oder erneut ausgeführt wird. Verwenden Sie `errors.Is(err, core.ErrAssetNotFound)`, um fehlende Dateien zu erkennen. Das Lesen lädt die gesamte Datei in den Speicher.

## Speicher

`cx.Storage()` ist der Schlüssel-Wert-Speicher der App, der auf dem Gerät gehalten und von jedem Graphen der App geteilt wird. Lesevorgänge sind synchron, und ein Lesevorgang innerhalb einer Berechnung abonniert diese für Änderungen; `SetItem` gibt jenseits des Kontingents (`core.StorageQuota`, standardmäßig 5 MiB) einen `core.StorageFullError` zurück. Es ist eine einfache Datei, die jedes Programm des Benutzers lesen kann, also bewahren Sie Tokens und Passwörter stattdessen in [Geheimnissen](#geheimnisse) auf.

`cx.Store()` gibt den zugrunde liegenden Speicher zurück, für einen Host, der mit `core.RootOptions.Storage` eine weitere Root erstellt, etwa einen, der ein Plugin auf einer eigenen Goroutine ausführt: Beide Roots teilen dann die Einträge der App und das, was auf dem Gerät gehalten wird. Es ist der gesamte Speicher, nicht die Partition, die `cx.ProvideStorage` Code gibt, den die App nicht geschrieben hat.

Ein Host, der seine eigene Persistenz bereitstellt, ruft `core.NewStore(backend)` mit einem `core.StorageBackend` auf: `Load() (map[string]string, error)` lädt einmal, und `Write(core.StorageChange)` erhält Änderungen der Reihe nach. Unterscheiden Sie nach `change.Op` (`core.StorageSet`, `core.StorageRemove`, `core.StorageClear`) und verwenden Sie `change.Key` und `change.Value`. Übergeben Sie `nil` für einen Speicher, der nur im Arbeitsspeicher gehalten wird.

```go
store := cx.Storage()
if tab, ok := store.GetItem("tab"); ok {
	selected.Set(tab)
}
store.SetItem("tab", "library")
```

`store.Keys()` listet die Schlüssel auf, `RemoveItem` löscht einen, und `Clear` leert den Speicher. `cx.DataDir()` und `cx.CacheDir()` liefern die Ordner der App für Dateien, für die der Schlüssel-Wert-Speicher zu klein ist; `cx.LogsDir()` liefert das Verzeichnis der Plattform für Logdateien, und ein `Scope.ProvideStorage` gibt einem Teilbaum eine eigene Partition.

Ein iOS App Clip und seine vollständige App teilen sich diese Daten- und Speicherorte, wenn `app_clip` und eine explizite `apple.app_group` konfiguriert sind; ihre Caches bleiben getrennt. Das Aktivieren der Gruppe migriert keine vorhandenen Sandbox-Daten. [App-Clip-Speicher](building/integration.md#app-clips) behandelt Konfiguration und Signierung.

Unter HarmonyOS funktionieren Go-Dateioperationen wie `os.ReadFile`, `os.WriteFile` und `os.Rename` unter diesen Verzeichnissen und `os.TempDir()`. Relative Pfade beginnen im Dateiverzeichnis. Advisory-Dateisperren und symbolische Links sind nicht verfügbar.

### Die Ordner des Benutzers

`desktop.UserDir(cx, desktop.DownloadsDir)` gibt den Pfad eines der Ordner des Benutzers zurück: `DocumentsDir`, `DownloadsDir`, `DesktopDir`, `PicturesDir`, `MusicDir` oder `VideosDir`. Es fragt jedes Mal das System, sodass ein vom Benutzer verschobener Ordner gefunden wird: die Ordner im Home-Verzeichnis unter macOS (`Movies` für Videos), die bekannten Ordner unter Windows einschließlich derer von OneDrive und die XDG-Benutzerverzeichnisse unter Linux. Der Ordner muss noch nicht existieren. Smartphones, das Web und HarmonyOS haben keine solchen Ordner, die eine App über einen Pfad erreicht, ebenso wenig Linux für einen Ordner, den `user-dirs.dirs` auslässt: `UserDir` gibt dann `core.ErrUserDirUnavailable` zurück, und die App fragt den Benutzer stattdessen mit `cx.PickDirectories` oder `cx.SaveFile`.

```go
dir, err := desktop.UserDir(cx, desktop.DownloadsDir)
if err != nil {
	dir = cx.DataDir()
}
```

Tests erhalten nie die Ordner des Benutzers: Jeder ist ein leeres Verzeichnis im temporären Verzeichnis des Tests, und `nsgotest.UserDirs(map[core.StandardDir]string{…})` legt sie fest, wobei ein ausgelassener Ordner nicht verfügbar ist.

### Absturzberichte

Native Release-Builds bewahren Go-Absturz-Traces unter `cx.LogsDir()/crashes` auf. Apple zeichnet nicht abgefangene Objective-C-Ausnahmen auf, Android nicht abgefangene Java-Ausnahmen und Windows SEH-Ausnahmen, die seinen Top-Level-Filter erreichen. Listen Sie ausstehende Berichte beim nächsten Start mit `cx.CrashReports()` auf. Jeder Bericht gibt die Version, den Build und die Plattform an, die ihn erzeugt haben. Rufen Sie `Open()` auf, um den Diagnosetext zu lesen, schließen Sie den Reader und rufen Sie dann `Acknowledge()` auf, um den Bericht zu löschen, sobald die App ihn verarbeitet hat. Führen Sie diese Dateioperationen auf einer Goroutine aus.

## Speicherplatz

`cx.DiskSpace(func(space core.DiskSpace, err error) { … })` fragt das Volume, das `cx.DataDir()` enthält, asynchron ab und ruft auf der Goroutine der Engine zurück. `Total` ist die vom System gemeldete Kapazität, `Available` ist das, was die App für eine vom Benutzer angeforderte Operation nutzen kann, und `Opportunistic` ist das, was sie für Caches und Vorabrufe nutzen kann. Alle drei sind in Bytes angegeben. `Available` schließt Speicher ein, den das System bei Bedarf freigibt, wo es diesen Wert meldet. Plattformen mit nur einem Wert für freien Speicher geben ihn in beiden Feldern zurück. Im Web ist `Total` das geschätzte Speicherkontingent des Browsers für den Origin und `Available` der ungenutzte Anteil. Ist der Dienst nicht verfügbar, gibt es `core.ErrDiskSpaceUnavailable` zurück.

Apple-Builds verlangen, dass `apple.privacy.accessed_apis` in `nsgo.yaml` `NSPrivacyAccessedAPICategoryDiskSpace` deklariert. Deklarieren Sie `E174.1`, um vor dem Schreiben den Speicherplatz zu prüfen oder bei knappem Speicher Dateien freizugeben, mit einer Änderung, die der Benutzer wahrnehmen kann. Deklarieren Sie `85F4.1`, um dem Benutzer den verfügbaren Speicher anzuzeigen. Die App muss Apples Einschränkungen für die Nutzung und Weitergabe der Messwerte einhalten. Ein Build ohne die Kategorie gibt `core.ErrNotDeclared` zurück. [Apples zugelassene Gründe](https://developer.apple.com/documentation/bundleresources/app-privacy-configuration/nsprivacyaccessedapitypes/nsprivacyaccessedapitype)

Legen Sie die Antwort eines Tests mit `nsgotest.DiskSpace(space, err)` fest.

## Cloud-Speicher

Das Paket `cloud` synchronisiert kleine Schlüssel-Wert-Einträge (`cloud.Get`, `cloud.Set`, `cloud.Delete`, `cloud.Keys`) und größere Dateien oder Spielstand-Snapshots (`cloud.ReadFile`, `cloud.WriteFile`, `cloud.DeleteFile`, `cloud.ListFiles`) geräteübergreifend: iCloud Key-Value Store und Ubiquity-Dokumentcontainer unter macOS und iOS sowie Google Play Games Saved Games unter Android.

Jede Operation liefert ihren Callback auf der Goroutine der Engine und überspringt ihn, wenn `cx` verworfen wurde. `cx.Env().CanUseCloudStorage()` meldet, ob Cloud-Speicher verfügbar ist; wenn der Benutzer abgemeldet ist, Entitlements fehlen oder die Plattform kein natives Cloud-Backend hat (Windows, Linux und das Web), gibt jeder Aufruf `cloud.ErrUnavailable` zurück und verwirft Schreibvorgänge niemals stillschweigend.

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

`cloud.WatchChanges` und `cloud.OnConflict` liefern externe Änderungen von mehreren Geräten und Versionskonflikte auf der Goroutine der Engine und räumen sich automatisch auf, wenn `cx` verworfen wird. Das Lesen einer Datei mit Konflikt gibt einen `*cloud.ConflictError` zurück (der zu `errors.Is(err, cloud.ErrConflict)` passt).

Um Apples iCloud-Entitlements in `nsgo build` zu aktivieren, fügen Sie `nsgo.yaml` einen Abschnitt `cloud:` (oder `icloud:`) hinzu:

```yaml
cloud:
  kv_store: true
  containers:
    - iCloud.com.example.myapp
```

Das Signierprofil muss die angeforderten iCloud-Fähigkeiten gewähren. Unter macOS enthalten nur Mac-App-Store-Builds (`sign.macos_profile`) iCloud, da macOS es nur mit einem Provisioning-Profil gewährt; ein Developer-ID-Build lässt es mit einer Warnung weg. Unter Android benötigt Cloud-Speicher das Play Games Services v2 SDK in der App und einen angemeldeten Spieler.

In Desktop-Stores wie Steam synchronisiert Steam Auto-Cloud `cx.DataDir()` direkt, ohne zusätzlichen Code – schreiben Sie lokale Spielstanddateien einfach weiter dorthin und lassen Sie Steam das Verzeichnis synchronisieren.

In Tests gibt `nsgotest` jeder App einen isolierten Cloud-Speicher im Arbeitsspeicher: Schalten Sie die Verfügbarkeit mit `nsgotest.CloudAvailable` oder `app.SetCloudAvailable` um, simulieren Sie externe Aktualisierungen von mehreren Geräten mit `app.SimulateCloudChange` und testen Sie die Konfliktauflösung mit `app.SimulateCloudConflict`.

## Geheimnisse

`cx.Secrets()` ist der sichere Speicher der App für Refresh-Tokens, API-Schlüssel und Passwörter: `Get`, `Set` und `Delete` einer Zeichenkette pro Konto, die die Plattform schützt. Ein fehlendes Konto wird als `("", false, nil)` gelesen, und wo die Plattform keinen sicheren Speicher hat, wie im Web, gibt jeder Aufruf `core.ErrSecretsUnavailable` zurück; NSGo weicht niemals auf einfachen Speicher aus. Das System kann einen Aufruf warten lassen, wie es ein Schlüsselbund tut, der den Benutzer fragt, also rufen Sie sie abseits der Goroutine der Engine auf und reichen Sie das Ergebnis mit `cx.Post` zurück.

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

| Plattform | Wo ein Geheimnis aufbewahrt wird |
| --- | --- |
| macOS | Ein generisches Passwort im Anmelde-Schlüsselbund: `kSecAttrService` ist der Dienst, `kSecAttrAccount` das Konto |
| iOS, tvOS, watchOS | Ein generisches Passwort im Schlüsselbund, auf dieselbe Weise |
| Windows | Eine generische Anmeldeinformation der Anmeldeinformationsverwaltung, deren Ziel `service/account` ist, höchstens 2560 Bytes |
| Linux | Ein Element des Secret Service (GNOME Keyring, KWallet) mit den Attributen `service` und `account`; nicht verfügbar, wo die Sitzung keinen ausführt |
| Android | Verschlüsselt mit einem AES-Schlüssel des Android Keystore, in den privaten Dateien der App, außerhalb von Backups; Lesevorgänge greifen außerdem auf Werte zurück, die `expo-secure-store` in seine `SecureStore`-`SharedPreferences` verschlüsselt hat |
| WeChat-Miniprogramme | Von der Plattform verschlüsselter Speicher (`wx.setStorage` / `wx.getStorage` mit `encrypt: true`, Basisbibliothek 2.21.3+); auf älteren Basisbibliotheken nicht verfügbar |
| Web, andere Miniprogramme | Nicht verfügbar (`core.ErrSecretsUnavailable`): Browser haben keinen vom Betriebssystem geschützten clientseitigen Geheimnisspeicher (bewahren Sie Websitzungen in vom Server gesetzten `HttpOnly`-Cookies auf), und QQ-, Alipay- und Douyin-Miniprogrammen fehlt verschlüsselter Speicher |

Der Dienst ist standardmäßig die ID der App (`core.App().ID`). Eine App, die von einem anderen Framework umsteigt, hält ihre Benutzer angemeldet, indem sie die Elemente benennt, die dieses Framework geschrieben hat: `Service` und auf Apple-Plattformen `AccessGroup` und `Accessible`. Unter Android setzen Sie `Service` auf den `keychainService` von `expo-secure-store` (standardmäßig `"key_v1"`), um Werte zu lesen, die es in `SharedPreferences` verschlüsselt hat; Schreiben oder Löschen entfernt den migrierten Eintrag. Unter iOS lässt `core.SecretAfterFirstUnlock` Hintergrundarbeit ein Element lesen, während das Telefon gesperrt ist, und eine `ThisDeviceOnly`-Zugänglichkeit hält es aus Backups heraus. Unter macOS verschiebt eine `AccessGroup` die Elemente in den Data-Protection-Schlüsselbund, der einen Build benötigt, der von einem Team signiert ist, dessen Entitlement `keychain-access-groups` die Gruppe aufführt, konfiguriert unter `macos.entitlements` in `nsgo.yaml` sowohl für Mac-App-Store- als auch für Developer-ID-Builds.

```go
s := cx.Secrets()
s.Service = "app:no-auth" // the service an earlier build used
s.Accessible = core.SecretAfterFirstUnlockThisDeviceOnly
err := s.Set("refresh-token", token)
```

`nsgotest` hält die Geheimnisse einer App im Arbeitsspeicher, in `App.Secrets`, und `nsgotest.Secrets` startet einen Test mit einigen davon, sodass ein Test niemals den Schlüsselbund des Rechners berührt.
