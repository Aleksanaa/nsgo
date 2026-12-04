---
title: Veröffentlichen und Aktualisieren
description: Auf GitHub und itch.io veröffentlichen und Apps sich über Release-Kanäle und gestaffelte Rollouts selbst aktualisieren lassen.
group: Erstellen und veröffentlichen
order: 36
---

## Auf GitHub veröffentlichen

Wenn der Build ein macOS-, Windows- oder Linux-Ziel enthält, liegen in `dist/releases` außerdem `install.sh` und `install.ps1`, die die App aus den Releases des in `release.github` genannten GitHub-Repositorys (oder sonst des Git-Remotes `origin` der App) installieren; ohne beides schreibt `build` keines der Skripte und weist darauf hin. Laden Sie die Dateien der obersten Ebene ohne `miniprogram/` in das Release mit dem Tag `v<version>` hoch (`release.tag_prefix` ersetzt `v`; die Skripte kodieren reservierte URL-Zeichen in diesem Präfix):

```sh
gh release create v1.2.0 dist/releases/*.*
```

Nutzende installieren oder aktualisieren die App dann mit einer einzigen Zeile, die der Build ausgibt:

```sh
curl -fsSL https://github.com/me/hello/releases/latest/download/install.sh | sh    # macOS and Linux
```

```powershell
irm https://github.com/me/hello/releases/latest/download/install.ps1 | iex         # Windows
```

Unter macOS kopiert das Skript die App aus dem Disk-Image nach `/Applications` oder – falls es dort keine Schreibrechte hat – nach `~/Applications`; unter Linux installiert es das Arch-Paket mit `pacman`, andernfalls das Debian-Paket mit `apt-get` oder `dpkg` über `sudo`; unter Windows führt es den Installer still aus, der dort installiert, wo die App bereits liegt. Jedes Skript prüft zuvor die Prüfsumme der Datei. `<NAME>_VERSION` (der App-Name in Großbuchstaben, etwa `HELLO_VERSION=1.1.0`) installiert ein anderes Release, und `<NAME>_DOWNLOAD_URL` lädt von einem Mirror herunter.

## Auf itch.io veröffentlichen

Setzen Sie `itch.project` in `nsgo.yaml` auf den Slug `owner/game` Ihres itch.io-Spiels. Um Kanalnamen zu überschreiben, setzen Sie `itch.channels` nach Build-Ziel. Die Standardwerte sind `html5` für Web, `osx-<arch>` für macOS, `windows-<arch>` für Windows und `linux-<arch>` für Linux.

```yaml
itch:
  project: example/my-game
  channels:
    macos_arm64: osx-arm64-beta
```

Mit `BUTLER_API_KEY` als Secret in der CI bauen Sie die Ziele und laden sie hoch.

```sh
go tool nsgo build -channel none -installers=false -target web,macos_arm64
go tool nsgo publish itch -target web,macos_arm64
```

Verwenden Sie bei beiden Befehlen dasselbe `-output` und `-version`, falls Sie sie überschreiben. Der Upload nimmt das Paketverzeichnis jedes Ziels und setzt seine itch.io-Version auf die Version des Builds. NSGo nutzt `butler` aus `PATH` oder lädt eine festgeschriebene Version von itch.io herunter. Nach dem ersten Web-Upload stellen Sie den Spieltyp auf itch.io auf HTML und markieren den Upload als im Browser spielbar. [Butler-Dokumentation](https://itch.io/docs/butler/pushing.html)

## Updates

`updates` sorgt dafür, dass sich die App so aktuell hält, wie es ihre Plattform und der Bezugskanal der Nutzenden vorsehen:

```yaml
updates:
  key: zE0hx2FZwwHy6X7LbEP3GjTTE3KWfCAp5gsaBysC+vg=  # the public key nsgo keygen prints
  # channel: store                    # direct, store, steam or none; direct by default with a key, none without
  # feed: https://example.com/hello/  # where the appcasts and installers are; by default the latest GitHub release
  # automatic: false                  # check only when asked; true by default
  # automatic_downloads: true          # Sparkle downloads automatically; false by default, macOS only
```

`nsgo keygen` gibt ein Schlüsselpaar aus und schreibt keine Datei: Tragen Sie den öffentlichen Schlüssel in `updates.key` ein und committen Sie ihn, und halten Sie den geheimen Schlüssel aus dem Repository heraus – in einem Passwortmanager und in `NSGO_UPDATES_KEY`, wo Releases gebaut werden, etwa als GitHub-Actions-Secret. Jeder Direct-Build signiert die Installer mit dem geheimen Schlüssel und schreibt daneben `appcast-<target>.xml`, einen Feed im Format von [Sparkle](https://sparkle-project.org), den die App unter `feed` abruft: Laden Sie die Appcasts zusammen mit den Installern hoch. Ohne den geheimen Schlüssel schreibt `build` keinen macOS- oder Windows-Appcast, da diese Systeme nur signierte Installer installieren; Linux- und Android-Apps, die einen unsignierten Appcast lesen, öffnen stattdessen die Release-Seite, anstatt das Paket zu installieren.

`-release-notes notes.md` fügt eine Markdown-Datei mit den Versionshinweisen – etwa den entsprechenden Changelog-Abschnitt – in jeden Appcast ein, gerendert als HTML ohne eigenes Roh-HTML aus der Datei. Sparkle und WinSparkle zeigen sie in ihren Update-Dialogen an, und die Abfrage unter Linux und Android stellt sie als Text unter der Version mit bis zu 1.500 Zeichen dar; Apps lesen sie über `core.UpdateCheck.Notes`.

| Zielplattform | Wie ein Direct-Build aktualisiert |
| --- | --- |
| macOS | Sparkle, das `build` in die App einfügt, prüft täglich, bietet die neue Version an, lädt das Disk-Image herunter, prüft dessen Signatur, installiert sie und startet die App neu; das Standard-App-Menü enthält „Check for Updates…“, das eine App mit eigenem Menü über `updater.Check` ergänzt |
| Windows | WinSparkle neben der ausführbaren Datei tut dasselbe in der Sprache, die die App beim Start anzeigt (sofern WinSparkle sie hat), und führt den Installer still aus, der anschließend die neue Version startet |
| Linux, Android | Die App liest ihren Appcast, und sobald die nutzende Person „Aktualisieren“ wählt, streamt und verifiziert sie das signierte Paket direkt auf das Laufwerk mit Fortschrittsanzeige (`updater.Status` und die Fortschrittsanzeige der Plattform-Taskleiste) und installiert es anschließend über `pkexec dpkg`, `pkexec pacman` (`.pkg.tar.gz`/`.pkg.tar.zst`), atomare AppImage-Ersetzung (mit Neustart unter Linux) oder den Paket-Installer von Android; Installationen außerhalb dieser Formate oder ein unsignierter Appcast bieten stattdessen die Release-Seite an |
| iOS | Die App fragt den App Store ab, der sie aktualisiert, und bietet ihre Seite dort an |

Bei einer veröffentlichten eigenständigen Web-App vergleicht `updater.Check(cx)` das laufende Release mit einer frischen `nsgo.json` und bietet nach Bestätigung ein Neuladen an. Es erkennt auch geänderte Build-Dateien unter derselben Versionsbezeichnung. Es benötigt keinen Appcast-Schlüssel; explizite `none`/`steam`-Kanäle deaktivieren Prüfungen weiterhin, und eingebettete Hosts verwalten ihre Neuladevorgänge selbst. Mini-Programme nutzen den Update-Manager ihrer Plattform und starten erst neu, sobald das heruntergeladene Update bereitsteht. Diese Zielplattformen prüfen, wenn die App den Updater aufruft; der Zeitpunkt von Download und Prüfung bei Mini-Programmen liegt beim Host. Sie bieten keine Setter für automatische Prüfeinstellungen. Ein eigener `cx.CheckForUpdates`-Handler verwendet `UpdateCheck.Restart` für ein vorbereitetes Update, dessen Versionsbezeichnung fehlen kann.

### Kanäle

Der Kanal bestimmt, wer die App aktualisiert. `-channel` ersetzt `updates.channel` für einen einzelnen Build, sodass dasselbe Projekt für jeden Kanal baut:

| Kanal | Für | Die Pakete |
| --- | --- | --- |
| `direct` | GitHub, eine Website, Homebrew-Casks und winget, die die eigenen Dateien des Releases installieren | Aktualisieren sich wie oben beschrieben selbst |
| `store` | Den App Store, Mac App Store, Microsoft Store, Google Play, Flathub und weitere Stores | Sind die [Store-Pakete](stores.md) und enthalten keinen Selbst-Updater; iOS und macOS fragen ohne Schlüssel ihren App Store ab, und eine Google-Play-Installation kann Plays nativen Update-Ablauf nutzen |
| `steam` | Steam | Erzeugen [Depot-Verzeichnisse](stores.md#steam-depots), die Steam aktualisiert |
| `none` | Linux-Distributionen und alle, die die App neu paketieren | Prüfen nichts |

Stores lehnen Apps ab, die sich selbst aktualisieren – laden Sie daher stets einen `store`-Build hoch, niemals einen Direct-Build. Jedes Direct-Release mit macOS- oder Windows-Installern erzeugt zudem einen Homebrew-Cask (`dist/releases/homebrew/<name>.rb`, der `auto_updates true`, Prüfsummen und Download-URLs für die gebauten Disk-Images sowie einen `binary`-Link für jeden der [Befehle](installers.md#befehle) der App deklariert) und ein mehrdateiiges winget-Manifest (`dist/releases/winget/<id>.yaml`, `<id>.installer.yaml` und `<id>.locale.en-US.yaml` für die gebauten NSIS-Installer). Überall dort, wo das System angibt, wer die App installiert hat, prüft die App auch das: Eine Android-App aus einem anderen Store, ein Flatpak oder Snap sowie ein TestFlight-Build überlassen Updates jenem Store. Ein manueller Aufruf von `updater.Check` in einer Google-Play-Installation bittet Play In-App Updates, seinen unmittelbaren Ablauf anzubieten, sofern zulässig; Play übernimmt Einwilligung, Download, Installation und Neustart. Entwicklungs-Builds betreten diesen Ablauf nie. Eigenständige Android-Pakete bündeln das SDK; [einbettende Hosts](../embedding.md#android) stellen es über Gradle bereit.

### Aus der App heraus prüfen

`updater.Check(cx)` prüft wie ein Menüpunkt *Nach Updates suchen…* und zeigt an, was gefunden wird; `updater.CheckInBackground(cx)` zeigt nur eine neuere Version an, und `updater.CheckDaily(cx)` tut dies höchstens einmal pro Tag. `updater.Status(cx)` liest unter Linux und Android den Live-Fortschritt von Download und Installation. Solange `automatic` aktiv ist, prüft die App auf diese Weise unter Linux, bei Direct-Android-Builds und bei Apple-App-Store-Builds beim Start sowie immer dann, wenn Nutzende zu ihr zurückkehren; eine fehlgeschlagene Prüfung – etwa offline – wird eine Stunde später erneut versucht. Entwicklungs-Builds aktualisieren nie. In Steam-Builds tun diese drei Funktionen nichts.

`updater.CapabilityOf(cx)` meldet ohne Netzwerkanfrage, wie sich diese Kopie aktualisiert: `ManagedSelf`, `ManagedPage`, `ManagedDevelopment`, `ManagedChannel`, `ManagedStore` (mit seinem `Store`-Namen) oder `ManagedUnavailable`. Ein Entwicklungs-Build, ein deaktivierter Kanal oder eine Store-Installation liefert beim Prüfen eine ursachenspezifische Erklärung; `core.UpdateCheck.Err` ist Fehlern vorbehalten wie einem fehlerhaften Feed oder einem gebündelten Updater, der nicht laden kann.

Lesen Sie `updater.Status(cx)` innerhalb eines Bindings, um `Capability`, `AutomaticChecks`, `AutomaticDownloads`, `Available`, `Notes` und `LastCheck` sowie unter Linux und Android `Phase`, `Loaded` und `Total` eines Updates (`Fraction()` für einen Fortschrittsbalken) zu verfolgen. `updater.SetAutomaticChecks(cx, on)` speichert die Wahl der nutzenden Person dauerhaft und ändert den täglichen Zeitplan zur Laufzeit. Sparkle und WinSparkle verwalten ihre Einstellungen selbst; Linux, Android und iOS bewahren die Wahl in einer privaten Speicherpartition auf. `updater.SetAutomaticDownloads(cx, on)` wird nur unter macOS unterstützt und nutzt standardmäßig `updates.automatic_downloads`; andere Plattformen melden `false` und ignorieren den Setter. Nicht unterstützte und extern verwaltete Builds melden beide Einstellungen als `false`. WinSparkle meldet Metadaten eines gefundenen Updates, indem es den Appcast nach seinem Found-Callback liest; es steuert weiterhin die Installation. Linux ermittelt beim Start die Zugehörigkeit zu Debian- oder Arch-Paketen sowie die AppImage-Identität; solche Kopien melden `ManagedSelf`, während andere unpaketierte Kopien vor jeder Prüfung `ManagedPage` melden.
