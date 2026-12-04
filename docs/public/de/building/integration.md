---
title: Systemintegration
description: Beim Anmelden starten, Dokumente und Links öffnen, Freigaben empfangen, QuickLook-Vorschauen und App Clips.
group: Erstellen und veröffentlichen
order: 32
---

## Bei Anmeldung starten

`desktop.SetLaunchAtLogin(cx, on)` registriert die App beim Anmeldemechanismus der Plattform, und `desktop.LaunchAtLogin(cx, done)` liest den Status aus. Ein vom aktuellen Werkzeug gebautes MSIX enthält automatisch eine deaktivierte Startup-Aufgabe; ihre Aktivierung respektiert den Schalter für Autostart-Apps sowie Administratorrichtlinien. Herkömmliche Windows- und Linux-Installationen nutzen ihren Run-Wert bzw. XDG-Autostart-Eintrag. macOS verwendet den nativen Anmeldedienst der gebündelten App.

Flatpak fragt das Background-Portal an, was um Zustimmung bitten kann, ohne Zugriff auf Konfigurationsdateien des Hosts zu gewähren. Ein anschließendes Auslesen wartet auf die native Antwort. Das Portal besitzt keine schreibgeschützte Startup-Abfrage: Flatpak-Lesevorgänge liefern nur die zuletzt bestätigte Antwort in diesem Lauf (`false` vor einer ersten) und können weder eine Änderung außerhalb der App erkennen noch die Einstellung beim nächsten Start wiederherstellen.

Ein extern paketiertes Snap deklariert den Autostart-Dateinamen für seine App:

```yaml
apps:
  app:
    command: bin/app
    autostart: app.desktop
```

NSGo schreibt diesen Dateinamen unter `$SNAP_USER_DATA/.config/autostart`, den `snapd` über den Wrapper der App startet. `desktop.LaunchedAtLogin(cx)` erkennt einen Start bei Anmeldung, noch bevor die App baut – einschließlich einer MSIX-StartupTask-Aktivierung.

## Dateitypen

`file_types` registriert die Dokumente, die eine App öffnet: über Finder, Dock und „Öffnen mit“ unter macOS, über „Öffnen mit“ des Explorers durch den Windows-Installer oder das MSIX unter Windows, über den Desktop-Eintrag der Debian-, Arch-, AppImage- und Flatpak-Pakete unter Linux sowie über „Öffnen in“ unter iOS:

```yaml
file_types:
  - name: Flow File
    extensions: [flow]
    # id: dev.example.hello.flow   # <id>.<first extension> by default; another's ID imports its type
    # icon: assets/Flow.icns       # macOS document icon; or a square PNG
    # role: viewer                 # editor by default
    # conforms: [public.json]      # public.data by default
    # mime: [application/json]     # existing MIME types; otherwise inferred on Linux
```

Der Windows-Installer trägt die App in „Öffnen mit“ ein, ohne die Standardanwendung der nutzenden Person zu überschreiben, und entfernt seine Registrierungen bei Aktualisierung und Deinstallation. Linux bestimmt die MIME-Typen gängiger Dateiendungen anhand einer festen Tabelle und vergibt für eine unbekannte Endung des eigenen Typs der App `application/x-<type id>` samt einer Shared-MIME-Info-Definition. `mime` benennt stattdessen vorhandene Typen; ein importierter Typ, dessen Endung in der Tabelle fehlt, benötigt dies. Das Ausführen eines AppImage registriert nichts: Ein Desktop-Integrationswerkzeug installiert dessen Eintrag und Definitionen.

Die App empfängt die Dateien mit `desktop.OnOpenFiles`, einschließlich eines späteren Windows- oder Linux-Starts während des Betriebs sowie iOS-Szenen-Dokumentöffnungen. Dateien, mit denen die App gestartet wurde, warten auf den ersten Handler:

```go
desktop.OnOpenFiles(cx, func(paths []string) { open(paths[0]) })
```

Unter iOS werden reguläre Dokumente mit ihren Originalnamen in app-eigene temporäre Dateien importiert. File-Provider-Lesevorgänge werden außerhalb des UI-Threads koordiniert, und ihre Security-Scopes enden, bevor der Handler läuft. Verschieben Sie einen Import nach `cx.DataDir()`, um ihn zu behalten; Bearbeitungen betreffen die Kopie. iOS nutzt das Dokument-Icon der App; `icon` gilt unter macOS. App Clips und tvOS-Pakete registrieren keine Dokumenttypen. Dateiöffnungen bleiben von `OnOpenLinks` getrennt.

`desktop.AddRecentFile(cx, path)` merkt ein von der nutzenden Person geöffnetes Dokument vor: im Dock-Menü sowie unter Ablage › Benutzte Dokumente unter macOS, in der Kategorie „Zuletzt verwendet“ der Jump List unter Windows und in den zuletzt verwendeten Dateien des Desktops unter Linux. Eine Auswahl erreicht denselben Handler. `desktop.ClearRecentFiles` löscht die Einträge der App und lässt die Historie anderer Apps zu gemeinsam genutzten Dateien unter Linux unangetastet; Linux respektiert zudem GTKs Verlaufseinstellung.

`desktop.SetDockMenu(cx, items)` setzt Aktionen auf das Icon der App: macOS' Dock-Menü, Windows' Jump-List-Aufgaben und die Quicklist im Ubuntu-Dock, Plasma und Dash to Dock unter Linux, sofern Quicklists unterstützt werden. Linux benötigt einen installierten Desktop-Eintrag passend zur `id` der App und behält Untermenüs, Trennlinien sowie abgehakte und deaktivierte Einträge bei. Das Menü gehört dem Scope, der es gesetzt hat, und der letzte Aufruf über die Fenster der App hinweg ersetzt es.

## Links

`url_schemes` gibt der App eigene Links wie `myapp://settings`, die sie aus einem Browser, einer anderen App, `open`, `start` oder `xdg-open` öffnen. Die macOS-, iOS- und Android-Apps registrieren sie ebenso wie der Windows-Installer, das MSIX-Paket und der Linux-Desktop-Eintrag, den Debian-, Arch-, AppImage- und Flatpak-Pakete mitführen. Eine Deinstallation entfernt sie.

```yaml
url_schemes: [myapp]
# app_links: [links.example.com]  # HTTPS hosts for the full app
```

Die App empfängt sie über `desktop.OnOpenLinks`, auch im laufenden Betrieb: Unter Windows und Linux übergibt ein zweiter Start seinen Link an die laufende App und beendet sich. Ein Link, der die App gestartet hat, wartet auf den ersten Handler. Jede Person kann einen solchen Link schreiben, und unter Windows sowie Linux empfängt der Handler jede URL, mit der die App gestartet wird – prüfen Sie daher das Schema und fragen Sie Nutzende, bevor ein Link etwas verändert:

```go
desktop.OnOpenLinks(cx, func(links []string) { show(links[0]) })
```

Unter iOS und Android empfängt `mobile.OnOpenLinks` Links beim Start und während des Betriebs. Öffnen Sie einen Link mit `xcrun simctl openurl booted myapp://settings` im iOS-Simulator oder `adb shell am start -a android.intent.action.VIEW -d myapp://settings` auf Android. `app.OpenLinks("myapp://settings")` liefert einen im Test zu.

Für universelle Links unter iOS deklarieren Sie explizite HTTPS-Hosts mit `app_links: [links.example.com]`. Jeder Host ist ein DNS-Name ohne Schema, Pfad, Port, IP-Adresse oder Wildcard; Namen werden in Kleinbuchstaben umgewandelt und Duplikate abgelehnt. Das Werkzeug schreibt `applinks:<host>` in das Associated-Domains-Entitlement der vollständigen App, auch bei von Xcode verwalteter Signierung; ein IPA-Profil muss dies autorisieren. App Clips behalten ihre separaten `appclips:`-Einträge aus `app_clip.domains`.

Jeder Host muss eine `apple-app-site-association`-Datei unter `https://<host>/.well-known/apple-app-site-association` ausliefern, die die vollständige App benennt; Paket-Metadaten allein können keinen universellen Link autorisieren. [Apples Anforderungen für Associations](https://developer.apple.com/documentation/xcode/supporting-associated-domains) beschreiben die Server-Einrichtung. Ad-hoc-Simulator-Signaturen lassen eingeschränkte Entwickler-Entitlements weg, sodass ein Delegate-Test keine Server-Zuordnung belegt.

Unter iOS verfolgt `mobile.OpenedURL(cx)` den jüngsten App-Clip-Aufruf, universellen Link oder benutzerdefinierten Schema-Link – einschließlich des Anfangswerts vor dem Einhängen der Wurzel. Die Zustellung eines benutzerdefinierten Schemas erreicht weiterhin `mobile.OnOpenLinks`; der Aufrufwert ist aktuell, wenn dieser Handler läuft. Dateiöffnungen bleiben in `OnOpenFiles` und ersetzen die Aufruf-URL nicht. Unterstützung für Android-/Web-Aufrufe wird separat in #1475 verfolgt.

## Android App Links

`app_links` benennt explizite HTTPS-Hosts, deren Links die vollständige Android-App öffnen:

```yaml
app_links: [example.com, shop.example.com]
```

APK und App Bundle deklarieren für jeden Host einen browsable `ACTION_VIEW`-Filter mit `autoVerify`. Verwenden Sie DNS-Hosts ohne Schema, Pfad, Port, Wildcard oder IP-Adresse. Liefern Sie `https://<host>/.well-known/assetlinks.json` mit der Paket-ID der App und dem Fingerabdruck des Signaturzertifikats aus; Android verifiziert diese Zuordnung, bevor Links an die App geleitet werden. Das Werkzeug veröffentlicht keine Zuordnungsdateien; [Androids Verifizierungsanleitung](https://developer.android.com/training/app-links/verify-applinks) beschreibt deren Einrichtung. Ein eingebetteter Android-Host deklariert seine eigenen Intent-Filter und leitet akzeptierte Links an seine `NsgoView` weiter.

`mobile.OpenedURL(cx)` liest den akzeptierten Aufruf vor dem ersten Wurzel-Render und ändert sich, sobald ein weiterer Link die laufende App öffnet. `mobile.OnOpenLinks` empfängt weiterhin jeden akzeptierten Link. Eine ganzseitige Web-App liest ihre aktuelle Seitenadresse über `mobile.OpenedURL`, einschließlich Browserverlauf und Hash-Änderungen; eine in eine andere Seite eingebettete App liest keine Adresse der umgebenden Seite. Verwenden Sie [`cx.AppURL`](../addresses.md), wenn die App ihre Adresse auch selbst schreibt.

## Eingehende Freigaben unter Android

Wählen Sie die MIME-Typen aus, die die App über das Android-Teilen-Menü entgegennimmt:

```yaml
android:
  share_types: [text/plain, 'image/*', application/pdf]
```

APK- und App-Bundle-Builds registrieren diese Typen sowohl für einzelne als auch für mehrere Elemente. Registrieren Sie [`mobile.OnShared`](../services.md#links-und-dateien-öffnen), um jede Freigabe zu empfangen.

Für eine Web-App mit pfadbasierten Adressen setzen Sie `web.base` auf ihr Bereitstellungsverzeichnis (`/` oder `/my-app/`) und konfigurieren Ihren Produktionsserver so, dass er für Anwendungsrouten `index.html` ausliefert. Der Entwicklungsserver bietet diesen Fallback für HTML-Navigationsanfragen bereits an. Assets bleiben relativ zu dieser festen HTML-Basis, wenn ein Deep Link neu geladen wird. Siehe [Anwendungsadressen](../addresses.md).

## Eingehende Freigaben unter iOS

Deklarieren Sie die Uniform Type Identifiers, die die Share-Erweiterung akzeptiert, wobei URL- und Texttypen vor allgemeineren Dateitypen stehen:

```yaml
apple:
  share_types: [public.url, public.plain-text, public.image, com.adobe.pdf]
  # app_group: group.com.example.app  # defaults to group.<id>
sign:
  # share_profile: assets/Share.mobileprovision
```

`build` und `dev` paketieren eine Go-Share-Erweiterung `<id>.share` in die App. Xcode signiert sie und registriert ihre App Group für Geräteläufe. Für eine IPA aktivieren Sie dieselbe App Group für `<id>` und `<id>.share`; `sign.profile` und `sign.share_profile` müssen sie gewähren. App Clips, tvOS und watchOS haben keine Share-Erweiterung.

Die Erweiterung kopiert bis zu 128 Elemente und 512 MiB an Dateien in die App Group und schließt dann das Teilen-Menü. `mobile.OnShared` empfängt diese Batches, während die App aktiv ist oder wenn Nutzende sie als Nächstes öffnen; sie überstehen das Beenden von Erweiterung und App vor der Zustellung. iOS bietet keine unterstützte API, mit der eine Share-Erweiterung ihre enthaltende App in den Vordergrund holen oder starten kann. Diese Übergabe öffnet die App daher nicht automatisch.

## App Clips

Ein App Clip ist ein kleiner Teil einer iOS-App, der über einen Link, einen Code oder ein NFC-Tag startet, ohne die App zu installieren. `app_clip` baut einen solchen in das iOS-Paket – aus einem eigenen `main`-Paket, sodass er nur das linkt, was er anzeigt:

```yaml
app_clip:
  main: ./clip              # the clip's main package, the app's own by default
  domains: [example.com]    # whose links open it
  # name: Hello Clip        # "<name> Clip" by default
  # id: dev.example.hello.Clip  # <id>.Clip by default
  # minimum: "17.0"         # 16.0 by default; 17.0 allows 100 MB when only links open it
  # notifications: true     # ask for notifications for a day
  # location: true          # let the clip confirm where it was opened
```

Der Clip liest den Link, der ihn geöffnet hat, über `mobile.OpenedURL`, was sich ändert, sobald ihn ein anderer Link erneut öffnet, und `mobile.IsAppClip` gibt an, ob der Code als Clip läuft. Das System lädt einen Clip bis 15 MB herunter – oder ab iOS 17 bis 100 MB, wenn ausschließlich Links ihn öffnen –, und `build` lehnt einen größeren ab; ein Clip, der `ui` linkt, benötigt rund 11 MB. `dev -target ios_simulator -clip https://example.com/order?table=12` startet den Clip allein im Simulator, geöffnet über diesen Link; `-target ios` startet ihn auf einem iPhone und gibt den QR-Code des Links aus: Tragen Sie den Link unter Einstellungen > Entwickler > Lokale Erlebnisse ein und scannen Sie ihn dann mit der Kamera. Verwenden Sie `-release`, falls Entwicklungssymbole den Clip über das QR-Größenlimit drücken. Apple signiert App Clips ausschließlich für Teams des Apple Developer Program, nicht für persönliche Teams.

`dev -target ios` und `build -run -target ios` belassen den Clip auch innerhalb der vollständigen App: Xcode signiert ihn als separates Ziel und bettet ihn vor dem Signieren der App ein. Automatisches Signieren erfordert ein authentifiziertes Konto eines bezahlten Teams in Xcode mit Provisioning für App und Clip. Für den App Store aktivieren Sie App Clips für `<id>`, signieren den Clip mit `sign.clip_profile` und liefern die `apple-app-site-association`-Datei der Domains aus. `examples/appclip` im Repository ist ein Café, dessen Clip Bestellungen am Tisch aufnimmt.

Um eine Bestellung oder andere lokale Daten an die vollständige App zu übergeben, setzen Sie neben `app_clip` eine explizite Gruppe:

```yaml
apple:
  app_group: group.dev.example.hello
```

Clip und vollständige App teilen sich dann `cx.DataDir()` und `cx.Storage()` im Container der Gruppe. Dateien im Datenverzeichnis und Schlüssel-Wert-Einträge, die der Clip schreibt, stehen beim Start der vollständigen App bereit; `cx.LogsDir()` folgt diesem Verzeichnis, während jedes Bundle seinen eigenen Cache behält. Die Xcode-Signierung beansprucht die Gruppe für beide Ziele; bei Verwendung von Profilen aktivieren Sie dieselbe Gruppe für beide App-IDs und gewähren sie in `sign.profile` und `sign.clip_profile`. Eine fehlende Freigabe verhindert die Signierung, und eine nicht zugängliche Gruppe stoppt den Start. Ein explizites Datenverzeichnis eines Hosts hat weiterhin Vorrang.

Ohne `apple.app_group` behält jedes Bundle seinen eigenen Sandbox-Speicher. Das Aktivieren der Einstellung migriert keine zuvor in diesen Sandboxes abgelegten Daten, und reine Widget-Apps behalten ihren bisherigen Speicherort. Bewahren Sie gemeinsame Geheimnisse im Schlüsselbund statt im einfachen Speicher auf. Das Café-Beispiel speichert die Bestellung seines Clips dauerhaft und zeigt sie in der vollständigen App an.

Rufen Sie aus einer expliziten Benutzeraktion im Clip heraus `mobile.ShowAppClipOverlay(cx, mobile.AppClipOverlayBottom)` auf, um StoreKit zu bitten, die zugehörige vollständige App zu empfehlen. `AppClipOverlayBottomRaised` lässt Platz für eine untere Leiste. Die zurückgegebene Funktion blendet diese Anfrage wieder aus; auch das Aufräumen des Scopes blendet sie aus, und eine ältere Anfrage kann keine neuere schließen. Aufrufe außerhalb eines nativen iOS-App-Clips tun nichts. Der App Store entscheidet, ob er die Empfehlung laden und anzeigen kann; der Aufruf meldet daher weder ein angezeigtes Angebot noch eine Installation. Halten Sie die Aufgabe des Clips auch ohne Installation der vollständigen App nutzbar. [Apples Overlay-Leitfaden](https://developer.apple.com/documentation/appclip/recommending-your-app-to-app-clip-users)

## Widgets und Live-Aktivitäten

`build` und `dev` kompilieren die Erweiterung, die die Widgets und Live-Aktivitäten der App zeichnet, ohne separaten Schritt mit Xcodes Swift-Compiler in die macOS- und iOS-Pakete. Unter iOS teilen sich App und Widgets eine App Group: `-run` auf einem iPhone lässt Xcode beide signieren und die Gruppe registrieren; für eine IPA aktivieren Sie sie für `<id>` und `<id>.widgets` und signieren die Erweiterung mit `sign.widgets_profile`. Eigenständige Android-APKs und -AABs enthalten App-Widget-Provider und Ressourcen aus `widgets`; die vorgebaute Java-Laufzeit zeichnet deren Zeitachsen, ohne dass App-Builds ein SDK oder einen Java-Compiler benötigen. Android 16 zeigt Live-Aktivitäten als Live Updates an, die keine Erweiterung erfordern. [Widgets](../widgets.md) und [Live-Aktivitäten](../live-activities.md) behandeln Konfiguration und API.
